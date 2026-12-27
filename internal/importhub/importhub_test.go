package importhub

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

	"open-cmms/internal/db"
	"open-cmms/internal/store"
)

func TestDecodeUTF8BOM(t *testing.T) {
	raw := append([]byte{0xEF, 0xBB, 0xBF}, []byte("name,email\nA,a@x.com")...)
	text, enc, err := DecodeBytes(raw)
	if err != nil || enc != "utf-8-bom" || !strings.HasPrefix(text, "name,") {
		t.Fatalf("bom: enc=%s err=%v text=%q", enc, err, text)
	}
}

func TestDecodeUTF16LE(t *testing.T) {
	s := "name,email\nBob,b@x.com"
	u16 := utf16.Encode([]rune(s))
	raw := []byte{0xFF, 0xFE}
	for _, c := range u16 {
		raw = append(raw, byte(c), byte(c>>8))
	}
	text, enc, err := DecodeBytes(raw)
	if err != nil || enc != "utf-16le" || !strings.Contains(text, "Bob") {
		t.Fatalf("utf16: enc=%s err=%v text=%q", enc, err, text)
	}
}

func TestDecodeWindows1252(t *testing.T) {
	// 0x80 = euro sign in windows-1252; not valid UTF-8
	raw := []byte{'c', 'o', 's', 't', '=', 0x80, '1', '0'}
	text, enc, err := DecodeBytes(raw)
	if err != nil || enc != "windows-1252" || !strings.Contains(text, "€") {
		t.Fatalf("win1252: enc=%s err=%v text=%q", enc, err, text)
	}
}

func TestDetectDelimiter(t *testing.T) {
	if DetectDelimiter("a;b;c") != ';' {
		t.Fatal("semicolon")
	}
	if DetectDelimiter("a\tb\tc") != '\t' {
		t.Fatal("tab")
	}
	if DetectDelimiter("a|b|c") != '|' {
		t.Fatal("pipe")
	}
}

func TestParseDelimitedVariants(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw  string
		want int
	}{
		{"comma", "username,email\nalice,a@x.com\n", 1},
		{"semicolon", "username;email\nbob;b@x.com\n", 1},
		{"tab", "username\temail\ncarol\tc@x.com\n", 1},
		{"pipe", "username|email\ndan|d@x.com\n", 1},
	} {
		table, err := ParseDelimited([]byte(tc.raw))
		if err != nil || len(table.Rows) != tc.want {
			t.Fatalf("%s: %+v err=%v", tc.name, table, err)
		}
	}
}

func TestParseJSONYAML(t *testing.T) {
	jt, err := ParseJSON([]byte(`[{"name":"V1","email":"v@x.com"}]`))
	if err != nil || len(jt.Rows) != 1 || jt.Rows[0]["name"] != "V1" {
		t.Fatalf("json: %+v %v", jt, err)
	}
	yt, err := ParseYAML([]byte("- name: Pump\n  serial: S1\n"))
	if err != nil || len(yt.Rows) != 1 {
		t.Fatalf("yaml: %+v %v", yt, err)
	}
}

func TestParseXML(t *testing.T) {
	raw := []byte(`<assets><asset name="AHU" serial="1"/><asset name="VFD" serial="2"/></assets>`)
	table, err := ParseXML(raw)
	if err != nil || len(table.Rows) < 2 {
		t.Fatalf("xml: %+v %v", table, err)
	}
}

func TestParseVCardVersions(t *testing.T) {
	raw := []byte("BEGIN:VCARD\nVERSION:2.1\nFN:Ada Lovelace\nEMAIL:ada@x.com\nTEL:555\nEND:VCARD\n" +
		"BEGIN:VCARD\nVERSION:3.0\nFN:Grace Hopper\nEMAIL:grace@x.com\nEND:VCARD\n" +
		"BEGIN:VCARD\nVERSION:4.0\nFN:Alan Turing\nEMAIL:alan@x.com\nUID:uid-1\nEND:VCARD\n")
	table, err := ParseVCard(raw)
	if err != nil || len(table.Rows) != 3 {
		t.Fatalf("vcard: %+v %v", table, err)
	}
	if table.Rows[0]["display_name"] != "Ada Lovelace" {
		t.Fatalf("fn map: %+v", table.Rows[0])
	}
}

func TestParseLDIFAndUAC(t *testing.T) {
	raw := []byte("dn: CN=Alice,DC=x\ncn: Alice\nmail: alice@x.com\nsAMAccountName: alice\nuserAccountControl: 512\n\n" +
		"dn: CN=Bob,DC=x\ncn: Bob\nmail: bob@x.com\nsAMAccountName: bob\nuserAccountControl: 514\n\n")
	table, err := ParseLDIF(raw)
	if err != nil || len(table.Rows) != 2 {
		t.Fatalf("ldif: %+v %v", table, err)
	}
	if table.Rows[1]["employment_status"] != "terminated" {
		t.Fatalf("uac disabled expected: %+v", table.Rows[1])
	}
}

func TestFlexibleDates(t *testing.T) {
	for _, s := range []string{"2024-01-15", "01/15/2024", "15/01/2024", "44941", "1705276800"} {
		if _, ok := ParseFlexibleDate(s); !ok {
			t.Fatalf("date parse failed: %s", s)
		}
	}
}

func TestAutoMapCMMSSynonyms(t *testing.T) {
	headers := []string{"Asset Name", "Serial Number", "Equipment Class", "Failure Mode", "Lifecycle Stage"}
	entity := DetectEntity(headers, "")
	if entity != EntityAssets {
		t.Fatalf("entity=%s", entity)
	}
	maps := AutoMap(headers, entity)
	targets := map[string]bool{}
	for _, m := range maps {
		targets[m.Target] = true
	}
	for _, want := range []string{"name", "serial", "equipment_class", "failure_mode", "lifecycle_stage"} {
		if !targets[want] {
			t.Fatalf("missing map %s in %+v", want, maps)
		}
	}
}

func TestAutoMapHRPayroll(t *testing.T) {
	headers := []string{"Employee ID", "Work Email", "Display Name", "Department", "Job Title", "Employment Status"}
	if DetectEntity(headers, "") != EntityPayroll && DetectEntity(headers, "") != EntityPeople {
		t.Fatalf("expected people/payroll got %s", DetectEntity(headers, ""))
	}
}

func TestSortAndStore(t *testing.T) {
	dir := t.TempDir()
	imports := filepath.Join(dir, "Imports")
	res, err := SortAndStore(imports, "vendor-list.csv", []byte("name,email\nAcme,a@x.com\n"), EntityVendors)
	if err != nil {
		t.Fatal(err)
	}
	if res.Category != EntityVendors {
		t.Fatalf("cat=%s", res.Category)
	}
	if _, err := os.Stat(res.StoredPath); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.StoredPath, "Vendors") {
		t.Fatalf("path=%s", res.StoredPath)
	}
	pic, err := SortAndStore(imports, "floor.png", []byte("fakepng"), EntityUnknown)
	if err != nil || pic.Category != EntityPicture {
		t.Fatalf("pic=%+v err=%v", pic, err)
	}
}

func TestStarterTemplates(t *testing.T) {
	for _, e := range []EntityType{EntityPeople, EntityVendors, EntityAssets, EntityParts, EntityPayroll} {
		name, body := StarterCSV(e)
		if name == "" || !strings.Contains(body, "\n") {
			t.Fatalf("csv template %s", e)
		}
		_, jbody := StarterJSON(e)
		if !bytes.Contains([]byte(jbody), []byte("[")) {
			t.Fatalf("json template %s", e)
		}
	}
}

func TestClassifySOPAndManual(t *testing.T) {
	if ClassifyFile("sop-lockout.pdf", "") != EntitySOP {
		t.Fatal("sop")
	}
	if ClassifyFile("manual.docx", "") != EntityManual {
		t.Fatal("manual")
	}
	if ClassifyFile("floorplan.dxf", "") != EntityFloorplan {
		t.Fatal("floorplan")
	}
}

func mappingTarget(t *testing.T, headers []string, entity EntityType, source string) string {
	t.Helper()
	for _, m := range AutoMap(headers, entity) {
		if strings.EqualFold(m.Source, source) {
			return m.Target
		}
	}
	t.Fatalf("no mapping for source %q in %+v", source, AutoMap(headers, entity))
	return ""
}

func TestAutoMapNameColumnByEntity(t *testing.T) {
	// Ambiguous "name" must resolve to the entity's real name field.
	cases := []struct {
		entity EntityType
		want   string
	}{
		{EntityPeople, "display_name"},
		{EntityPayroll, "display_name"},
		{EntityVendors, "name"},
		{EntityAssets, "name"},
		{EntityParts, "name"},
		{EntityLocations, "name"},
		{EntityPM, "name"},
		{EntityMeters, "name"},
		{EntityCategories, "name"},
	}
	for _, tc := range cases {
		got := mappingTarget(t, []string{"name", "notes"}, tc.entity, "name")
		if got != tc.want {
			t.Fatalf("%s: name mapped to %q, want %q", tc.entity, got, tc.want)
		}
	}
	// Work orders use title/number, not a bare name field.
	if got := mappingTarget(t, []string{"name", "number"}, EntityWorkOrders, "name"); got == "display_name" {
		t.Fatalf("work_orders: bare name must not map to display_name, got %q", got)
	}
}

func TestApplyMappingNameColumnVendorsPartsLocations(t *testing.T) {
	for _, entity := range []EntityType{EntityVendors, EntityParts, EntityLocations} {
		headers := []string{"name", "email"}
		row := map[string]string{"name": "Acme", "email": "a@x.com"}
		vals := ApplyMapping(row, AutoMap(headers, entity))
		if vals["name"] != "Acme" {
			t.Fatalf("%s: expected vals[name]=Acme, got %+v", entity, vals)
		}
		if vals["display_name"] != "" {
			t.Fatalf("%s: name must not land in display_name: %+v", entity, vals)
		}
	}
}

func TestApplyMappingNameColumnPeople(t *testing.T) {
	headers := []string{"name", "email", "username"}
	row := map[string]string{"name": "Ada Lovelace", "email": "ada@x.com", "username": "ada"}
	vals := ApplyMapping(row, AutoMap(headers, EntityPeople))
	if vals["display_name"] != "Ada Lovelace" {
		t.Fatalf("people: expected display_name, got %+v", vals)
	}
}

func testStore(t *testing.T) *store.Store {
	t.Helper()
	sqlDB, err := db.Open(filepath.Join(t.TempDir(), "cmms.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })
	return store.New(sqlDB)
}

func TestImportNameColumnCommitVendorsPartsLocations(t *testing.T) {
	st := testStore(t)

	vendors := ParsedTable{
		Headers: []string{"name", "email"},
		Rows:    []map[string]string{{"name": "Northline Supply", "email": "parts@example.test"}},
	}
	prev, err := BuildPreview(st, vendors, EntityVendors)
	if err != nil {
		t.Fatal(err)
	}
	if prev.CreateCount != 1 || prev.WarnCount != 0 {
		t.Fatalf("vendor preview: %+v", prev)
	}
	if prev.Rows[0].Values["name"] != "Northline Supply" {
		t.Fatalf("vendor mapped values: %+v", prev.Rows[0].Values)
	}
	res, err := Commit(st, vendors, EntityVendors, "Technician", true)
	if err != nil || res.Created != 1 {
		t.Fatalf("vendor commit: %+v err=%v", res, err)
	}
	list, _ := st.ListVendors()
	found := false
	for _, v := range list {
		if v.Name == "Northline Supply" {
			found = true
		}
		if strings.TrimSpace(v.Name) == "" {
			t.Fatalf("vendor created with blank name: %+v", v)
		}
	}
	if !found {
		t.Fatalf("vendor not found: %+v", list)
	}

	parts := ParsedTable{
		Headers: []string{"name", "sku"},
		Rows:    []map[string]string{{"name": "Belt A42", "sku": "BLT-A42"}},
	}
	pres, err := Commit(st, parts, EntityParts, "Technician", true)
	if err != nil || pres.Created != 1 {
		t.Fatalf("part commit: %+v err=%v", pres, err)
	}
	plist, _ := st.ListParts()
	found = false
	for _, p := range plist {
		if p.Name == "Belt A42" && p.SKU == "BLT-A42" {
			found = true
		}
		if p.SKU == "BLT-A42" && strings.TrimSpace(p.Name) == "" {
			t.Fatalf("part created with blank name: %+v", p)
		}
	}
	if !found {
		t.Fatalf("part not found: %+v", plist)
	}

	locs := ParsedTable{
		Headers: []string{"name", "kind"},
		Rows:    []map[string]string{{"name": "Main Plant", "kind": "building"}},
	}
	lprev, err := BuildPreview(st, locs, EntityLocations)
	if err != nil {
		t.Fatal(err)
	}
	if lprev.CreateCount != 1 || lprev.WarnCount != 0 {
		t.Fatalf("location preview should create, not warn missing name: %+v", lprev)
	}
	lres, err := Commit(st, locs, EntityLocations, "Technician", true)
	if err != nil || lres.Created != 1 {
		t.Fatalf("location commit: %+v err=%v", lres, err)
	}
	llist, _ := st.ListLocations()
	found = false
	for _, l := range llist {
		if l.Name == "Main Plant" {
			found = true
		}
	}
	if !found {
		t.Fatalf("location not found: %+v", llist)
	}
}

func TestImportRejectsMissingVendorAndLocationName(t *testing.T) {
	st := testStore(t)

	vendors := ParsedTable{
		Headers: []string{"email", "contact_name"},
		Rows:    []map[string]string{{"email": "orphan@example.test", "contact_name": "Pat"}},
	}
	prev, err := BuildPreview(st, vendors, EntityVendors)
	if err != nil {
		t.Fatal(err)
	}
	if prev.WarnCount != 1 || prev.CreateCount != 0 {
		t.Fatalf("vendor without name should warn, not create: %+v", prev)
	}
	if !strings.Contains(prev.Rows[0].Message, "missing vendor name") {
		t.Fatalf("expected missing vendor name message: %+v", prev.Rows[0])
	}
	res, err := Commit(st, vendors, EntityVendors, "Technician", true)
	if err != nil {
		t.Fatal(err)
	}
	if res.Created != 0 {
		t.Fatalf("must not create blank-named vendor: %+v", res)
	}
	vlist, err := st.ListVendors()
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range vlist {
		if strings.TrimSpace(v.Name) == "" {
			t.Fatalf("blank vendor name persisted: %+v", v)
		}
	}

	locs := ParsedTable{
		Headers: []string{"kind", "notes"},
		Rows:    []map[string]string{{"kind": "building", "notes": "no name"}},
	}
	lprev, err := BuildPreview(st, locs, EntityLocations)
	if err != nil {
		t.Fatal(err)
	}
	if lprev.WarnCount != 1 || lprev.CreateCount != 0 {
		t.Fatalf("location without name should warn: %+v", lprev)
	}
	if !strings.Contains(lprev.Rows[0].Message, "missing location name") {
		t.Fatalf("expected missing location name: %+v", lprev.Rows[0])
	}
}

func TestImportPeopleNameStillMapsToDisplayName(t *testing.T) {
	st := testStore(t)
	table := ParsedTable{
		Headers: []string{"username", "email", "name"},
		Rows:    []map[string]string{{"username": "ada", "email": "ada@example.test", "name": "Ada Lovelace"}},
	}
	prev, err := BuildPreview(st, table, EntityPeople)
	if err != nil {
		t.Fatal(err)
	}
	if prev.Rows[0].Values["display_name"] != "Ada Lovelace" {
		t.Fatalf("people values: %+v", prev.Rows[0].Values)
	}
	res, err := Commit(st, table, EntityPeople, "Technician", true)
	if err != nil || res.Created != 1 {
		t.Fatalf("people commit: %+v err=%v", res, err)
	}
	u, err := st.UserByUsername("ada")
	if err != nil {
		t.Fatal(err)
	}
	if u.DisplayName != "Ada Lovelace" {
		t.Fatalf("display name not set: %+v", u)
	}
}

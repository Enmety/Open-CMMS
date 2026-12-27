package importhub

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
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

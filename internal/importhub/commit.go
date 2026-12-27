package importhub

import (
	"fmt"
	"strconv"
	"strings"

	"open-cmms/internal/auth"
	"open-cmms/internal/models"
	"open-cmms/internal/store"
)

// BuildPreview produces a dry-run preview for a parsed table.
func BuildPreview(st *store.Store, table ParsedTable, entity EntityType) (PreviewResult, error) {
	if entity == "" || entity == EntityUnknown {
		entity = DetectEntity(table.Headers, table.EntityHint)
	}
	if entity == EntityUnknown {
		entity = EntityAssets
	}
	mappings := AutoMap(table.Headers, entity)
	out := PreviewResult{Entity: entity, Mappings: mappings, Rows: []PreviewRow{}}
	for i, raw := range table.Rows {
		vals := ApplyMapping(raw, mappings)
		action, key, msg := classifyRow(st, entity, vals)
		pr := PreviewRow{Index: i, Action: action, Key: key, Message: msg, Values: vals}
		switch action {
		case "create":
			out.CreateCount++
		case "update":
			out.UpdateCount++
		case "skip":
			out.SkipCount++
		default:
			out.WarnCount++
			pr.Action = "warn"
		}
		out.Rows = append(out.Rows, pr)
	}
	return out, nil
}

func classifyRow(st *store.Store, entity EntityType, vals map[string]string) (action, key, msg string) {
	switch entity {
	case EntityPeople, EntityPayroll:
		key = firstNonEmpty(vals["external_id"], vals["email"], vals["username"])
		if key == "" {
			return "warn", "", "missing username/email/external_id"
		}
		if u, err := matchUser(st, vals); err == nil && u.ID > 0 {
			return "update", key, "existing user " + u.Username
		}
		return "create", key, ""
	case EntityVendors:
		key = strings.TrimSpace(vals["name"])
		if key == "" {
			return "warn", "", "missing vendor name"
		}
		if v, ok := findVendor(st, key); ok {
			return "update", key, fmt.Sprintf("existing vendor #%d", v.ID)
		}
		return "create", key, ""
	case EntityAssets:
		key = firstNonEmpty(vals["external_id"], vals["serial"], vals["mac"], vals["name"])
		if key == "" {
			return "warn", "", "missing asset name/serial"
		}
		if a, ok := findAsset(st, vals); ok {
			return "update", key, fmt.Sprintf("existing asset #%d", a.ID)
		}
		return "create", key, ""
	case EntityParts:
		key = firstNonEmpty(vals["sku"], vals["name"])
		if key == "" {
			return "warn", "", "missing part sku/name"
		}
		if p, ok := findPart(st, vals); ok {
			return "update", key, fmt.Sprintf("existing part #%d", p.ID)
		}
		return "create", key, ""
	case EntityLocations:
		key = vals["name"]
		if key == "" {
			return "warn", "", "missing location name"
		}
		if l, ok := findLocation(st, key); ok {
			return "update", key, fmt.Sprintf("existing location #%d", l.ID)
		}
		return "create", key, ""
	default:
		key = firstNonEmpty(vals["name"], vals["title"], vals["number"])
		if key == "" {
			return "warn", "", "missing primary key field"
		}
		return "create", key, ""
	}
}

func matchUser(st *store.Store, vals map[string]string) (models.User, error) {
	if id := strings.TrimSpace(vals["external_id"]); id != "" {
		if u, err := st.FindUserByExternal(firstNonEmpty(vals["external_source"], "import"), id); err == nil {
			return u, nil
		}
		// try any source
		users, _ := st.ListUsers()
		for _, u := range users {
			if strings.EqualFold(u.ExternalID, id) {
				return u, nil
			}
		}
	}
	if email := strings.TrimSpace(vals["email"]); email != "" {
		if u, err := st.FindUserByEmail(email); err == nil {
			return u, nil
		}
	}
	if un := strings.TrimSpace(vals["username"]); un != "" {
		return st.UserByUsername(un)
	}
	return models.User{}, fmt.Errorf("not found")
}

func findVendor(st *store.Store, name string) (models.Vendor, bool) {
	list, err := st.ListVendors()
	if err != nil {
		return models.Vendor{}, false
	}
	for _, v := range list {
		if strings.EqualFold(v.Name, name) || strings.EqualFold(v.Email, name) {
			return v, true
		}
	}
	return models.Vendor{}, false
}

func findAsset(st *store.Store, vals map[string]string) (models.Asset, bool) {
	if ext := strings.TrimSpace(vals["external_id"]); ext != "" {
		if a, err := st.FindAssetByExternal("import", ext); err == nil {
			return a, true
		}
		list, _ := st.ListAssets()
		for _, a := range list {
			if a.ExternalID == ext {
				return a, true
			}
		}
	}
	if mac := strings.TrimSpace(vals["mac"]); mac != "" {
		if a, err := st.FindAssetByMAC(mac); err == nil {
			return a, true
		}
	}
	if serial := strings.TrimSpace(vals["serial"]); serial != "" {
		list, _ := st.ListAssets()
		for _, a := range list {
			if strings.EqualFold(a.Serial, serial) {
				return a, true
			}
		}
	}
	if name := strings.TrimSpace(vals["name"]); name != "" {
		list, _ := st.ListAssets()
		for _, a := range list {
			if strings.EqualFold(a.Name, name) {
				return a, true
			}
		}
	}
	return models.Asset{}, false
}

func findPart(st *store.Store, vals map[string]string) (models.Part, bool) {
	list, err := st.ListParts()
	if err != nil {
		return models.Part{}, false
	}
	sku := strings.TrimSpace(vals["sku"])
	name := strings.TrimSpace(vals["name"])
	for _, p := range list {
		if sku != "" && strings.EqualFold(p.SKU, sku) {
			return p, true
		}
		if name != "" && strings.EqualFold(p.Name, name) {
			return p, true
		}
	}
	return models.Part{}, false
}

func findLocation(st *store.Store, name string) (models.Location, bool) {
	list, err := st.ListLocations()
	if err != nil {
		return models.Location{}, false
	}
	for _, l := range list {
		if strings.EqualFold(l.Name, name) {
			return l, true
		}
	}
	return models.Location{}, false
}

// Commit applies a previously built preview (or rebuilds from table) idempotently.
func Commit(st *store.Store, table ParsedTable, entity EntityType, defaultRole string, loginEnabled bool) (CommitResult, error) {
	preview, err := BuildPreview(st, table, entity)
	if err != nil {
		return CommitResult{}, err
	}
	if defaultRole == "" {
		defaultRole = "Technician"
	}
	result := CommitResult{Entity: preview.Entity}
	err = st.WithTx(func(tx *store.Store) error {
		for _, row := range preview.Rows {
			switch row.Action {
			case "create":
				if err := createEntity(tx, preview.Entity, row.Values, defaultRole, loginEnabled); err != nil {
					result.Warned++
					result.Messages = append(result.Messages, fmt.Sprintf("row %d create: %v", row.Index, err))
					continue
				}
				result.Created++
			case "update":
				if err := updateEntity(tx, preview.Entity, row.Values, defaultRole); err != nil {
					result.Warned++
					result.Messages = append(result.Messages, fmt.Sprintf("row %d update: %v", row.Index, err))
					continue
				}
				result.Updated++
			case "skip":
				result.Skipped++
			default:
				result.Warned++
			}
		}
		return nil
	})
	return result, err
}

func createEntity(st *store.Store, entity EntityType, vals map[string]string, defaultRole string, loginEnabled bool) error {
	switch entity {
	case EntityPeople, EntityPayroll:
		un := firstNonEmpty(vals["username"], vals["email"], vals["employee_id"])
		if un == "" {
			return fmt.Errorf("no username")
		}
		role := firstNonEmpty(vals["role"], defaultRole)
		if !auth.ValidRole(role) {
			role = defaultRole
		}
		perms := auth.Preset(auth.Role(role))
		pass := auth.GenerateTempPassword()
		u, err := st.CreateUser(un, pass, role, perms)
		if err != nil {
			return err
		}
		detailed := auth.DetailedPreset(role)
		detailed.Features.EnableLogin = loginEnabled
		_ = st.UpdateUserDetailedPermissions(u.ID, role, detailed)
		_ = st.SetMustChangePassword(u.ID, true)
		email := firstNonEmpty(vals["email"], vals["teams_email"])
		_ = st.SetUserMessagingHandles(u.ID, email, vals["slack_handle"])
		status := normalizeEmployment(vals["employment_status"])
		return st.UpdateUserDirectory(u.ID, email, firstNonEmpty(vals["display_name"], vals["name"]),
			firstNonEmpty(vals["external_source"], "import"), vals["external_id"],
			vals["department"], vals["job_title"], vals["employee_id"], vals["phone"], vals["manager"], status)
	case EntityVendors:
		if strings.TrimSpace(vals["name"]) == "" {
			return fmt.Errorf("missing vendor name")
		}
		_, err := st.CreateVendor(models.Vendor{
			Name: vals["name"], ContactName: vals["contact_name"], Phone: vals["phone"],
			Email: vals["email"], Specialties: vals["specialties"], Notes: vals["notes"],
		})
		return err
	case EntityAssets:
		cf := map[string]any{}
		for _, k := range []string{"system", "subsystem", "equipment_class", "failure_mode", "lifecycle_stage", "criticality", "owner", "acquisition_date"} {
			if vals[k] != "" {
				cf[k] = vals[k]
			}
		}
		a := models.Asset{
			Name: firstNonEmpty(vals["name"], vals["external_id"]), Kind: firstNonEmpty(vals["kind"], "equipment"),
			Status: firstNonEmpty(vals["status"], "operational"), Serial: vals["serial"], MAC: vals["mac"], IP: vals["ip"],
			LicenseInfo: vals["license_info"], Notes: vals["notes"], ExternalSource: "import", ExternalID: vals["external_id"],
			CustomFields: cf,
		}
		_, err := st.CreateAsset(a)
		return err
	case EntityParts:
		if strings.TrimSpace(vals["name"]) == "" && strings.TrimSpace(vals["sku"]) == "" {
			return fmt.Errorf("missing part sku/name")
		}
		qty, _ := strconv.ParseFloat(vals["qty_on_hand"], 64)
		cost, _ := strconv.ParseFloat(vals["unit_cost"], 64)
		reorder, _ := strconv.ParseFloat(vals["reorder_level"], 64)
		p := models.Part{Name: vals["name"], SKU: vals["sku"], QtyOnHand: qty, UnitCost: cost, ReorderLevel: reorder, Notes: vals["notes"]}
		if d := vals["manufacturer_life_days"]; d != "" {
			if n, err := strconv.Atoi(d); err == nil {
				nn := n
				p.ManufacturerLifeDays = &nn
			}
		}
		_, err := st.CreatePart(p)
		return err
	case EntityLocations:
		if strings.TrimSpace(vals["name"]) == "" {
			return fmt.Errorf("missing location name")
		}
		_, err := st.CreateLocation(models.Location{
			Name: vals["name"], Kind: firstNonEmpty(vals["kind"], "building"), Notes: vals["notes"], Color: vals["color"],
		})
		return err
	case EntityMeters:
		_, err := st.CreateMeter(models.Meter{
			Name: firstNonEmpty(vals["name"], "Meter"), Unit: firstNonEmpty(vals["unit"], "count"), MeterType: "gauge",
		})
		return err
	case EntityCategories:
		_, err := st.CreateCategory(models.Category{
			Name: vals["name"], Kind: firstNonEmpty(vals["kind"], "general"), Color: vals["color"],
		})
		return err
	default:
		return fmt.Errorf("unsupported entity %s", entity)
	}
}

func updateEntity(st *store.Store, entity EntityType, vals map[string]string, defaultRole string) error {
	switch entity {
	case EntityPeople, EntityPayroll:
		u, err := matchUser(st, vals)
		if err != nil {
			return createEntity(st, entity, vals, defaultRole, true)
		}
		email := firstNonEmpty(vals["email"], vals["teams_email"], u.Email)
		_ = st.SetUserMessagingHandles(u.ID, email, firstNonEmpty(vals["slack_handle"], u.SlackHandle))
		status := normalizeEmployment(firstNonEmpty(vals["employment_status"], u.EmploymentStatus))
		if status == "terminated" || status == "disabled" || vals["login_enabled"] == "false" {
			_ = st.SetLoginEnabled(u.ID, false)
		}
		return st.UpdateUserDirectory(u.ID, email, firstNonEmpty(vals["display_name"], vals["name"], u.DisplayName),
			firstNonEmpty(vals["external_source"], u.ExternalSource, "import"), firstNonEmpty(vals["external_id"], u.ExternalID),
			firstNonEmpty(vals["department"], u.Department), firstNonEmpty(vals["job_title"], u.JobTitle),
			firstNonEmpty(vals["employee_id"], u.EmployeeID), firstNonEmpty(vals["phone"], u.Phone),
			firstNonEmpty(vals["manager"], u.Manager), status)
	case EntityVendors:
		v, ok := findVendor(st, firstNonEmpty(vals["name"], vals["email"]))
		if !ok {
			return createEntity(st, entity, vals, defaultRole, true)
		}
		v.Name = firstNonEmpty(vals["name"], v.Name)
		v.ContactName = firstNonEmpty(vals["contact_name"], v.ContactName)
		v.Phone = firstNonEmpty(vals["phone"], v.Phone)
		v.Email = firstNonEmpty(vals["email"], v.Email)
		v.Specialties = firstNonEmpty(vals["specialties"], v.Specialties)
		v.Notes = firstNonEmpty(vals["notes"], v.Notes)
		return st.UpdateVendor(v)
	case EntityAssets:
		a, ok := findAsset(st, vals)
		if !ok {
			return createEntity(st, entity, vals, defaultRole, true)
		}
		a.Name = firstNonEmpty(vals["name"], a.Name)
		a.Kind = firstNonEmpty(vals["kind"], a.Kind)
		a.Status = firstNonEmpty(vals["status"], a.Status)
		a.Serial = firstNonEmpty(vals["serial"], a.Serial)
		a.MAC = firstNonEmpty(vals["mac"], a.MAC)
		a.IP = firstNonEmpty(vals["ip"], a.IP)
		a.Notes = firstNonEmpty(vals["notes"], a.Notes)
		a.ExternalSource = firstNonEmpty(a.ExternalSource, "import")
		a.ExternalID = firstNonEmpty(vals["external_id"], a.ExternalID)
		if a.CustomFields == nil {
			a.CustomFields = map[string]any{}
		}
		for _, k := range []string{"system", "subsystem", "equipment_class", "failure_mode", "lifecycle_stage", "criticality", "owner", "acquisition_date"} {
			if vals[k] != "" {
				a.CustomFields[k] = vals[k]
			}
		}
		return st.UpdateAsset(a)
	case EntityParts:
		p, ok := findPart(st, vals)
		if !ok {
			return createEntity(st, entity, vals, defaultRole, true)
		}
		p.Name = firstNonEmpty(vals["name"], p.Name)
		p.SKU = firstNonEmpty(vals["sku"], p.SKU)
		if vals["qty_on_hand"] != "" {
			p.QtyOnHand, _ = strconv.ParseFloat(vals["qty_on_hand"], 64)
		}
		if vals["unit_cost"] != "" {
			p.UnitCost, _ = strconv.ParseFloat(vals["unit_cost"], 64)
		}
		if vals["reorder_level"] != "" {
			p.ReorderLevel, _ = strconv.ParseFloat(vals["reorder_level"], 64)
		}
		p.Notes = firstNonEmpty(vals["notes"], p.Notes)
		return st.UpdatePart(p)
	case EntityLocations:
		l, ok := findLocation(st, vals["name"])
		if !ok {
			return createEntity(st, entity, vals, defaultRole, true)
		}
		l.Kind = firstNonEmpty(vals["kind"], l.Kind)
		l.Notes = firstNonEmpty(vals["notes"], l.Notes)
		l.Color = firstNonEmpty(vals["color"], l.Color)
		return st.UpdateLocation(l)
	default:
		return nil
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func normalizeEmployment(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	switch s {
	case "", "1", "true", "yes", "active", "employed", "enabled":
		return "active"
	case "0", "false", "no", "terminated", "disabled", "inactive", "fired", "deactivated":
		return "terminated"
	default:
		return s
	}
}

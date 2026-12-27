package importhub

import (
	"strings"
)

// Canonical fields per entity (plus ISO 14224 / ISO 55000 extras on assets).
var canonicalFields = map[EntityType][]string{
	EntityPeople: {
		"username", "email", "display_name", "phone", "department", "job_title",
		"employee_id", "manager", "employment_status", "external_id", "role", "teams_email", "slack_handle",
	},
	EntityPayroll: {
		"username", "email", "display_name", "employee_id", "department", "job_title",
		"manager", "employment_status", "phone", "external_id", "hire_date", "pay_rate",
	},
	EntityVendors: {
		"name", "contact_name", "phone", "email", "specialties", "notes",
	},
	EntityAssets: {
		"name", "kind", "status", "serial", "mac", "ip", "location", "notes",
		"external_id", "license_info",
		// ISO 14224
		"system", "subsystem", "equipment_class", "failure_mode",
		// ISO 55000
		"lifecycle_stage", "criticality", "owner", "acquisition_date",
	},
	EntityParts: {
		"name", "sku", "qty_on_hand", "unit_cost", "reorder_level", "vendor", "notes", "manufacturer_life_days",
	},
	EntityLocations: {
		"name", "kind", "parent", "notes", "color",
	},
	EntityWorkOrders: {
		"number", "title", "description", "status", "priority", "asset", "location", "labor_hours", "cost",
	},
	EntityPM: {
		"name", "asset", "interval_days", "checklist", "notes",
	},
	EntityMeters: {
		"name", "unit", "asset", "location", "notes",
	},
	EntityCategories: {
		"name", "kind", "color", "notes",
	},
}

// synonymMap maps normalized header synonyms → canonical field.
// Covers Hippo, Fiix, UpKeep, Limble, MaintainX, Maximo, SAP PM, QuickBooks,
// Gusto, BambooHR, ADP, Workday, Entra ID, Google Workspace, Active Directory.
var synonymMap = map[string]string{
	// people / payroll / directory
	"username": "username", "user name": "username", "user": "username", "login": "username",
	"samaccountname": "username", "sAMAccountName": "username", "uid": "username", "userprincipalname": "email",
	"upn": "email", "mail": "email", "email": "email", "e-mail": "email", "emailaddress": "email",
	"work email": "email", "primary email": "email", "userprincipalname (upn)": "email",
	"displayname": "display_name", "display name": "display_name", "full name": "display_name",
	"name": "display_name", "cn": "display_name", "fn": "display_name", "employee name": "display_name",
	"givenname": "display_name", "firstname": "display_name", "first name": "display_name",
	"sn": "display_name", "lastname": "display_name", "last name": "display_name",
	"telephone": "phone", "telephonenumber": "phone", "phone": "phone", "mobile": "phone", "mobilephone": "phone",
	"department": "department", "dept": "department", "ou": "department", "division": "department",
	"title": "job_title", "job title": "job_title", "jobtitle": "job_title", "position": "job_title", "role": "role",
	"employeeid": "employee_id", "employee id": "employee_id", "employee #": "employee_id", "emp id": "employee_id",
	"worker id": "employee_id", "badge": "employee_id", "badge id": "employee_id",
	"manager": "manager", "manager email": "manager", "reports to": "manager", "supervisor": "manager",
	"status": "employment_status", "employment status": "employment_status", "employee status": "employment_status",
	"active": "employment_status", "account enabled": "employment_status", "useraccountcontrol": "employment_status",
	"objectguid": "external_id", "object id": "external_id", "azure id": "external_id", "id": "external_id",
	"external id": "external_id", "external_id": "external_id", "guid": "external_id", "dn": "external_id",
	"teams email": "teams_email", "teams_email": "teams_email", "slack": "slack_handle", "slack handle": "slack_handle",
	"hire date": "hire_date", "startdate": "hire_date", "start date": "hire_date", "pay rate": "pay_rate",

	// vendors
	"vendor": "name", "vendor name": "name", "company": "name", "company name": "name", "supplier": "name",
	"contact": "contact_name", "contact name": "contact_name", "contactname": "contact_name",
	"specialty": "specialties", "specialties": "specialties", "trade": "specialties",

	// assets / ISO 14224 / ISO 55000 / Maximo / SAP PM / Fiix / UpKeep / Limble / MaintainX / Hippo
	"asset": "name", "asset name": "name", "assetname": "name", "equipment": "name", "equipment name": "name",
	"asset tag": "external_id", "assettag": "external_id", "tag": "external_id", "barcode": "external_id",
	"serial": "serial", "serial number": "serial", "serialnumber": "serial", "s/n": "serial",
	"mac": "mac", "mac address": "mac", "macaddress": "mac",
	"ip": "ip", "ip address": "ip", "ipaddress": "ip",
	"asset type": "kind", "type": "kind", "kind": "kind", "category": "kind",
	"asset status": "status", "condition": "status",
	"location": "location", "site": "location", "building": "location", "room": "location",
	"notes": "notes", "description": "notes", "comment": "notes", "comments": "notes",
	"system": "system", "subsystem": "subsystem", "equipment class": "equipment_class", "equipmentclass": "equipment_class",
	"failure mode": "failure_mode", "failuremode": "failure_mode", "iso14224 class": "equipment_class",
	"lifecycle": "lifecycle_stage", "lifecycle stage": "lifecycle_stage", "criticality": "criticality",
	"owner": "owner", "acquisition date": "acquisition_date", "install date": "acquisition_date",
	"license": "license_info", "license info": "license_info",

	// parts / inventory
	"part": "name", "part name": "name", "item": "name", "item name": "name",
	"sku": "sku", "part number": "sku", "partnumber": "sku", "item number": "sku", "mpn": "sku",
	"qty": "qty_on_hand", "quantity": "qty_on_hand", "qty on hand": "qty_on_hand", "stock": "qty_on_hand",
	"on hand": "qty_on_hand", "qoh": "qty_on_hand",
	"unit cost": "unit_cost", "unitcost": "unit_cost", "cost": "unit_cost", "price": "unit_cost",
	"reorder": "reorder_level", "reorder level": "reorder_level", "min qty": "reorder_level",
	"life days": "manufacturer_life_days", "manufacturer life": "manufacturer_life_days",

	// locations
	"location name": "name", "parent": "parent", "parent location": "parent", "color": "color",

	// work orders
	"wo": "number", "wo number": "number", "work order": "number", "workorder": "number", "wonum": "number",
	"wo title": "title", "subject": "title", "priority": "priority", "labor hours": "labor_hours",

	// meters
	"meter": "name", "meter name": "name", "unit": "unit", "uom": "unit",
}

// DetectEntity guesses the entity type from headers and optional hint.
func DetectEntity(headers []string, hint EntityType) EntityType {
	if hint != "" && hint != EntityUnknown {
		return hint
	}
	scores := map[EntityType]int{}
	for _, h := range headers {
		canon := MapHeader(h)
		switch canon {
		case "username", "employee_id", "employment_status", "teams_email", "slack_handle", "manager":
			scores[EntityPeople] += 3
			scores[EntityPayroll] += 2
		case "hire_date", "pay_rate":
			scores[EntityPayroll] += 4
		case "specialties", "contact_name":
			scores[EntityVendors] += 4
		case "serial", "mac", "ip", "equipment_class", "failure_mode", "lifecycle_stage", "criticality":
			scores[EntityAssets] += 3
		case "sku", "qty_on_hand", "reorder_level", "unit_cost":
			scores[EntityParts] += 3
		case "parent", "color":
			scores[EntityLocations] += 1
		case "number", "priority", "labor_hours":
			scores[EntityWorkOrders] += 3
		case "interval_days", "checklist":
			scores[EntityPM] += 4
		case "unit":
			scores[EntityMeters] += 2
		}
		lh := strings.ToLower(strings.TrimSpace(h))
		if strings.Contains(lh, "vendor") || strings.Contains(lh, "supplier") {
			scores[EntityVendors] += 2
		}
		if strings.Contains(lh, "asset") || strings.Contains(lh, "equipment") {
			scores[EntityAssets] += 2
		}
		if strings.Contains(lh, "part") || strings.Contains(lh, "sku") {
			scores[EntityParts] += 2
		}
		if strings.Contains(lh, "payroll") || strings.Contains(lh, "employee") {
			scores[EntityPayroll] += 2
			scores[EntityPeople] += 1
		}
	}
	best := EntityUnknown
	bestN := 0
	for k, v := range scores {
		if v > bestN {
			bestN = v
			best = k
		}
	}
	if bestN == 0 {
		return EntityUnknown
	}
	return best
}

// MapHeader returns the canonical field for a source header (case/space insensitive).
// Prefer MapHeaderForEntity when the target entity is known: a bare "name" column is
// ambiguous (people/payroll → display_name; most CMMS entities → name).
func MapHeader(header string) string {
	key := normalizeKey(header)
	if v, ok := synonymMap[key]; ok {
		return v
	}
	// try without punctuation
	key2 := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == ' ' || r == '_' {
			return r
		}
		return -1
	}, key)
	key2 = strings.TrimSpace(strings.ReplaceAll(key2, "_", " "))
	if v, ok := synonymMap[key2]; ok {
		return v
	}
	return ""
}

// MapHeaderForEntity maps a source header with entity-aware disambiguation for "name".
func MapHeaderForEntity(header string, entity EntityType) string {
	if normalizeKey(header) == "name" {
		hasName, hasDisplay := false, false
		for _, c := range canonicalFields[entity] {
			switch c {
			case "name":
				hasName = true
			case "display_name":
				hasDisplay = true
			}
		}
		if hasDisplay && !hasName {
			return "display_name"
		}
		if hasName {
			return "name"
		}
		// Entity has neither (e.g. work_orders): do not force people-oriented display_name.
		return ""
	}
	return MapHeader(header)
}

func normalizeKey(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "_", " ")
	s = strings.Join(strings.Fields(s), " ")
	return s
}

// AutoMap builds column mappings for a table toward a target entity.
func AutoMap(headers []string, entity EntityType) []ColumnMapping {
	out := make([]ColumnMapping, 0, len(headers))
	used := map[string]bool{}
	for _, h := range headers {
		target := MapHeaderForEntity(h, entity)
		conf := 0.0
		syn := ""
		if target != "" {
			conf = 0.9
			syn = target
			if used[target] {
				conf = 0.5
			}
			used[target] = true
		} else {
			// soft match against canonical list
			nk := normalizeKey(h)
			for _, c := range canonicalFields[entity] {
				if nk == normalizeKey(c) || strings.Contains(nk, normalizeKey(c)) {
					target = c
					conf = 0.7
					break
				}
			}
		}
		out = append(out, ColumnMapping{Source: h, Target: target, Confidence: conf, SynonymOf: syn})
	}
	return out
}

// ApplyMapping projects a raw row through column mappings into canonical fields.
func ApplyMapping(row map[string]string, mappings []ColumnMapping) map[string]string {
	out := map[string]string{}
	for _, m := range mappings {
		if m.Target == "" {
			continue
		}
		if v, ok := row[m.Source]; ok && strings.TrimSpace(v) != "" {
			if existing, exists := out[m.Target]; exists && existing != "" {
				continue
			}
			out[m.Target] = strings.TrimSpace(v)
		}
	}
	return out
}

package importhub

import (
	"encoding/json"
	"strings"
)

// StarterCSV returns a downloadable starter CSV template for an entity category.
func StarterCSV(entity EntityType) (filename string, body string) {
	switch entity {
	case EntityPeople:
		return "people-template.csv", "username,email,display_name,phone,department,job_title,employee_id,manager,employment_status,external_id,role\ntech.one,tech.one@example.com,Tech One,555-0101,Maintenance,Technician,E1001,manager@example.com,active,ext-1001,Technician\n"
	case EntityPayroll:
		return "payroll-hr-template.csv", "employee_id,email,display_name,department,job_title,manager,employment_status,hire_date,phone\nE2001,jane@example.com,Jane Doe,Operations,Technician,boss@example.com,active,2024-01-15,555-0200\n"
	case EntityVendors:
		return "vendors-template.csv", "name,contact_name,phone,email,specialties,notes\nAcme Supply,Pat Lee,555-0300,parts@acme.example,HVAC;Electrical,Preferred HVAC vendor\n"
	case EntityAssets:
		return "assets-template.csv", "name,kind,status,serial,mac,ip,location,external_id,system,subsystem,equipment_class,failure_mode,lifecycle_stage,criticality,notes\nAHU-1,equipment,operational,SN-AHU-1,,,Plant Floor,asset-ahu-1,HVAC,Air Handling,AHU,Bearing failure,operate,high,ISO 14224 sample\n"
	case EntityParts:
		return "parts-template.csv", "name,sku,qty_on_hand,unit_cost,reorder_level,notes,manufacturer_life_days\nBelt A42,BLT-A42,12,18.50,4,Drive belt,365\n"
	case EntityLocations:
		return "locations-template.csv", "name,kind,parent,notes,color\nMain Plant,building,,Primary facility,#2563eb\n"
	case EntityWorkOrders:
		return "work-orders-template.csv", "number,title,description,status,priority,asset,location,labor_hours,cost\nWO-1001,Replace belt,Drive belt worn,open,medium,AHU-1,Main Plant,1.5,45\n"
	case EntityPM:
		return "pm-template.csv", "name,asset,interval_days,checklist,notes\nMonthly AHU Inspect,AHU-1,30,Check filters;Listen for bearing noise,Inspect-first\n"
	case EntityMeters:
		return "meters-template.csv", "name,unit,asset,location,notes\nRuntime Hours,hours,AHU-1,Main Plant,Hour meter\n"
	case EntityCategories:
		return "categories-template.csv", "name,kind,color,notes\nHVAC,asset,#0ea5e9,Heating and cooling\n"
	default:
		return "import-template.csv", "name,notes\nSample,Edit this template\n"
	}
}

// StarterJSON returns a JSON array starter template.
func StarterJSON(entity EntityType) (filename string, body string) {
	_, csvBody := StarterCSV(entity)
	lines := strings.Split(strings.TrimSpace(csvBody), "\n")
	if len(lines) < 2 {
		b, _ := json.MarshalIndent([]map[string]string{}, "", "  ")
		return string(entity) + "-template.json", string(b) + "\n"
	}
	headers := strings.Split(lines[0], ",")
	row := strings.Split(lines[1], ",")
	m := map[string]string{}
	for i, h := range headers {
		if i < len(row) {
			m[h] = row[i]
		}
	}
	b, _ := json.MarshalIndent([]map[string]string{m}, "", "  ")
	return string(entity) + "-template.json", string(b) + "\n"
}

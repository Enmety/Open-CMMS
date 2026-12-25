package seed

import (
	"encoding/json"
	"fmt"
	"time"

	"open-cmms/internal/auth"
	"open-cmms/internal/models"
	"open-cmms/internal/store"
)

func jsonMarshal(v any) (string, error) {
	b, err := json.Marshal(v)
	return string(b), err
}

const (
	DemoAdminUser  = "admin"
	DemoAdminPass  = "ChangeMe-Admin-1!"
	DemoTechUser   = "tech"
	DemoTechPass   = "ChangeMe-Tech-1!"
	DemoViewerUser = "viewer"
	DemoViewerPass = "ChangeMe-View-1!"
)

func ptr[T any](v T) *T { return &v }

func EnsureDemo(st *store.Store) error {
	n, err := st.UserCount()
	if err != nil {
		return err
	}
	if n > 0 {
		if err := EnsureV11(st); err != nil {
			return err
		}
		return st.EnsureGenericAssetFields()
	}
	return LoadDemo(st)
}

func LoadDemo(st *store.Store) error {
	admin, err := st.CreateUser(DemoAdminUser, DemoAdminPass, string(auth.RoleAdmin), auth.Preset(auth.RoleAdmin))
	if err != nil {
		return err
	}
	if _, err := st.CreateUser(DemoTechUser, DemoTechPass, string(auth.RoleTech), auth.Preset(auth.RoleTech)); err != nil {
		return err
	}
	if _, err := st.CreateUser(DemoViewerUser, DemoViewerPass, string(auth.RoleViewer), auth.Preset(auth.RoleViewer)); err != nil {
		return err
	}
	_ = st.SetSetting("org_name", "Sample Facility")
	_ = st.SetSetting("theme", "bright")

	studio, err := st.CreateLocation(models.Location{Name: "Media Studio Building", Kind: "building", Notes: "Sample Facility demo building"})
	if err != nil {
		return err
	}
	shop, err := st.CreateLocation(models.Location{Name: "Shop Building", Kind: "building"})
	if err != nil {
		return err
	}
	suiteA, _ := st.CreateLocation(models.Location{Name: "Edit Suite A", Kind: "room", ParentID: &studio.ID})
	suiteB, _ := st.CreateLocation(models.Location{Name: "Edit Suite B", Kind: "room", ParentID: &studio.ID})
	control, _ := st.CreateLocation(models.Location{Name: "Control Room", Kind: "room", ParentID: &studio.ID})
	hallway, _ := st.CreateLocation(models.Location{Name: "Media Hallway", Kind: "area", ParentID: &studio.ID})
	bay, _ := st.CreateLocation(models.Location{Name: "Shop Bay 1", Kind: "room", ParentID: &shop.ID})
	cage, _ := st.CreateLocation(models.Location{Name: "Parts Cage", Kind: "area", ParentID: &shop.ID})

	vendorA, _ := st.CreateVendor(models.Vendor{Name: "Northline Supply", ContactName: "Alex Rivera", Phone: "555-0100", Email: "parts@example.test"})
	vendorB, _ := st.CreateVendor(models.Vendor{Name: "Harbor Electric", ContactName: "Sam Chen", Phone: "555-0142", Email: "orders@example.test"})

	mac1, _ := st.CreateAsset(models.Asset{
		Name: "EDIT-WS-01", Kind: "workstation", LocationID: &suiteA.ID, Status: "operational",
		MAC: "02:00:00:00:00:11", IP: "10.10.4.11", Serial: "WS-1001",
		LicenseInfo:  "Edit Suite license: active (sample)",
		CustomFields: map[string]any{"assigned_role": "Suite A lead", "os": "sample-os"},
	})
	_, _ = st.CreateAsset(models.Asset{
		Name: "EDIT-WS-02", Kind: "workstation", LocationID: &suiteB.ID, Status: "watch",
		MAC: "02:00:00:00:00:12", IP: "10.10.4.12", Serial: "WS-1002",
		LicenseInfo:  "Edit Suite license: expires in 21 days (sample)",
		CustomFields: map[string]any{"assigned_role": "Suite B lead", "warranty_ends": "2027-03-01"},
	})
	ups, _ := st.CreateAsset(models.Asset{
		Name: "STUDIO-UPS-01", Kind: "equipment", LocationID: &control.ID, Status: "watch",
		Serial: "UPS-4401", CustomFields: map[string]any{"battery_installed": "2024-06-15"},
	})
	hvac, _ := st.CreateAsset(models.Asset{
		Name: "STUDIO-HVAC-01", Kind: "equipment", LocationID: &studio.ID, Status: "operational",
		Serial: "HVAC-210", Notes: "Intake filters inspected on wear, not a blind calendar swap",
	})
	compressor, _ := st.CreateAsset(models.Asset{
		Name: "SHOP-COMPRESSOR-01", Kind: "equipment", LocationID: &bay.ID, Status: "operational",
		Serial: "CMP-88", MAC: "02:00:00:00:00:21", IP: "10.10.8.21",
	})
	_, _ = st.CreateAsset(models.Asset{
		Name: "COMP-MOTOR", Kind: "component", ParentAssetID: &compressor.ID, LocationID: &bay.ID, Status: "operational",
		Serial: "MTR-88A",
	})

	pins := make([]map[string]any, 0, 10)
	statuses := []string{"working", "working", "working", "flickering", "working", "working", "flickering", "out", "working", "working"}
	var lightIDs []int64
	fixture, _ := st.CreateAsset(models.Asset{
		Name: "Hallway Overhead Fixtures", Kind: "equipment", LocationID: &hallway.ID, Status: "watch",
		Notes: "Ten numbered overhead lights. Click a pin to inspect or open a work order.",
	})
	for i := 1; i <= 10; i++ {
		stt := statuses[i-1]
		assetStatus := "operational"
		if stt == "flickering" {
			assetStatus = "watch"
		}
		if stt == "out" {
			assetStatus = "down"
		}
		light, _ := st.CreateAsset(models.Asset{
			Name: fmt.Sprintf("L-%02d", i), Kind: "component", ParentAssetID: &fixture.ID, LocationID: &hallway.ID,
			Status: assetStatus, CustomFields: map[string]any{"bulb": bulbFor(i), "ballast": ballastFor(i)},
		})
		lightIDs = append(lightIDs, light.ID)
		pins = append(pins, map[string]any{
			"id": light.Name, "asset_id": light.ID, "label": light.Name,
			"x": 8 + ((i-1)%5)*18, "y": 18 + ((i-1)/5)*42, "status": stt,
		})
	}
	fixture.FixtureLayout = map[string]any{"title": "Media Hallway · 10 overhead fixtures", "pins": pins}
	_ = st.UpdateAsset(fixture)

	filterLife, rodLife, bulbLife, battLife := 90, 365, 730, 1460
	filter, _ := st.CreatePart(models.Part{Name: "HVAC intake filter", SKU: "FLT-20x25", VendorID: &vendorA.ID, QtyOnHand: 12, UnitCost: 18, ManufacturerLifeDays: &filterLife})
	rod, _ := st.CreatePart(models.Part{Name: "Thermal rod", SKU: "ROD-TH-1", VendorID: &vendorA.ID, QtyOnHand: 6, UnitCost: 42, ManufacturerLifeDays: &rodLife})
	bulb, _ := st.CreatePart(models.Part{Name: "LED tube 4 ft", SKU: "LED-T8-4", VendorID: &vendorB.ID, QtyOnHand: 20, UnitCost: 9, ManufacturerLifeDays: &bulbLife})
	batt, _ := st.CreatePart(models.Part{Name: "UPS battery pack", SKU: "UPS-BAT-1", VendorID: &vendorB.ID, QtyOnHand: 2, UnitCost: 210, ManufacturerLifeDays: &battLife})
	_ = cage

	pmHVAC, _ := st.CreatePM(models.PMSchedule{
		Name: "HVAC intake filter inspect", AssetID: &hvac.ID, LocationID: &studio.ID,
		IntervalDays: 21, WearNotes: "Wear-tuned to 3 weeks after 6 of 10 filters were dirty",
		NextDue: daysFromNow(9), LastInspected: daysFromNow(-12), Approved: true,
		Checklist: []string{"Inspect filter dirt load", "Check motor temperature", "Replace only worn filters"},
	})
	pmUPS, _ := st.CreatePM(models.PMSchedule{
		Name: "UPS battery load check", AssetID: &ups.ID, LocationID: &control.ID,
		IntervalDays: 90, WearNotes: "Runtime dropped from 11 min to 9 min; watch",
		NextDue: daysFromNow(70), LastInspected: daysFromNow(-20), Approved: true,
		Checklist: []string{"Inspect terminals", "Run load test", "Replace battery only if runtime fails"},
	})
	pmLights, _ := st.CreatePM(models.PMSchedule{
		Name: "Hallway fixture inspect", AssetID: &fixture.ID, LocationID: &hallway.ID,
		IntervalDays: 30, WearNotes: "Inspect bulb, then ballast; do not blind-relamp",
		NextDue: daysFromNow(18), LastInspected: daysFromNow(-12), Approved: false,
		Checklist: []string{"Walk L-01 to L-10", "Note flicker vs out", "Inspect ballast before replacing bulb"},
	})
	_, _ = st.CreatePM(models.PMSchedule{
		Name: "Edit workstation dust and fans", AssetID: &mac1.ID, LocationID: &suiteA.ID,
		IntervalDays: 42, WearNotes: "Clean, keep interval",
		NextDue: daysFromNow(11), LastInspected: daysFromNow(-31), Approved: true,
		Checklist: []string{"Inspect dust", "Listen for fan rattle", "Clean only if needed"},
	})

	wo1, _ := st.CreateWorkOrder(models.WorkOrder{
		Title: "Inspect flickering fixture", Description: "Inspect bulb, then ballast. Do not blind-replace.",
		AssetID: &lightIDs[3], LocationID: &hallway.ID, Priority: "normal", Status: "open",
		IsPM: false, InspectFirst: true, CustomFields: map[string]any{"parts_on_hand": "2 LED tubes"},
	})
	_, _ = st.CreateWorkOrder(models.WorkOrder{
		Title: "Fixture dark, check bulb then ballast", AssetID: &lightIDs[7], LocationID: &hallway.ID,
		Priority: "high", Status: "open", InspectFirst: true,
	})
	wo3, _ := st.CreateWorkOrder(models.WorkOrder{
		Title: "UPS battery load check", AssetID: &ups.ID, LocationID: &control.ID,
		Priority: "normal", Status: "in_progress", IsPM: true, PMScheduleID: &pmUPS.ID, InspectFirst: true, AssigneeID: &admin.ID,
	})
	closed := time.Now().UTC().Add(-20 * 24 * time.Hour).Format(time.RFC3339)
	wo4, _ := st.CreateWorkOrder(models.WorkOrder{
		Title: "Inspect HVAC intake filters", AssetID: &hvac.ID, LocationID: &studio.ID,
		Priority: "normal", Status: "done", IsPM: true, PMScheduleID: &pmHVAC.ID, InspectFirst: true,
		InspectionNotes: "6 of 10 dirty; interval set to 3 wk", LaborHours: 1.5, Cost: 108, ClosedAt: closed,
	})
	_, _ = st.CreateWorkOrder(models.WorkOrder{
		Title: "GPU fan rattle after dust load", AssetID: &mac1.ID, LocationID: &suiteA.ID,
		Priority: "low", Status: "done", LaborHours: 0.5, Cost: 0,
		CreatedAt: time.Now().UTC().Add(-120 * 24 * time.Hour).Format(time.RFC3339),
	})
	_, _ = st.CreateWorkOrder(models.WorkOrder{
		Title: "Thermal rod failed early on render enclosure", AssetID: &mac1.ID, LocationID: &suiteA.ID,
		Priority: "normal", Status: "done", LaborHours: 1, Cost: 85,
		CreatedAt: time.Now().UTC().Add(-80 * 24 * time.Hour).Format(time.RFC3339),
	})
	_, _ = st.CreateWorkOrder(models.WorkOrder{
		Title: "L-04 flicker, inspect bulb then ballast", AssetID: &lightIDs[3], LocationID: &hallway.ID,
		Priority: "normal", Status: "done", InspectFirst: true, LaborHours: 0.4, Cost: 9,
		CreatedAt: time.Now().UTC().Add(-50 * 24 * time.Hour).Format(time.RFC3339),
	})
	_, _ = st.CreateWorkOrder(models.WorkOrder{
		Title: "Compressor belt inspect", AssetID: &compressor.ID, LocationID: &bay.ID,
		Priority: "low", Status: "done", IsPM: true, InspectFirst: true, LaborHours: 0.5, Cost: 0,
	})
	_ = pmLights
	_ = wo1
	_ = wo3

	actualFilter, actualRod, actualBulb, actualBatt := 45, 210, 400, 1100
	_, _ = st.CreatePartUsage(models.PartUsage{PartID: filter.ID, WorkOrderID: &wo4.ID, AssetID: &hvac.ID, Qty: 6, InstalledAt: daysFromNow(-50), RemovedAt: daysFromNow(-12), ActualLifeDays: &actualFilter, Notes: "Pulled dirty filters after inspect"})
	_, _ = st.CreatePartUsage(models.PartUsage{PartID: rod.ID, AssetID: &mac1.ID, Qty: 1, InstalledAt: daysFromNow(-220), RemovedAt: daysFromNow(-10), ActualLifeDays: &actualRod})
	_, _ = st.CreatePartUsage(models.PartUsage{PartID: bulb.ID, AssetID: &lightIDs[2], Qty: 1, InstalledAt: daysFromNow(-400), RemovedAt: daysFromNow(-20), ActualLifeDays: &actualBulb})
	_, _ = st.CreatePartUsage(models.PartUsage{PartID: batt.ID, AssetID: &ups.ID, Qty: 1, InstalledAt: daysFromNow(-1100), ActualLifeDays: &actualBatt, Notes: "Still in service; last measured life"})
	_, _ = st.CreatePartUsage(models.PartUsage{PartID: filter.ID, Qty: 2, InstalledAt: daysFromNow(-80), CreatedAt: daysFromNow(-80)})

	defs := []models.CustomFieldDef{
		{Entity: "asset", FieldKey: "assigned_role", Label: "Assigned role", FieldType: "text", Category: "it", SortOrder: 0},
		{Entity: "asset", FieldKey: "os", Label: "OS", FieldType: "text", Category: "it", SortOrder: 1},
		{Entity: "asset", FieldKey: "warranty_ends", Label: "Warranty ends", FieldType: "text", Category: "all", SortOrder: 2},
		{Entity: "asset", FieldKey: "battery_installed", Label: "Battery installed", FieldType: "text", Category: "it", SortOrder: 3},
		{Entity: "work_order", FieldKey: "parts_on_hand", Label: "Parts on hand", FieldType: "text", Category: "all", SortOrder: 0},
	}
	for _, d := range defs {
		if _, err := st.CreateCustomFieldDef(d); err != nil {
			return err
		}
	}

	_ = st.Audit(&admin.ID, admin.Username, "seed", "system", "demo", "Loaded Sample Facility / Media Studio & Shop demo data")
	return EnsureV11(st)
}

func EnsureV11(st *store.Store) error {
	if st.Setting("sample_cleared", "") == "1" {
		return st.EnsureGenericAssetFields()
	}
	if st.Setting("v11_seeded", "") == "1" {
		return st.EnsureGenericAssetFields()
	}
	if err := seedCampus(st); err != nil {
		return err
	}
	if err := seedDailyHistory(st); err != nil {
		return err
	}
	if err := st.SetSetting("v11_seeded", "1"); err != nil {
		return err
	}
	return st.EnsureGenericAssetFields()
}

func seedCampus(st *store.Store) error {
	if st.Setting("campus_map", "") != "" {
		return nil
	}
	type bldg struct {
		name, kind string
		x, y, w, d, h float64
		color string
		floors []string
		rooms []string
		assets []string
	}
	specs := []bldg{
		{"Main Sanctuary / Studio", "building", 40, 70, 170, 120, 78, "#2f6f9f", []string{"Roof", "Top Floor", "2nd Floor", "1st Floor"}, []string{"Roof Deck", "Camera Loft", "Studio Floor", "Sanctuary Floor"}, []string{"ROOF-ANTENNA-01", "CAM-LOFT-01", "STUDIO-CAM-02", "SANCT-HVAC-01"}},
		{"Fellowship / Office", "building", 250, 90, 140, 100, 62, "#3f8f6b", []string{"Roof", "Top Floor", "1st Floor"}, []string{"Office Roof", "Admin Suite", "Fellowship Hall"}, []string{"OFFICE-RTU-01", "ADMIN-PC-01", "HALL- fridge"}},
		{"Mechanical / HVAC Shed", "building", 80, 230, 110, 80, 48, "#c47b2b", []string{"Roof", "1st Floor"}, []string{"Shed Roof", "Mechanical Room"}, []string{"SHED-EXHAUST-01", "BOILER-01"}},
		{"Metal / Maintenance Shop", "building", 240, 230, 150, 95, 54, "#8a4b3a", []string{"Roof", "1st Floor"}, []string{"Shop Roof", "Bay Floor"}, []string{"SHOP-VENT-01", "SHOP-PRESS-01"}},
	}
	// fix accidental space in asset name
	specs[1].assets[2] = "HALL-FRIDGE-01"

	campus := map[string]any{"title": "Sample Facility Campus", "buildings": []map[string]any{}}
	buildings := []map[string]any{}
	for _, spec := range specs {
		loc, err := st.CreateLocation(models.Location{Name: spec.name, Kind: spec.kind, Notes: "V1.1 campus sample building"})
		if err != nil {
			return err
		}
		floors := []map[string]any{}
		for i, floorName := range spec.floors {
			room, _ := st.CreateLocation(models.Location{Name: spec.rooms[i], Kind: "room", ParentID: &loc.ID})
			assetName := spec.assets[min(i, len(spec.assets)-1)]
			status := "operational"
			pinStatus := "working"
			if i == len(spec.floors)-1 && spec.name == "Metal / Maintenance Shop" {
				status = "watch"
				pinStatus = "flickering"
			}
			asset, _ := st.CreateAsset(models.Asset{
				Name: assetName, Kind: "equipment", LocationID: &room.ID, Status: status,
				CustomFields: map[string]any{"floor": floorName, "building": spec.name},
			})
			floors = append(floors, map[string]any{
				"id": floorName, "label": floorName, "room": spec.rooms[i],
				"pins": []map[string]any{{
					"id": assetName, "label": assetName, "asset_id": asset.ID, "location_id": room.ID,
					"x": 35 + float64(i*8), "y": 40 + float64(i*6), "status": pinStatus,
				}},
			})
		}
		buildings = append(buildings, map[string]any{
			"id": loc.ID, "name": spec.name, "x": spec.x, "y": spec.y, "w": spec.w, "d": spec.d, "h": spec.h,
			"color": spec.color, "floors": floors,
		})
	}
	campus["buildings"] = buildings
	raw, _ := jsonMarshal(campus)
	return st.SetSetting("campus_map", raw)
}

func seedDailyHistory(st *store.Store) error {
	wos, err := st.ListWorkOrders()
	if err != nil {
		return err
	}
	if len(wos) >= 80 {
		return nil
	}
	assets, err := st.ListAssets()
	if err != nil {
		return err
	}
	parts, err := st.ListParts()
	if err != nil {
		return err
	}
	if len(assets) == 0 {
		return nil
	}
	now := time.Now().UTC()
	for i := 365; i >= 0; i-- {
		day := now.AddDate(0, 0, -i)
		asset := assets[i%len(assets)]
		isPM := i%3 == 0
		status := "done"
		if i < 2 {
			status = "open"
		}
		cost := float64((i % 7) * 12)
		_, _ = st.CreateWorkOrder(models.WorkOrder{
			Title:     historyTitle(i, isPM),
			AssetID:   &asset.ID,
			LocationID: asset.LocationID,
			Priority:  "normal",
			Status:    status,
			IsPM:      isPM,
			InspectFirst: true,
			LaborHours: 0.5 + float64(i%4)*0.25,
			Cost:      cost,
			CreatedAt: day.Format(time.RFC3339),
		})
		if len(parts) > 0 && i%2 == 0 {
			part := parts[i%len(parts)]
			_, _ = st.CreatePartUsage(models.PartUsage{
				PartID: part.ID, AssetID: &asset.ID, Qty: 1 + float64(i%3),
				InstalledAt: day.Format("2006-01-02"), CreatedAt: day.Format(time.RFC3339),
			})
		}
	}
	for _, p := range parts {
		_ = st.UpdatePart(p)
	}
	return nil
}

func historyTitle(i int, pm bool) string {
	if pm {
		return "Inspect-first PM sample day"
	}
	if i%5 == 0 {
		return "Reactive inspect after fault"
	}
	return "Logged maintenance sample"
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func bulbFor(i int) string {
	if i == 3 || i == 4 || i == 7 || i == 8 {
		return "Fluorescent T8"
	}
	return "LED tube 4 ft"
}

func ballastFor(i int) string {
	if i == 3 || i == 4 || i == 7 || i == 8 {
		return "Magnetic"
	}
	return "Electronic"
}

func daysFromNow(days int) string {
	return time.Now().UTC().Add(time.Duration(days) * 24 * time.Hour).Format("2006-01-02")
}

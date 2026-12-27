package httpapi

import (
	"io"
	"net/http"
	"strings"

	"open-cmms/internal/industrial"
	"open-cmms/internal/models"
)

func (s *Server) requireIndustrialPerm(w http.ResponseWriter, cu ctxUser) bool {
	if authIsAdmin(cu) || s.hasFeaturePerm(cu.User, "manage_integrations") {
		return true
	}
	writeJSON(w, http.StatusForbidden, map[string]string{"error": "industrial discovery requires Admin or manage_integrations"})
	return false
}

func (s *Server) industrialDemoScan(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	writeJSON(w, http.StatusOK, industrial.DemoPlantScan())
}

func (s *Server) industrialProbe(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireIndustrialPerm(w, cu) {
		return
	}
	var in industrial.ProbeTarget
	if err := readJSON(r, &in); err != nil || strings.TrimSpace(in.Host) == "" {
		writeJSON(w, 400, map[string]string{"error": "host and protocol required"})
		return
	}
	result, err := industrial.Probe(in)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func (s *Server) industrialImport(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireIndustrialPerm(w, cu) {
		return
	}
	var in struct {
		Demo    bool                 `json:"demo"`
		Devices []industrial.Device  `json:"devices"`
	}
	_ = readJSON(r, &in)
	devices := in.Devices
	if in.Demo || len(devices) == 0 {
		devices = industrial.DemoPlantScan().Devices
	}
	created, updated, meters := 0, 0, 0
	locCache := map[string]int64{}
	for _, d := range devices {
		buildingID, roomID := s.ensureIndustrialLocations(d, locCache)
		locID := roomID
		if locID == 0 {
			locID = buildingID
		}
		var locPtr *int64
		if locID > 0 {
			locPtr = &locID
		}
		cf := map[string]any{}
		if d.System != "" {
			cf["system"] = d.System
		}
		if d.Subsystem != "" {
			cf["subsystem"] = d.Subsystem
		}
		if d.EquipmentClass != "" {
			cf["equipment_class"] = d.EquipmentClass
		}
		cf["protocol"] = string(d.Protocol)
		existing, err := s.Store.FindAssetByExternal("industrial", d.ExternalID)
		a := models.Asset{
			Name: d.Name, Kind: firstNonEmpty(d.Kind, "equipment"), Status: "operational",
			IP: d.IP, Serial: d.Serial, LocationID: locPtr, ExternalSource: "industrial", ExternalID: d.ExternalID,
			Notes: d.Notes, CustomFields: cf, LicenseInfo: d.Model,
		}
		if err == nil && existing.ID > 0 {
			a.ID = existing.ID
			a.CustomFields = existing.CustomFields
			if a.CustomFields == nil {
				a.CustomFields = map[string]any{}
			}
			for k, v := range cf {
				a.CustomFields[k] = v
			}
			if err := s.Store.UpdateAsset(a); err == nil {
				updated++
			}
		} else {
			if _, err := s.Store.CreateAsset(a); err == nil {
				created++
			}
		}
		if d.MeterName != "" {
			_, _ = s.Store.CreateMeter(models.Meter{
				Name: d.MeterName + " · " + d.Name, Unit: firstNonEmpty(d.MeterUnit, "raw"), MeterType: "gauge",
			})
			meters++
		}
	}
	s.audit(cu, "import", "industrial", 0, "plant discovery import")
	writeJSON(w, http.StatusOK, map[string]any{
		"created": created, "updated": updated, "meters_created": meters, "total": len(devices),
	})
}

func (s *Server) ensureIndustrialLocations(d industrial.Device, cache map[string]int64) (buildingID, roomID int64) {
	if d.Building != "" {
		key := "b:" + d.Building
		if id, ok := cache[key]; ok {
			buildingID = id
		} else if loc, ok := findLocByName(s, d.Building); ok {
			buildingID = loc.ID
			cache[key] = buildingID
		} else {
			created, err := s.Store.CreateLocation(models.Location{Name: d.Building, Kind: "building"})
			if err == nil {
				buildingID = created.ID
				cache[key] = buildingID
			}
		}
	}
	if d.Room != "" {
		key := "r:" + d.Building + "/" + d.Room
		if id, ok := cache[key]; ok {
			roomID = id
		} else if loc, ok := findLocByName(s, d.Room); ok {
			roomID = loc.ID
			cache[key] = roomID
		} else {
			var parent *int64
			if buildingID > 0 {
				parent = &buildingID
			}
			created, err := s.Store.CreateLocation(models.Location{Name: d.Room, Kind: "room", ParentID: parent})
			if err == nil {
				roomID = created.ID
				cache[key] = roomID
			}
		}
	}
	return
}

func findLocByName(s *Server, name string) (models.Location, bool) {
	list, err := s.Store.ListLocations()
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

func (s *Server) industrialImportTags(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireIndustrialPerm(w, cu) {
		return
	}
	var tags []industrial.TagRecord
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/") {
		if err := r.ParseMultipartForm(16 << 20); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		if r.FormValue("demo") == "1" {
			tags = industrial.DemoTags()
		} else {
			file, hdr, err := r.FormFile("file")
			if err != nil {
				writeJSON(w, 400, map[string]string{"error": "file required"})
				return
			}
			defer file.Close()
			raw, err := io.ReadAll(io.LimitReader(file, 16<<20))
			if err != nil {
				writeJSON(w, 400, map[string]string{"error": err.Error()})
				return
			}
			tags, err = industrial.ParseTagFile(hdr.Filename, raw)
			if err != nil {
				writeJSON(w, 400, map[string]string{"error": err.Error()})
				return
			}
		}
	} else {
		var in struct {
			Demo bool                   `json:"demo"`
			Tags []industrial.TagRecord `json:"tags"`
		}
		_ = readJSON(r, &in)
		if in.Demo || len(in.Tags) == 0 {
			tags = industrial.DemoTags()
		} else {
			tags = in.Tags
		}
	}
	created, meters := 0, 0
	for _, t := range tags {
		ext := firstNonEmpty(t.ExternalID, "tag-"+t.Name)
		existing, err := s.Store.FindAssetByExternal("plc_tag", ext)
		a := models.Asset{
			Name: t.Name, Kind: "component", Status: "operational",
			ExternalSource: "plc_tag", ExternalID: ext,
			Notes: firstNonEmpty(t.Notes, "PLC tag "+t.Address),
			CustomFields: map[string]any{"address": t.Address, "data_type": t.DataType, "parent_asset": t.AssetName},
		}
		if err == nil && existing.ID > 0 {
			a.ID = existing.ID
			_ = s.Store.UpdateAsset(a)
		} else {
			if _, err := s.Store.CreateAsset(a); err == nil {
				created++
			}
		}
		_, _ = s.Store.CreateMeter(models.Meter{
			Name: t.Name, Unit: firstNonEmpty(t.Unit, "raw"), MeterType: firstNonEmpty(t.DataType, "gauge"),
		})
		meters++
	}
	writeJSON(w, http.StatusOK, map[string]any{"tags": len(tags), "assets_created": created, "meters_created": meters})
}

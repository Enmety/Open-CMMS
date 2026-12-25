package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"open-cmms/internal/models"
	"open-cmms/internal/unifi"
)

func (s *Server) loadUniFiConfig() unifi.Config {
	key := s.Store.Setting("unifi_api_key", "")
	return unifi.Config{
		URL:           s.Store.Setting("unifi_url", ""),
		APIKey:        key,
		HasAPIKey:     strings.TrimSpace(key) != "",
		InsecureTLS:   s.Store.Setting("unifi_insecure_tls", "true") != "false",
		AutoWOOffline: s.Store.Setting("unifi_auto_wo_offline", "true") != "false",
		Enabled:       s.Store.Setting("unifi_enabled", "false") == "true",
	}
}

func (s *Server) publicUniFiConfig() unifi.Config {
	cfg := s.loadUniFiConfig()
	cfg.APIKey = ""
	return cfg
}

func (s *Server) getUniFiConfig(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	assets, _ := s.Store.ListAssets()
	count := 0
	for _, a := range assets {
		if a.ExternalSource == "unifi" {
			count++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"config":         s.publicUniFiConfig(),
		"imported_count": count,
	})
}

func (s *Server) putUniFiConfig(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireFeaturePerm(w, cu, "manage_integrations") {
		return
	}
	var in struct {
		URL           string `json:"url"`
		APIKey        string `json:"api_key"`
		ClearAPIKey   bool   `json:"clear_api_key"`
		InsecureTLS   *bool  `json:"insecure_tls"`
		AutoWOOffline *bool  `json:"auto_wo_offline"`
		Enabled       *bool  `json:"enabled"`
	}
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid payload"})
		return
	}
	_ = s.Store.SetSetting("unifi_url", strings.TrimSpace(in.URL))
	if in.ClearAPIKey {
		_ = s.Store.SetSetting("unifi_api_key", "")
	} else if strings.TrimSpace(in.APIKey) != "" {
		_ = s.Store.SetSetting("unifi_api_key", strings.TrimSpace(in.APIKey))
	}
	if in.InsecureTLS != nil {
		_ = s.Store.SetSetting("unifi_insecure_tls", fmt.Sprintf("%t", *in.InsecureTLS))
	}
	if in.AutoWOOffline != nil {
		_ = s.Store.SetSetting("unifi_auto_wo_offline", fmt.Sprintf("%t", *in.AutoWOOffline))
	}
	if in.Enabled != nil {
		_ = s.Store.SetSetting("unifi_enabled", fmt.Sprintf("%t", *in.Enabled))
	}
	s.audit(cu, "update", "unifi_integration", 0, strings.TrimSpace(in.URL))
	writeJSON(w, http.StatusOK, map[string]any{"config": s.publicUniFiConfig()})
}

func (s *Server) scanUniFi(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	cfg := s.loadUniFiConfig()
	var in struct {
		URL         string `json:"url"`
		APIKey      string `json:"api_key"`
		InsecureTLS *bool  `json:"insecure_tls"`
	}
	_ = readJSON(r, &in)
	if strings.TrimSpace(in.URL) != "" {
		cfg.URL = strings.TrimSpace(in.URL)
	}
	if strings.TrimSpace(in.APIKey) != "" {
		cfg.APIKey = strings.TrimSpace(in.APIKey)
	}
	if in.InsecureTLS != nil {
		cfg.InsecureTLS = *in.InsecureTLS
	}
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	res := unifi.Discover(ctx, cfg)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) demoScanUniFi(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	writeJSON(w, http.StatusOK, unifi.ScanResult{
		Source:        "demo",
		ControllerURL: "https://unifi.campus.demo (Simulated Campus)",
		Devices:       unifi.DemoCampusDevices(),
	})
}

func (s *Server) importUniFi(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireFeaturePerm(w, cu, "manage_integrations") {
		return
	}
	var in struct {
		Demo    bool                     `json:"demo"`
		Devices []unifi.DiscoveredDevice `json:"devices"`
	}
	_ = readJSON(r, &in)
	devices := in.Devices
	if in.Demo || len(devices) == 0 {
		devices = unifi.DemoCampusDevices()
	}

	locs, err := s.Store.ListLocations()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	buildingByName := map[string]models.Location{}
	roomByKey := map[string]models.Location{}
	for _, l := range locs {
		if l.Kind == "building" {
			buildingByName[strings.ToLower(l.Name)] = l
		} else {
			parentKey := int64(0)
			if l.ParentID != nil {
				parentKey = *l.ParentID
			}
			roomByKey[fmt.Sprintf("%d:%s", parentKey, strings.ToLower(l.Name))] = l
		}
	}

	locationsCreated := 0
	ensureLocation := func(buildingName, roomName string) (*int64, error) {
		buildingName = strings.TrimSpace(buildingName)
		roomName = strings.TrimSpace(roomName)
		if buildingName == "" {
			buildingName = "Main Campus"
		}
		bKey := strings.ToLower(buildingName)
		b, ok := buildingByName[bKey]
		if !ok {
			created, err := s.Store.CreateLocation(models.Location{
				Name:  buildingName,
				Kind:  "building",
				Notes: "Discovered via Ubiquiti UniFi",
			})
			if err != nil {
				return nil, err
			}
			b = created
			buildingByName[bKey] = b
			locationsCreated++
		}
		if roomName == "" {
			id := b.ID
			return &id, nil
		}
		rKey := fmt.Sprintf("%d:%s", b.ID, strings.ToLower(roomName))
		rm, ok := roomByKey[rKey]
		if !ok {
			parentID := b.ID
			created, err := s.Store.CreateLocation(models.Location{
				Name:     roomName,
				Kind:     "room",
				ParentID: &parentID,
				Notes:    "Discovered via Ubiquiti UniFi",
			})
			if err != nil {
				return nil, err
			}
			rm = created
			roomByKey[rKey] = rm
			locationsCreated++
		}
		id := rm.ID
		return &id, nil
	}

	createdCount, updatedCount := 0, 0
	for _, d := range devices {
		locID, err := ensureLocation(d.Building, d.Room)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		status := "operational"
		if !d.Online {
			status = "down"
		}
		assetKind := d.AssetKind
		if assetKind == "" {
			assetKind = "it"
		}
		cf := map[string]any{
			"unifi_suite": d.Suite,
			"unifi_kind":  d.Kind,
			"unifi_model": d.Model,
		}
		if d.SnapshotURL != "" {
			cf["snapshot_url"] = d.SnapshotURL
		}

		// Idempotent upsert by (external_source="unifi", external_id) or MAC
		existing, err := s.Store.FindAssetByExternal("unifi", d.ExternalID)
		if err != nil && strings.TrimSpace(d.MAC) != "" {
			existing, err = s.Store.FindAssetByMAC(d.MAC)
		}
		if err == nil {
			existing.Name = d.Name
			existing.Kind = assetKind
			existing.LocationID = locID
			existing.Status = status
			existing.IP = d.IP
			existing.MAC = d.MAC
			existing.Serial = d.Serial
			existing.ExternalSource = "unifi"
			existing.ExternalID = d.ExternalID
			existing.Notes = d.Notes
			if existing.CustomFields == nil {
				existing.CustomFields = map[string]any{}
			}
			for k, v := range cf {
				existing.CustomFields[k] = v
			}
			if err := s.Store.UpdateAsset(existing); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			updatedCount++
		} else {
			_, err := s.Store.CreateAsset(models.Asset{
				Name:           d.Name,
				Kind:           assetKind,
				LocationID:     locID,
				Status:         status,
				IP:             d.IP,
				MAC:            d.MAC,
				Serial:         d.Serial,
				ExternalSource: "unifi",
				ExternalID:     d.ExternalID,
				CustomFields:   cf,
				Notes:          d.Notes,
			})
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			createdCount++
		}
	}

	s.audit(cu, "import", "unifi_assets", 0, fmt.Sprintf("created=%d updated=%d", createdCount, updatedCount))
	writeJSON(w, http.StatusOK, map[string]any{
		"created":           createdCount,
		"updated":           updatedCount,
		"total":             createdCount + updatedCount,
		"locations_created": locationsCreated,
	})
}

func (s *Server) healthCheckUniFi(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	var in struct {
		SimulateOfflineIDs   []string `json:"simulate_offline_ids"`
		SimulateOfflineFirst bool     `json:"simulate_offline_first"`
	}
	_ = readJSON(r, &in)

	cfg := s.loadUniFiConfig()
	assets, err := s.Store.ListAssets()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	unifiAssets := []models.Asset{}
	for _, a := range assets {
		if a.ExternalSource == "unifi" {
			unifiAssets = append(unifiAssets, a)
		}
	}
	if len(unifiAssets) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{
			"checked":           0,
			"offline":           0,
			"work_orders_opened": 0,
			"work_orders_deduped": 0,
			"message":           "No UniFi assets imported yet. Run Demo Campus Scan or scan your controller first.",
		})
		return
	}

	offlineSet := map[string]bool{}
	for _, id := range in.SimulateOfflineIDs {
		offlineSet[strings.TrimSpace(id)] = true
	}
	if in.SimulateOfflineFirst && len(unifiAssets) > 0 {
		offlineSet[unifiAssets[0].ExternalID] = true
	}

	// If no simulated offline IDs were passed and a real controller URL is configured, poll it.
	warnings := []string{}
	if len(offlineSet) == 0 && strings.TrimSpace(cfg.URL) != "" {
		ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
		defer cancel()
		scan := unifi.Discover(ctx, cfg)
		warnings = scan.Warnings
		if len(scan.Devices) > 0 {
			liveOnline := map[string]bool{}
			for _, d := range scan.Devices {
				liveOnline[d.ExternalID] = d.Online
			}
			for _, a := range unifiAssets {
				if online, found := liveOnline[a.ExternalID]; found && !online {
					offlineSet[a.ExternalID] = true
				}
			}
		}
	}

	offlineCount := 0
	openedWOs := 0
	dedupedWOs := 0
	createdIDs := []int64{}

	for _, a := range unifiAssets {
		isOffline := offlineSet[a.ExternalID]
		if isOffline {
			offlineCount++
			_ = s.Store.SetAssetStatus(a.ID, "down")
			if cfg.AutoWOOffline {
				dedupeTag := fmt.Sprintf("[unifi-offline:%s]", a.ExternalID)
				existing, _ := s.Store.FindOpenWorkOrderForAssetTag(a.ID, dedupeTag)
				if existing != nil {
					dedupedWOs++
				} else {
					assetID := a.ID
					wo, err := s.Store.CreateWorkOrder(models.WorkOrder{
						Title:       fmt.Sprintf("UniFi Offline: %s", a.Name),
						Description: fmt.Sprintf("Automated UniFi health check detected %s (%s) dropped offline. %s", a.Name, a.IP, dedupeTag),
						AssetID:     &assetID,
						LocationID:  a.LocationID,
						Priority:    "high",
						Status:      "open",
					})
					if err == nil {
						openedWOs++
						createdIDs = append(createdIDs, wo.ID)
						s.audit(cu, "create", "work_order", wo.ID, wo.Number+" (unifi auto-wo)")
						s.maybePushWorkOrderAsync(r, wo, true, nil)
					}
				}
			}
		} else if a.Status == "down" {
			_ = s.Store.SetAssetStatus(a.ID, "operational")
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"checked":             len(unifiAssets),
		"offline":             offlineCount,
		"auto_wo_enabled":     cfg.AutoWOOffline,
		"work_orders_opened":  openedWOs,
		"work_orders_deduped": dedupedWOs,
		"created_wo_ids":      createdIDs,
		"warnings":            warnings,
	})
}

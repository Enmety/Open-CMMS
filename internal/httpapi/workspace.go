package httpapi

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"open-cmms/internal/backup"
	"open-cmms/internal/models"
	"open-cmms/internal/store"
	"open-cmms/internal/tmpl"
)

func (s *Server) putWorkspace(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireAdmin(w, cu) {
		return
	}
	var in struct {
		FacilityName string `json:"facility_name"`
	}
	if err := readJSON(r, &in); err != nil || strings.TrimSpace(in.FacilityName) == "" {
		writeJSON(w, 400, map[string]string{"error": "facility_name required"})
		return
	}
	name := strings.TrimSpace(in.FacilityName)
	_ = s.Store.SetSetting("org_name", name)
	s.audit(cu, "update", "workspace", 0, name)
	writeJSON(w, 200, map[string]string{"org_name": name})
}

func (s *Server) resetWorkspace(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireAdmin(w, cu) {
		return
	}
	var in struct {
		Confirm      string `json:"confirm"`
		FacilityName string `json:"facility_name"`
	}
	if err := readJSON(r, &in); err != nil || strings.TrimSpace(in.Confirm) != "START BLANK" {
		writeJSON(w, 400, map[string]string{"error": "type START BLANK to confirm"})
		return
	}
	if err := s.Store.WipeWorkspace(strings.TrimSpace(in.FacilityName)); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	_ = os.RemoveAll(filepath.Join(s.DataDir, "photos"))
	_ = os.MkdirAll(filepath.Join(s.DataDir, "photos"), 0o755)
	s.audit(cu, "reset", "workspace", 0, s.Store.Setting("org_name", "My Facility"))
	writeJSON(w, 200, map[string]any{
		"ok": true, "org_name": s.Store.Setting("org_name", "My Facility"),
		"locations": 0, "assets": 0, "work_orders": 0,
	})
}

func (s *Server) deleteLocation(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireAdmin(w, cu) {
		return
	}
	id := pathID(r)
	if err := s.Store.DeleteLocationCascade(id); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "delete", "location", id, "")
	writeJSON(w, 200, map[string]string{"ok": "true"})
}

func (s *Server) deleteAsset(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireModulePerm(w, cu, "assets_floorplan", "delete") {
		return
	}
	id := pathID(r)
	if err := s.Store.DeleteAssetCascade(id); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "delete", "asset", id, "")
	writeJSON(w, 200, map[string]string{"ok": "true"})
}

func (s *Server) deletePM(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireModulePerm(w, cu, "pm_schedules", "delete") {
		return
	}
	id := pathID(r)
	if err := s.Store.DeletePM(id); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "delete", "pm_schedule", id, "")
	writeJSON(w, 200, map[string]string{"ok": "true"})
}

type backupPhoto struct {
	models.SitePhoto
	Data string `json:"data"`
}

type backupPack struct {
	Version         string                  `json:"version"`
	OrgName         string                  `json:"org_name"`
	Locations       []models.Location       `json:"locations"`
	Vendors         []models.Vendor         `json:"vendors"`
	Assets          []models.Asset          `json:"assets"`
	Parts           []models.Part           `json:"parts"`
	PMSchedules     []models.PMSchedule     `json:"pm_schedules"`
	WorkOrders      []models.WorkOrder      `json:"work_orders"`
	PartUsages      []models.PartUsage      `json:"part_usages"`
	CustomFieldDefs []models.CustomFieldDef `json:"custom_field_defs"`
	Photos          []backupPhoto           `json:"photos"`
	Users           []store.BackupUser      `json:"users"`
	PrintTemplate   json.RawMessage         `json:"print_template,omitempty"`
}

func (s *Server) exportBackup(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireAdmin(w, cu) {
		return
	}
	var in struct {
		Passphrase string `json:"passphrase"`
	}
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "passphrase required"})
		return
	}
	pack, err := s.snapshot()
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	raw, err := json.Marshal(pack)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "encode"})
		return
	}
	sealed, err := backup.Seal(in.Passphrase, raw)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "export", "backup", 0, "encrypted backup")
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="workspace.cmms.enc"`)
	_, _ = w.Write(sealed)
}

func (s *Server) restoreBackup(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireAdmin(w, cu) {
		return
	}
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid upload"})
		return
	}
	pass := r.FormValue("passphrase")
	file, _, err := r.FormFile("backup")
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "backup file required"})
		return
	}
	defer file.Close()
	blob, err := io.ReadAll(io.LimitReader(file, 32<<20))
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "read backup"})
		return
	}
	plain, err := backup.Open(pass, blob)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	var pack backupPack
	if err := json.Unmarshal(plain, &pack); err != nil {
		writeJSON(w, 400, map[string]string{"error": "backup payload"})
		return
	}
	pack.Locations = tmpl.SortLocations(pack.Locations)
	err = s.Store.WithTx(func(tx *store.Store) error {
		if err := tx.WipeWorkspace(pack.OrgName); err != nil {
			return err
		}
		if err := tmpl.Import(tx, tmpl.Pack{
			Name: pack.OrgName, Locations: pack.Locations, Vendors: pack.Vendors, Assets: pack.Assets,
			Parts: pack.Parts, PMSchedules: pack.PMSchedules, CustomFieldDefs: pack.CustomFieldDefs, WorkOrders: pack.WorkOrders,
			PreserveNumbers: true,
		}); err != nil {
			return err
		}
		for _, user := range pack.Users {
			if err := tx.UpsertBackupUser(user); err != nil {
				return err
			}
		}
		for _, photo := range pack.Photos {
			if _, err := tx.CreatePhoto(photo.SitePhoto); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if len(pack.PrintTemplate) > 0 && json.Valid(pack.PrintTemplate) {
		_ = s.Store.SetSetting("print_template", string(pack.PrintTemplate))
	}
	photoDir := filepath.Join(s.DataDir, "photos")
	_ = os.RemoveAll(photoDir)
	_ = os.MkdirAll(photoDir, 0o755)
	for _, photo := range pack.Photos {
		raw, decErr := base64.StdEncoding.DecodeString(photo.Data)
		if decErr != nil || photo.Filename == "" {
			continue
		}
		_ = os.WriteFile(filepath.Join(photoDir, filepath.Base(photo.Filename)), raw, 0o644)
	}
	s.audit(cu, "restore", "backup", 0, pack.OrgName)
	writeJSON(w, 200, map[string]any{"ok": true, "org_name": pack.OrgName})
}

func (s *Server) snapshot() (backupPack, error) {
	pack := backupPack{Version: "1.2.2", OrgName: s.Store.Setting("org_name", "Facility")}
	var err error
	if pack.Locations, err = s.Store.ListLocations(); err != nil {
		return pack, err
	}
	pack.Locations = tmpl.SortLocations(pack.Locations)
	if pack.Vendors, err = s.Store.ListVendors(); err != nil {
		return pack, err
	}
	if pack.Assets, err = s.Store.ListAssets(); err != nil {
		return pack, err
	}
	if pack.Parts, err = s.Store.ListParts(); err != nil {
		return pack, err
	}
	if pack.PMSchedules, err = s.Store.ListPMSchedules(); err != nil {
		return pack, err
	}
	if pack.WorkOrders, err = s.Store.ListWorkOrders(); err != nil {
		return pack, err
	}
	if pack.PartUsages, err = s.Store.ListPartUsages(); err != nil {
		return pack, err
	}
	if pack.CustomFieldDefs, err = s.Store.ListCustomFieldDefs(""); err != nil {
		return pack, err
	}
	if raw := s.Store.Setting("print_template", ""); raw != "" && json.Valid([]byte(raw)) {
		pack.PrintTemplate = json.RawMessage(raw)
	}
	photos, err := s.Store.ListPhotos()
	if err != nil {
		return pack, err
	}
	for _, p := range photos {
		raw, _ := os.ReadFile(filepath.Join(s.DataDir, "photos", filepath.Base(p.Filename)))
		pack.Photos = append(pack.Photos, backupPhoto{SitePhoto: p, Data: base64.StdEncoding.EncodeToString(raw)})
	}
	users, err := s.Store.ListUsers()
	if err != nil {
		return pack, err
	}
	for _, u := range users {
		pack.Users = append(pack.Users, store.BackupUser{
			Username: u.Username, PasswordHash: u.PasswordHash, Role: u.Role, Permissions: u.Permissions,
			TOTPSecret: u.TOTPSecret, TOTPEnabled: u.TOTPEnabled,
		})
	}
	return pack, nil
}

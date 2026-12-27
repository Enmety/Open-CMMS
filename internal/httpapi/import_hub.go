package httpapi

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"open-cmms/internal/importhub"
	"open-cmms/internal/models"
)

func (s *Server) requireImportPerm(w http.ResponseWriter, cu ctxUser) bool {
	if authIsAdmin(cu) || s.hasFeaturePerm(cu.User, "manage_integrations") || s.hasFeaturePerm(cu.User, "manage_settings_backups") || s.hasModulePerm(cu.User, "users_permissions", "add") {
		return true
	}
	writeJSON(w, http.StatusForbidden, map[string]string{"error": "import requires Admin, manage_integrations, or users_permissions.add"})
	return false
}

func authIsAdmin(cu ctxUser) bool {
	return strings.EqualFold(cu.User.Role, "Admin") || strings.EqualFold(cu.User.Role, "Administrator")
}

func (s *Server) getVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"version": AppVersion,
		"name":    "Open-CMMS",
	})
}

func (s *Server) importPreview(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireImportPerm(w, cu) {
		return
	}
	filename, raw, entityOverride, err := s.readImportUpload(r)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	table, err := importhub.ParseAuto(filename, raw)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	entity := entityOverride
	if entity == "" {
		entity = table.EntityHint
	}
	if entity == "" {
		entity = importhub.DetectEntity(table.Headers, "")
	}
	sortRes, _ := importhub.SortAndStore(s.ImportsDir, filename, raw, entity)
	if importhub.IsBinaryAttachment(sortRes.Category) {
		fileID := s.registerImportFile(cu, sortRes, raw, filename)
		sortRes.Registered = fileID > 0
		sortRes.FileID = fileID
		writeJSON(w, http.StatusOK, map[string]any{
			"mode":     "attachment",
			"sorted":   sortRes,
			"entity":   sortRes.Category,
			"message":  "File sorted into Imports/" + importhub.CategoryFolder(sortRes.Category),
			"preview":  nil,
		})
		return
	}
	preview, err := importhub.BuildPreview(s.Store, table, entity)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"mode":     "structured",
		"sorted":   sortRes,
		"format":   table.Format,
		"encoding": table.Encoding,
		"delimiter": table.Delimiter,
		"headers":  table.Headers,
		"preview":  preview,
	})
}

func (s *Server) importCommit(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireImportPerm(w, cu) {
		return
	}
	filename, raw, entityOverride, err := s.readImportUpload(r)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	defaultRole := r.FormValue("default_role")
	if defaultRole == "" {
		defaultRole = "Technician"
	}
	loginEnabled := r.FormValue("login_enabled") != "false"
	table, err := importhub.ParseAuto(filename, raw)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	entity := entityOverride
	if entity == "" {
		entity = table.EntityHint
	}
	sortRes, _ := importhub.SortAndStore(s.ImportsDir, filename, raw, entity)
	if importhub.IsBinaryAttachment(sortRes.Category) {
		fileID := s.registerImportFile(cu, sortRes, raw, filename)
		sortRes.Registered = fileID > 0
		sortRes.FileID = fileID
		writeJSON(w, http.StatusOK, map[string]any{"mode": "attachment", "sorted": sortRes, "created": 0, "updated": 0})
		return
	}
	result, err := importhub.Commit(s.Store, table, entity, defaultRole, loginEnabled)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "import", string(result.Entity), 0, filename)
	writeJSON(w, http.StatusOK, map[string]any{"mode": "structured", "sorted": sortRes, "result": result})
}

func (s *Server) importBulk(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireImportPerm(w, cu) {
		return
	}
	if err := r.ParseMultipartForm(64 << 20); err != nil {
		writeJSON(w, 400, map[string]string{"error": "multipart required"})
		return
	}
	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		files = r.MultipartForm.File["file"]
	}
	if len(files) == 0 {
		writeJSON(w, 400, map[string]string{"error": "no files uploaded"})
		return
	}
	commit := r.FormValue("commit") == "1" || r.FormValue("commit") == "true"
	defaultRole := r.FormValue("default_role")
	if defaultRole == "" {
		defaultRole = "Technician"
	}
	results := make([]map[string]any, 0, len(files))
	for _, fh := range files {
		f, err := fh.Open()
		if err != nil {
			results = append(results, map[string]any{"name": fh.Filename, "error": err.Error()})
			continue
		}
		raw, err := io.ReadAll(io.LimitReader(f, 32<<20))
		f.Close()
		if err != nil {
			results = append(results, map[string]any{"name": fh.Filename, "error": err.Error()})
			continue
		}
		table, parseErr := importhub.ParseAuto(fh.Filename, raw)
		entity := importhub.DetectEntity(table.Headers, table.EntityHint)
		sortRes, _ := importhub.SortAndStore(s.ImportsDir, fh.Filename, raw, entity)
		entry := map[string]any{"name": fh.Filename, "sorted": sortRes, "format": table.Format, "encoding": table.Encoding}
		if parseErr != nil && !importhub.IsBinaryAttachment(sortRes.Category) {
			entry["error"] = parseErr.Error()
			results = append(results, entry)
			continue
		}
		if importhub.IsBinaryAttachment(sortRes.Category) {
			fileID := s.registerImportFile(cu, sortRes, raw, fh.Filename)
			sortRes.Registered = fileID > 0
			sortRes.FileID = fileID
			entry["sorted"] = sortRes
			entry["mode"] = "attachment"
			results = append(results, entry)
			continue
		}
		if commit {
			res, err := importhub.Commit(s.Store, table, entity, defaultRole, true)
			if err != nil {
				entry["error"] = err.Error()
			} else {
				entry["result"] = res
			}
		} else {
			preview, err := importhub.BuildPreview(s.Store, table, entity)
			if err != nil {
				entry["error"] = err.Error()
			} else {
				entry["preview"] = preview
			}
		}
		results = append(results, entry)
	}
	writeJSON(w, http.StatusOK, map[string]any{"files": results, "count": len(results), "commit": commit})
}

func (s *Server) importStarterTemplate(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	entity := importhub.EntityType(strings.ToLower(r.URL.Query().Get("entity")))
	format := strings.ToLower(r.URL.Query().Get("format"))
	if format == "json" {
		name, body := importhub.StarterJSON(entity)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename=\""+name+"\"")
		_, _ = w.Write([]byte(body))
		return
	}
	name, body := importhub.StarterCSV(entity)
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+name+"\"")
	_, _ = w.Write([]byte(body))
}

func (s *Server) readImportUpload(r *http.Request) (filename string, raw []byte, entity importhub.EntityType, err error) {
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/") {
		if err = r.ParseMultipartForm(32 << 20); err != nil {
			return
		}
		entity = importhub.EntityType(strings.ToLower(r.FormValue("entity")))
		file, hdr, e := r.FormFile("file")
		if e != nil {
			err = e
			return
		}
		defer file.Close()
		filename = hdr.Filename
		raw, err = io.ReadAll(io.LimitReader(file, 32<<20))
		return
	}
	entity = importhub.EntityType(strings.ToLower(r.URL.Query().Get("entity")))
	filename = r.URL.Query().Get("filename")
	if filename == "" {
		filename = "upload.csv"
	}
	raw, err = io.ReadAll(io.LimitReader(r.Body, 32<<20))
	return
}

func (s *Server) registerImportFile(cu ctxUser, sort importhub.SortResult, raw []byte, original string) int64 {
	kind := "document"
	switch sort.Category {
	case importhub.EntityManual:
		kind = "manual"
	case importhub.EntitySOP:
		kind = "document"
	case importhub.EntityPicture:
		kind = "photo"
	case importhub.EntityFloorplan:
		kind = "document"
	case importhub.EntityPLC:
		kind = "other"
	}
	ext := filepath.Ext(original)
	name := randomFileName() + ext
	dest := filepath.Join(s.DataDir, "files", name)
	_ = os.MkdirAll(filepath.Dir(dest), 0o755)
	if err := os.WriteFile(dest, raw, 0o644); err != nil {
		return 0
	}
	rec, err := s.Store.CreateFile(models.FileRecord{
		Title: strings.TrimSuffix(filepath.Base(original), ext), Filename: name, OriginalName: original,
		ContentType: guessImportContentType(original), Kind: kind, SizeBytes: int64(len(raw)),
		Notes: "Auto-imported via Import Center → " + string(sort.Category), UploadedBy: cu.User.Username,
	})
	if err != nil {
		return 0
	}
	return rec.ID
}

func guessImportContentType(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".pdf":
		return "application/pdf"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".svg":
		return "image/svg+xml"
	case ".md", ".txt":
		return "text/plain"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	default:
		return "application/octet-stream"
	}
}

package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"open-cmms/internal/auth"
	"open-cmms/internal/models"
	"open-cmms/internal/store"
)

// pidWriteStatus maps a duplicate tag to HTTP 409 and other validation errors to 400.
func pidWriteStatus(err error) int {
	if errors.Is(err, store.ErrDuplicatePIDTag) {
		return http.StatusConflict
	}
	return http.StatusBadRequest
}

func canManagePID(cu ctxUser) bool {
	return cu.User.Permissions.ManageWorkOrders || cu.User.Role == string(auth.RoleAdmin)
}

func (s *Server) listPIDDiagrams(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	v, err := s.Store.ListPIDDiagrams()
	writeList(w, v, err)
}

func (s *Server) createPIDDiagram(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	var in models.PIDDiagram
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid json"})
		return
	}
	if strings.TrimSpace(in.CreatedBy) == "" {
		in.CreatedBy = cu.User.Username
	}
	d, err := s.Store.CreatePIDDiagram(in)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "create", "pid_diagram", d.ID, d.Name)
	writeJSON(w, 201, d)
}

func (s *Server) getPIDDiagram(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	d, err := s.Store.PIDDiagramByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	comps, err := s.Store.ListPIDComponents(d.ID)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, models.PIDDiagramDetail{
		Diagram:    d,
		Components: comps,
	})
}

func (s *Server) updatePIDDiagram(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	existing, err := s.Store.PIDDiagramByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	// Partial update: only fields present in the JSON body change.
	var raw map[string]json.RawMessage
	if err := readJSON(r, &raw); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid json"})
		return
	}
	var in models.PIDDiagram
	buf, _ := json.Marshal(raw)
	if err := json.Unmarshal(buf, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid json"})
		return
	}
	has := func(k string) bool { _, ok := raw[k]; return ok }
	if has("name") && strings.TrimSpace(in.Name) != "" {
		existing.Name = in.Name
	}
	if has("system_area") {
		existing.SystemArea = in.SystemArea
	}
	if has("location_id") {
		if in.LocationID != nil && *in.LocationID > 0 {
			var n int
			if err := s.Store.DB.QueryRow(`SELECT COUNT(*) FROM locations WHERE id=?`, *in.LocationID).Scan(&n); err != nil || n == 0 {
				writeJSON(w, 400, map[string]string{"error": fmt.Sprintf("location %d not found", *in.LocationID)})
				return
			}
		}
		existing.LocationID = in.LocationID
	}
	if has("description") {
		existing.Description = in.Description
	}
	if has("source_kind") && strings.TrimSpace(in.SourceKind) != "" {
		existing.SourceKind = in.SourceKind
	}
	if has("svg_markup") {
		existing.SVGMarkup = in.SVGMarkup
	}
	if has("canvas_json") {
		existing.CanvasJSON = in.CanvasJSON
	}
	if has("width") && in.Width > 0 {
		existing.Width = in.Width
	}
	if has("height") && in.Height > 0 {
		existing.Height = in.Height
	}
	if err := s.Store.UpdatePIDDiagram(existing); err != nil {
		writeJSON(w, 400, map[string]string{"error": friendlyDBError(err)})
		return
	}
	s.audit(cu, "update", "pid_diagram", existing.ID, existing.Name)
	updated, _ := s.Store.PIDDiagramByID(existing.ID)
	writeJSON(w, 200, updated)
}

func (s *Server) deletePIDDiagram(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	existing, err := s.Store.PIDDiagramByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	if err := s.Store.DeletePIDDiagram(existing.ID); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if existing.ImageFilename != "" {
		_ = os.Remove(filepath.Join(s.DataDir, "pid", filepath.Base(existing.ImageFilename)))
	}
	s.audit(cu, "delete", "pid_diagram", existing.ID, existing.Name)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func detectDiagramImageType(head []byte, origName string) (ctype string, ext string, sourceKind string, ok bool) {
	detected := http.DetectContentType(head)
	lowerExt := strings.ToLower(filepath.Ext(origName))
	trimmed := bytes.TrimSpace(head)
	if lowerExt == ".svg" || detected == "image/svg+xml" ||
		bytes.Contains(bytes.ToLower(trimmed), []byte("<svg")) {
		return "image/svg+xml", ".svg", "svg", true
	}
	switch detected {
	case "image/jpeg":
		return detected, ".jpg", "image", true
	case "image/png":
		return detected, ".png", "image", true
	case "image/gif":
		return detected, ".gif", "image", true
	case "image/webp":
		return detected, ".webp", "image", true
	}
	return "", "", "", false
}

func (s *Server) uploadPIDDiagramImage(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	d, err := s.Store.PIDDiagramByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid upload"})
		return
	}
	file, hdr, err := r.FormFile("image")
	if err != nil {
		file, hdr, err = r.FormFile("file")
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": "image file required"})
			return
		}
	}
	defer file.Close()

	head := make([]byte, 1024)
	n, _ := file.Read(head)
	ctype, ext, sourceKind, ok := detectDiagramImageType(head[:n], hdr.Filename)
	if !ok {
		writeJSON(w, 400, map[string]string{"error": "only PNG, JPG, GIF, WEBP, or SVG diagrams are allowed"})
		return
	}
	token, err := auth.RandomToken(12)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "filename"})
		return
	}
	filename := token + ext
	pidDir := filepath.Join(s.DataDir, "pid")
	_ = os.MkdirAll(pidDir, 0o755)
	dstPath := filepath.Join(pidDir, filename)
	dst, err := os.Create(dstPath)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "store diagram image"})
		return
	}
	if _, err := dst.Write(head[:n]); err != nil {
		_ = dst.Close()
		writeJSON(w, 500, map[string]string{"error": "write diagram image"})
		return
	}
	if _, err := io.Copy(dst, file); err != nil {
		_ = dst.Close()
		writeJSON(w, 500, map[string]string{"error": "write diagram image"})
		return
	}
	_ = dst.Close()

	if err := s.Store.UpdatePIDDiagramImage(d.ID, filename, hdr.Filename, ctype, sourceKind); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if d.ImageFilename != "" && d.ImageFilename != filename {
		_ = os.Remove(filepath.Join(pidDir, filepath.Base(d.ImageFilename)))
	}
	s.audit(cu, "upload_image", "pid_diagram", d.ID, hdr.Filename)
	updated, _ := s.Store.PIDDiagramByID(d.ID)
	writeJSON(w, 200, updated)
}

func (s *Server) servePIDDiagramImage(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	d, err := s.Store.PIDDiagramByID(pathID(r))
	if err != nil || d.ImageFilename == "" {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	if d.ImageContentType == "image/svg+xml" {
		w.Header().Set("Content-Security-Policy", "sandbox")
		w.Header().Set("Content-Type", "image/svg+xml")
	}
	path := filepath.Join(s.DataDir, "pid", filepath.Base(d.ImageFilename))
	http.ServeFile(w, r, path)
}

func (s *Server) createPIDComponent(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	diagramID := pathID(r)
	if _, err := s.Store.PIDDiagramByID(diagramID); err != nil {
		writeJSON(w, 404, map[string]string{"error": "diagram not found"})
		return
	}
	var in struct {
		models.PIDComponent
		X *float64 `json:"x"`
		Y *float64 `json:"y"`
	}
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid json"})
		return
	}
	comp := in.PIDComponent
	// A missing position defaults to the center, matching the schema default of 50.
	comp.X, comp.Y = 50, 50
	if in.X != nil {
		comp.X = *in.X
	}
	if in.Y != nil {
		comp.Y = *in.Y
	}
	if comp.AssetID != nil && *comp.AssetID > 0 {
		if _, err := s.Store.AssetByID(*comp.AssetID); err != nil {
			writeJSON(w, 400, map[string]string{"error": fmt.Sprintf("asset %d not found", *comp.AssetID)})
			return
		}
	}
	comp.DiagramID = diagramID
	created, err := s.Store.CreatePIDComponent(comp)
	if err != nil {
		writeJSON(w, pidWriteStatus(err), map[string]string{"error": friendlyDBError(err)})
		return
	}
	comp = created
	s.audit(cu, "create", "pid_component", comp.ID, comp.Tag)
	writeJSON(w, 201, comp)
}

func (s *Server) getPIDComponent(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	comp, err := s.Store.PIDComponentByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	var assetPtr *models.Asset
	if comp.AssetID != nil {
		if a, err := s.Store.AssetByID(*comp.AssetID); err == nil {
			assetPtr = &a
		}
	}
	logs, err := s.Store.ListPIDStateLogs(comp.ID)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	wos, err := s.Store.ListWorkOrdersForPIDComponent(comp.ID)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, models.PIDComponentDetail{
		Component:  comp,
		Asset:      assetPtr,
		StateLogs:  logs,
		WorkOrders: wos,
	})
}

func (s *Server) updatePIDComponent(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	existing, err := s.Store.PIDComponentByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	var in models.PIDComponent
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid json"})
		return
	}
	if strings.TrimSpace(in.Tag) != "" {
		existing.Tag = in.Tag
	}
	if strings.TrimSpace(in.Name) != "" {
		existing.Name = in.Name
	}
	if strings.TrimSpace(in.Kind) != "" {
		existing.Kind = in.Kind
	}
	if in.AssetID != nil && *in.AssetID > 0 {
		if _, err := s.Store.AssetByID(*in.AssetID); err != nil {
			writeJSON(w, 400, map[string]string{"error": fmt.Sprintf("asset %d not found", *in.AssetID)})
			return
		}
	}
	existing.AssetID = in.AssetID
	existing.X = in.X
	existing.Y = in.Y
	existing.Notes = in.Notes
	if err := s.Store.UpdatePIDComponent(existing); err != nil {
		writeJSON(w, pidWriteStatus(err), map[string]string{"error": friendlyDBError(err)})
		return
	}
	s.audit(cu, "update", "pid_component", existing.ID, existing.Tag)
	updated, _ := s.Store.PIDComponentByID(existing.ID)
	writeJSON(w, 200, updated)
}

func (s *Server) deletePIDComponent(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	existing, err := s.Store.PIDComponentByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	if err := s.Store.DeletePIDComponent(existing.ID); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "delete", "pid_component", existing.ID, existing.Tag)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) saveUploadedPhotoPart(fh *multipart.FileHeader, comp models.PIDComponent, note string) (models.SitePhoto, error) {
	file, err := fh.Open()
	if err != nil {
		return models.SitePhoto{}, err
	}
	defer file.Close()
	head := make([]byte, 512)
	n, _ := file.Read(head)
	ctype := http.DetectContentType(head[:n])
	if !strings.HasPrefix(ctype, "image/") {
		return models.SitePhoto{}, fmt.Errorf("only image uploads are allowed")
	}
	token, err := auth.RandomToken(12)
	if err != nil {
		return models.SitePhoto{}, err
	}
	ext := ".img"
	switch ctype {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	case "image/gif":
		ext = ".gif"
	case "image/webp":
		ext = ".webp"
	}
	filename := token + ext
	photosDir := filepath.Join(s.DataDir, "photos")
	_ = os.MkdirAll(photosDir, 0o755)
	dstPath := filepath.Join(photosDir, filename)
	dst, err := os.Create(dstPath)
	if err != nil {
		return models.SitePhoto{}, err
	}
	if _, err := dst.Write(head[:n]); err != nil {
		_ = dst.Close()
		return models.SitePhoto{}, err
	}
	if _, err := io.Copy(dst, file); err != nil {
		_ = dst.Close()
		return models.SitePhoto{}, err
	}
	_ = dst.Close()

	return s.Store.CreatePhoto(models.SitePhoto{
		Filename:     filename,
		OriginalName: fh.Filename,
		ContentType:  ctype,
		AssetID:      comp.AssetID,
		AssetName:    comp.Tag + " " + comp.Name,
		PinID:        fmt.Sprintf("pid:%d", comp.ID),
		Notes:        note,
	})
}

func (s *Server) createPIDStateLog(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	comp, err := s.Store.PIDComponentByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "component not found"})
		return
	}

	var recordedState, changedBy, changedAt, note string
	var photoIDs []int64

	ct := strings.ToLower(r.Header.Get("Content-Type"))
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(24 << 20); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid multipart form"})
			return
		}
		recordedState = r.FormValue("recorded_state")
		changedBy = r.FormValue("changed_by")
		changedAt = r.FormValue("changed_at")
		note = r.FormValue("note")

		var parts []*multipart.FileHeader
		if r.MultipartForm != nil {
			parts = append(parts, r.MultipartForm.File["photos"]...)
			parts = append(parts, r.MultipartForm.File["photo"]...)
		}
		for _, fh := range parts {
			photo, err := s.saveUploadedPhotoPart(fh, comp, note)
			if err != nil {
				writeJSON(w, 400, map[string]string{"error": err.Error()})
				return
			}
			photoIDs = append(photoIDs, photo.ID)
		}
	} else {
		var in struct {
			RecordedState string  `json:"recorded_state"`
			ChangedBy     string  `json:"changed_by"`
			ChangedAt     string  `json:"changed_at"`
			Note          string  `json:"note"`
			PhotoIDs      []int64 `json:"photo_ids"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&in); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid json"})
			return
		}
		recordedState = in.RecordedState
		changedBy = in.ChangedBy
		changedAt = in.ChangedAt
		note = in.Note
		photoIDs = in.PhotoIDs
		if missing := s.missingPhotoID(photoIDs); missing != 0 {
			writeJSON(w, 400, map[string]string{"error": fmt.Sprintf("photo %d not found", missing)})
			return
		}
	}

	if strings.TrimSpace(changedBy) == "" {
		if cu.User.DisplayName != "" {
			changedBy = cu.User.DisplayName
		} else {
			changedBy = cu.User.Username
		}
	}
	entry, err := s.Store.CreatePIDStateLog(comp.ID, recordedState, changedBy, changedAt, note, photoIDs)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": friendlyDBError(err)})
		return
	}
	s.audit(cu, "state_log", "pid_component", comp.ID, fmt.Sprintf("%s -> %s", entry.PreviousState, entry.RecordedState))
	writeJSON(w, 201, entry)
}

func (s *Server) linkOrCreatePIDWorkOrder(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	comp, err := s.Store.PIDComponentByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "component not found"})
		return
	}
	var in struct {
		WorkOrderID int64  `json:"work_order_id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Priority    string `json:"priority"`
	}
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid json"})
		return
	}
	var wo models.WorkOrder
	if in.WorkOrderID > 0 {
		wo, err = s.Store.WorkOrderByID(in.WorkOrderID)
		if err != nil {
			writeJSON(w, 404, map[string]string{"error": "work order not found"})
			return
		}
	} else {
		title := strings.TrimSpace(in.Title)
		if title == "" {
			title = fmt.Sprintf("Valve %s (%s) maintenance", comp.Tag, comp.Name)
		}
		prio := strings.TrimSpace(in.Priority)
		if prio == "" {
			prio = "normal"
		}
		var locID *int64
		if d, err := s.Store.PIDDiagramByID(comp.DiagramID); err == nil {
			locID = d.LocationID
		}
		wo, err = s.Store.CreateWorkOrder(models.WorkOrder{
			Title:       title,
			Description: in.Description,
			AssetID:     comp.AssetID,
			LocationID:  locID,
			Priority:    prio,
			Status:      "open",
		})
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
	}
	if err := s.Store.LinkPIDWorkOrder(comp.ID, wo.ID); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "link_wo", "pid_component", comp.ID, wo.Number)
	writeJSON(w, 201, wo)
}

func (s *Server) unlinkPIDWorkOrder(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	compID := pathID(r)
	woID, _ := strconv.ParseInt(r.PathValue("woId"), 10, 64)
	if woID <= 0 {
		writeJSON(w, 400, map[string]string{"error": "invalid work order id"})
		return
	}
	if err := s.Store.UnlinkPIDWorkOrder(compID, woID); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "unlink_wo", "pid_component", compID, strconv.FormatInt(woID, 10))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) listWorkOrderPIDComponents(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	v, err := s.Store.ListPIDComponentsForWorkOrder(pathID(r))
	writeList(w, v, err)
}

func (s *Server) listAllPIDWorkOrderLinks(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	m, err := s.Store.ListAllPIDWorkOrderLinks()
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, m)
}

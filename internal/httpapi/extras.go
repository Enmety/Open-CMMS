package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"open-cmms/internal/auth"
	"open-cmms/internal/models"
)

func (s *Server) canManageOps(cu ctxUser) bool {
	return cu.User.Role == string(auth.RoleAdmin) || cu.User.Permissions.ManageWorkOrders || s.hasModulePerm(cu.User, "work_orders", "edit")
}

func (s *Server) canSubmitRequest(cu ctxUser) bool {
	return s.canManageOps(cu) || s.hasFeaturePerm(cu.User, "submit_wo_requests") || s.hasModulePerm(cu.User, "work_orders", "add")
}

func (s *Server) listRequests(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	list, err := s.Store.ListWorkRequests()
	pending, _ := s.Store.CountPendingWorkRequests()
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"requests": list, "pending_count": pending})
}

func (s *Server) createRequest(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.canSubmitRequest(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	var in models.WorkRequest
	if err := readJSON(r, &in); err != nil || strings.TrimSpace(in.Title) == "" {
		writeJSON(w, 400, map[string]string{"error": "title required"})
		return
	}
	priority, err := sanitizeWorkOrderPriority(in.Priority)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	in.Priority = priority
	in.Status = "pending"
	id := cu.User.ID
	in.RequesterID = &id
	in.RequesterName = cu.User.Username
	out, err := s.Store.CreateWorkRequest(in)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "create", "work_request", out.ID, out.Title)
	writeJSON(w, 201, out)
}

func (s *Server) approveRequest(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.canManageOps(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	req, err := s.Store.WorkRequestByID(pathID(r))
	if err != nil || req.Status != "pending" {
		writeJSON(w, 404, map[string]string{"error": "pending request not found"})
		return
	}
	wo, err := s.Store.CreateWorkOrder(models.WorkOrder{
		Title:       req.Title,
		Description: req.Description,
		AssetID:     req.AssetID,
		LocationID:  req.LocationID,
		Priority:    req.Priority,
		Status:      "open",
	})
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	req.Status = "approved"
	req.WorkOrderID = &wo.ID
	req.DecidedAt = nowRFC3339()
	req.DecidedBy = cu.User.Username
	if err := s.Store.UpdateWorkRequest(req); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "approve", "work_request", req.ID, wo.Number)
	writeJSON(w, 200, map[string]any{"request": req, "work_order": wo})
}

func (s *Server) declineRequest(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.canManageOps(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	req, err := s.Store.WorkRequestByID(pathID(r))
	if err != nil || req.Status != "pending" {
		writeJSON(w, 404, map[string]string{"error": "pending request not found"})
		return
	}
	req.Status = "declined"
	req.DecidedAt = nowRFC3339()
	req.DecidedBy = cu.User.Username
	if err := s.Store.UpdateWorkRequest(req); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "decline", "work_request", req.ID, req.Title)
	writeJSON(w, 200, req)
}

func (s *Server) listMeters(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	list, err := s.Store.ListMeters()
	writeList(w, list, err)
}

func (s *Server) createMeter(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.canManageOps(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	var in models.Meter
	if err := readJSON(r, &in); err != nil || strings.TrimSpace(in.Name) == "" {
		writeJSON(w, 400, map[string]string{"error": "name required"})
		return
	}
	out, err := s.Store.CreateMeter(in)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "create", "meter", out.ID, out.Name)
	writeJSON(w, 201, out)
}

func (s *Server) updateMeter(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.canManageOps(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	var in models.Meter
	if err := readJSON(r, &in); err != nil || strings.TrimSpace(in.Name) == "" {
		writeJSON(w, 400, map[string]string{"error": "name required"})
		return
	}
	in.ID = pathID(r)
	if err := s.Store.UpdateMeter(in); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	out, _ := s.Store.MeterByID(in.ID)
	s.audit(cu, "update", "meter", in.ID, in.Name)
	writeJSON(w, 200, out)
}

func (s *Server) deleteMeter(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.canManageOps(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	id := pathID(r)
	if err := s.Store.DeleteMeter(id); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "delete", "meter", id, "")
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) listMeterReadings(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	list, err := s.Store.ListMeterReadings(pathID(r))
	writeList(w, list, err)
}

func (s *Server) createMeterReading(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.canManageOps(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	var in models.MeterReading
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid body"})
		return
	}
	in.MeterID = pathID(r)
	in.RecordedBy = cu.User.Username
	out, err := s.Store.CreateMeterReading(in)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	meter, _ := s.Store.MeterByID(in.MeterID)
	alert := meter.Threshold > 0 && out.Value >= meter.Threshold
	s.audit(cu, "create", "meter_reading", out.ID, meter.Name)
	writeJSON(w, 201, map[string]any{"reading": out, "meter": meter, "threshold_alert": alert})
}

func (s *Server) listCategories(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	list, err := s.Store.ListCategories()
	writeList(w, list, err)
}

func (s *Server) createCategory(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.canManageOps(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	var in models.Category
	if err := readJSON(r, &in); err != nil || strings.TrimSpace(in.Name) == "" {
		writeJSON(w, 400, map[string]string{"error": "name required"})
		return
	}
	out, err := s.Store.CreateCategory(in)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "create", "category", out.ID, out.Name)
	writeJSON(w, 201, out)
}

func (s *Server) updateCategory(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.canManageOps(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	var in models.Category
	if err := readJSON(r, &in); err != nil || strings.TrimSpace(in.Name) == "" {
		writeJSON(w, 400, map[string]string{"error": "name required"})
		return
	}
	in.ID = pathID(r)
	if err := s.Store.UpdateCategory(in); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	out, _ := s.Store.CategoryByID(in.ID)
	s.audit(cu, "update", "category", in.ID, in.Name)
	writeJSON(w, 200, out)
}

func (s *Server) deleteCategory(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.canManageOps(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	id := pathID(r)
	if err := s.Store.DeleteCategory(id); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "delete", "category", id, "")
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) listFiles(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	list, err := s.Store.ListFiles()
	writeList(w, list, err)
}

func (s *Server) uploadFile(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.canManageOps(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	dir := filepath.Join(s.DataDir, "files")
	_ = os.MkdirAll(dir, 0o755)
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid multipart form"})
		return
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "file required"})
		return
	}
	defer file.Close()
	buf := make([]byte, 512)
	n, _ := io.ReadFull(file, buf)
	ct := http.DetectContentType(buf[:n])
	ext := extFromContentType(ct, hdr.Filename)
	name := randomFileName() + ext
	path := filepath.Join(dir, name)
	out, err := os.Create(path)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer out.Close()
	written, err := out.Write(buf[:n])
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	rest, err := io.Copy(out, file)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	title := strings.TrimSpace(r.FormValue("title"))
	if title == "" {
		title = hdr.Filename
	}
	kind := strings.TrimSpace(r.FormValue("kind"))
	if kind == "" {
		kind = "document"
		if strings.HasPrefix(ct, "image/") {
			kind = "photo"
		}
	}
	rec, err := s.Store.CreateFile(models.FileRecord{
		Title:        title,
		Filename:     name,
		OriginalName: hdr.Filename,
		ContentType:  ct,
		Kind:         kind,
		SizeBytes:    int64(written) + rest,
		Notes:        r.FormValue("notes"),
		UploadedBy:   cu.User.Username,
	})
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "create", "file", rec.ID, rec.Title)
	writeJSON(w, 201, rec)
}

func (s *Server) fileContent(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	f, err := s.Store.FileByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	path := filepath.Join(s.DataDir, "files", filepath.Base(f.Filename))
	w.Header().Set("Content-Type", f.ContentType)
	http.ServeFile(w, r, path)
}

func (s *Server) deleteFile(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.canManageOps(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	f, err := s.Store.FileByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	_ = os.Remove(filepath.Join(s.DataDir, "files", filepath.Base(f.Filename)))
	if err := s.Store.DeleteFile(f.ID); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "delete", "file", f.ID, f.Title)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) updateVendor(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if cu.User.Role != string(auth.RoleAdmin) && !cu.User.Permissions.ManageWorkOrders {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	var in models.Vendor
	if err := readJSON(r, &in); err != nil || strings.TrimSpace(in.Name) == "" {
		writeJSON(w, 400, map[string]string{"error": "name required"})
		return
	}
	in.ID = pathID(r)
	if err := s.Store.UpdateVendor(in); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "update", "vendor", in.ID, in.Name)
	writeJSON(w, 200, in)
}

func (s *Server) deleteVendor(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if cu.User.Role != string(auth.RoleAdmin) && !cu.User.Permissions.ManageWorkOrders {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	id := pathID(r)
	if err := s.Store.DeleteVendor(id); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "delete", "vendor", id, "")
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) setUserAvatar(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	id := pathID(r)
	canEdit := cu.User.ID == id || cu.User.Role == string(auth.RoleAdmin) || s.hasModulePerm(cu.User, "users_permissions", "edit")
	if !canEdit {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "application/json") {
		var in struct {
			AvatarIcon string `json:"avatar_icon"`
			AvatarURL  string `json:"avatar_url"`
		}
		if err := readJSON(r, &in); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid body"})
			return
		}
		if err := s.Store.SetUserAvatar(id, in.AvatarURL, in.AvatarIcon); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		u, _ := s.Store.UserByID(id)
		writeJSON(w, 200, publicUser(u))
		return
	}
	dir := filepath.Join(s.DataDir, "avatars")
	_ = os.MkdirAll(dir, 0o755)
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid multipart form"})
		return
	}
	file, hdr, err := r.FormFile("avatar")
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "avatar required"})
		return
	}
	defer file.Close()
	buf := make([]byte, 512)
	n, _ := io.ReadFull(file, buf)
	detected := http.DetectContentType(buf[:n])
	if !strings.HasPrefix(detected, "image/") {
		writeJSON(w, 400, map[string]string{"error": "image required"})
		return
	}
	ext := extFromContentType(detected, hdr.Filename)
	name := "u" + strconv.FormatInt(id, 10) + "-" + randomFileName() + ext
	path := filepath.Join(dir, name)
	out, err := os.Create(path)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer out.Close()
	if _, err := out.Write(buf[:n]); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	if _, err := io.Copy(out, file); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	url := "/api/avatars/" + name
	icon := strings.TrimSpace(r.FormValue("avatar_icon"))
	if err := s.Store.SetUserAvatar(id, url, icon); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	u, _ := s.Store.UserByID(id)
	s.audit(cu, "update", "user_avatar", id, u.Username)
	writeJSON(w, 200, publicUser(u))
}

func (s *Server) serveAvatar(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	name := filepath.Base(r.PathValue("filename"))
	if name == "" || name == "." || name == ".." {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	path := filepath.Join(s.DataDir, "avatars", name)
	http.ServeFile(w, r, path)
}

func randomFileName() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func extFromContentType(ct, original string) string {
	switch {
	case strings.Contains(ct, "png"):
		return ".png"
	case strings.Contains(ct, "webp"):
		return ".webp"
	case strings.Contains(ct, "gif"):
		return ".gif"
	case strings.Contains(ct, "jpeg"), strings.Contains(ct, "jpg"):
		return ".jpg"
	default:
		ext := strings.ToLower(filepath.Ext(original))
		if ext == "" {
			return ".bin"
		}
		return ext
	}
}

func nowRFC3339() string {
	return time.Now().UTC().Format(time.RFC3339)
}

package httpapi

import (
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"open-cmms/internal/models"
)

// Manual lockout/tagout (LOTO) record lists. Technicians pick isolation points by
// hand and record lock state, lock/tag number, who, when, notes, and photos.
// Isolation points are chosen by the technician. There is no
// automatic suggestion of isolation points, and no live equipment I/O.

func displayName(cu ctxUser) string {
	if cu.User.DisplayName != "" {
		return cu.User.DisplayName
	}
	return cu.User.Username
}

// friendlyDBError replaces raw SQLite constraint text with a plain message.
func friendlyDBError(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if strings.Contains(strings.ToUpper(msg), "FOREIGN KEY CONSTRAINT FAILED") {
		return "a linked record (asset, location, photo, component, or work order) does not exist"
	}
	return msg
}

func (s *Server) listLOTOLists(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	assetID, _ := strconv.ParseInt(r.URL.Query().Get("asset_id"), 10, 64)
	v, err := s.Store.ListLOTOLists(assetID)
	writeList(w, v, err)
}

func (s *Server) createLOTOList(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	var in models.LOTOList
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid json"})
		return
	}
	if in.AssetID <= 0 {
		writeJSON(w, 400, map[string]string{"error": "asset_id is required: a LOTO list belongs to one piece of equipment"})
		return
	}
	if _, err := s.Store.AssetByID(in.AssetID); err != nil {
		writeJSON(w, 400, map[string]string{"error": fmt.Sprintf("asset %d not found", in.AssetID)})
		return
	}
	if strings.TrimSpace(in.CreatedBy) == "" {
		in.CreatedBy = displayName(cu)
	}
	l, err := s.Store.CreateLOTOList(in)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": friendlyDBError(err)})
		return
	}
	s.audit(cu, "create", "loto_list", l.ID, l.Title)
	writeJSON(w, 201, l)
}

func (s *Server) getLOTOList(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	d, err := s.Store.LOTOListDetail(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "LOTO list not found"})
		return
	}
	writeJSON(w, 200, d)
}

func (s *Server) updateLOTOList(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	existing, err := s.Store.LOTOListByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "LOTO list not found"})
		return
	}
	var raw map[string]json.RawMessage
	if err := readJSON(r, &raw); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid json"})
		return
	}
	if v, ok := raw["title"]; ok {
		_ = json.Unmarshal(v, &existing.Title)
	}
	if v, ok := raw["notes"]; ok {
		_ = json.Unmarshal(v, &existing.Notes)
	}
	if err := s.Store.UpdateLOTOList(existing); err != nil {
		writeJSON(w, 400, map[string]string{"error": friendlyDBError(err)})
		return
	}
	s.audit(cu, "update", "loto_list", existing.ID, existing.Title)
	updated, _ := s.Store.LOTOListByID(existing.ID)
	writeJSON(w, 200, updated)
}

func (s *Server) deleteLOTOList(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	existing, err := s.Store.LOTOListByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "LOTO list not found"})
		return
	}
	if err := s.Store.DeleteLOTOList(existing.ID); err != nil {
		writeJSON(w, 400, map[string]string{"error": friendlyDBError(err)})
		return
	}
	s.audit(cu, "delete", "loto_list", existing.ID, existing.Title)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func lotoPointName(p models.LOTOPoint) string {
	if p.Tag != "" {
		return "LOTO " + p.Tag
	}
	return "LOTO " + p.Label
}

func (s *Server) saveLOTOPhotoPart(fh *multipart.FileHeader, assetID *int64, label, note string) (models.SitePhoto, error) {
	photo, err := s.saveUploadedPhotoPart(fh, models.PIDComponent{AssetID: assetID, Tag: label}, note)
	if err != nil {
		return photo, err
	}
	photo.PinID = "loto"
	photo.AssetName = label
	_ = s.Store.UpdatePhoto(photo)
	return photo, nil
}

// missingPhotoID returns the first photo id that does not exist, or 0.
func (s *Server) missingPhotoID(ids []int64) int64 {
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, err := s.Store.PhotoByID(id); err != nil {
			return id
		}
	}
	return 0
}

type lotoRecordInput struct {
	ComponentID *int64  `json:"component_id"`
	Tag         string  `json:"tag"`
	Label       string  `json:"label"`
	LockState   string  `json:"lock_state"`
	LockNumber  string  `json:"lock_number"`
	RecordedBy  string  `json:"recorded_by"`
	RecordedAt  string  `json:"recorded_at"`
	ChangedBy   string  `json:"changed_by"`
	ChangedAt   string  `json:"changed_at"`
	Note        string  `json:"note"`
	PhotoIDs    []int64 `json:"photo_ids"`
}

// readLOTORecord parses a JSON or multipart lock record and stores uploaded photos.
func (s *Server) readLOTORecord(w http.ResponseWriter, r *http.Request, assetID *int64, label string) (in lotoRecordInput, photoIDs []int64, ok bool) {
	ct := strings.ToLower(r.Header.Get("Content-Type"))
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(24 << 20); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid multipart form"})
			return in, nil, false
		}
		in.Tag = r.FormValue("tag")
		in.Label = r.FormValue("label")
		in.LockState = r.FormValue("lock_state")
		in.LockNumber = r.FormValue("lock_number")
		in.RecordedBy = r.FormValue("recorded_by")
		in.RecordedAt = r.FormValue("recorded_at")
		in.ChangedBy = r.FormValue("changed_by")
		in.ChangedAt = r.FormValue("changed_at")
		in.Note = r.FormValue("note")
		if v := strings.TrimSpace(r.FormValue("component_id")); v != "" {
			if id, err := strconv.ParseInt(v, 10, 64); err == nil && id > 0 {
				in.ComponentID = &id
			}
		}
		var parts []*multipart.FileHeader
		if r.MultipartForm != nil {
			parts = append(parts, r.MultipartForm.File["photos"]...)
			parts = append(parts, r.MultipartForm.File["photo"]...)
		}
		for _, fh := range parts {
			photo, err := s.saveLOTOPhotoPart(fh, assetID, label, in.Note)
			if err != nil {
				writeJSON(w, 400, map[string]string{"error": err.Error()})
				return in, nil, false
			}
			photoIDs = append(photoIDs, photo.ID)
		}
		return in, photoIDs, true
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid json"})
		return in, nil, false
	}
	if missing := s.missingPhotoID(in.PhotoIDs); missing != 0 {
		writeJSON(w, 400, map[string]string{"error": fmt.Sprintf("photo %d not found", missing)})
		return in, nil, false
	}
	return in, in.PhotoIDs, true
}

func (s *Server) addLOTOPoint(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	list, err := s.Store.LOTOListByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "LOTO list not found"})
		return
	}
	assetID := list.AssetID
	in, photoIDs, ok := s.readLOTORecord(w, r, &assetID, "LOTO "+list.Title)
	if !ok {
		return
	}
	by := in.RecordedBy
	if strings.TrimSpace(by) == "" {
		by = displayName(cu)
	}
	if in.ComponentID != nil {
		if _, err := s.Store.PIDComponentByID(*in.ComponentID); err != nil {
			writeJSON(w, 400, map[string]string{"error": fmt.Sprintf("P&ID component %d not found", *in.ComponentID)})
			return
		}
	}
	pt, err := s.Store.AddLOTOPoint(models.LOTOPoint{
		ListID:      list.ID,
		ComponentID: in.ComponentID,
		Tag:         in.Tag,
		Label:       in.Label,
		LockState:   in.LockState,
		LockNumber:  in.LockNumber,
		RecordedBy:  by,
		RecordedAt:  in.RecordedAt,
		Note:        in.Note,
	}, photoIDs)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": friendlyDBError(err)})
		return
	}
	s.audit(cu, "add_point", "loto_list", list.ID, lotoPointName(pt))
	writeJSON(w, 201, pt)
}

func (s *Server) recordLOTOPointChange(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	pt, err := s.Store.LOTOPointByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "LOTO point not found"})
		return
	}
	var assetID *int64
	if list, err := s.Store.LOTOListByID(pt.ListID); err == nil {
		a := list.AssetID
		assetID = &a
	}
	in, photoIDs, ok := s.readLOTORecord(w, r, assetID, lotoPointName(pt))
	if !ok {
		return
	}
	by := in.ChangedBy
	if strings.TrimSpace(by) == "" {
		by = in.RecordedBy
	}
	if strings.TrimSpace(by) == "" {
		by = displayName(cu)
	}
	at := in.ChangedAt
	if strings.TrimSpace(at) == "" {
		at = in.RecordedAt
	}
	state := in.LockState
	if strings.TrimSpace(state) == "" {
		state = pt.LockState
	}
	entry, err := s.Store.RecordLOTOPointChange(pt.ID, state, in.LockNumber, by, at, in.Note, photoIDs)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": friendlyDBError(err)})
		return
	}
	s.audit(cu, "lock_record", "loto_point", pt.ID, fmt.Sprintf("%s -> %s", entry.PreviousLockState, entry.LockState))
	writeJSON(w, 201, entry)
}

func (s *Server) deleteLOTOPoint(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	pt, err := s.Store.LOTOPointByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "LOTO point not found"})
		return
	}
	if err := s.Store.DeleteLOTOPoint(pt.ID); err != nil {
		writeJSON(w, 400, map[string]string{"error": friendlyDBError(err)})
		return
	}
	s.audit(cu, "delete_point", "loto_list", pt.ListID, lotoPointName(pt))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) linkLOTOWorkOrder(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	list, err := s.Store.LOTOListByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "LOTO list not found"})
		return
	}
	var in struct {
		WorkOrderID int64 `json:"work_order_id"`
	}
	if err := readJSON(r, &in); err != nil || in.WorkOrderID <= 0 {
		writeJSON(w, 400, map[string]string{"error": "work_order_id is required"})
		return
	}
	wo, err := s.Store.WorkOrderByID(in.WorkOrderID)
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "work order not found"})
		return
	}
	if err := s.Store.LinkLOTOWorkOrder(list.ID, wo.ID); err != nil {
		writeJSON(w, 400, map[string]string{"error": friendlyDBError(err)})
		return
	}
	s.audit(cu, "link_wo", "loto_list", list.ID, wo.Number)
	writeJSON(w, 201, wo)
}

func (s *Server) unlinkLOTOWorkOrder(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	listID := pathID(r)
	woID, _ := strconv.ParseInt(r.PathValue("woId"), 10, 64)
	if woID <= 0 {
		writeJSON(w, 400, map[string]string{"error": "invalid work order id"})
		return
	}
	if err := s.Store.UnlinkLOTOWorkOrder(listID, woID); err != nil {
		writeJSON(w, 400, map[string]string{"error": friendlyDBError(err)})
		return
	}
	s.audit(cu, "unlink_wo", "loto_list", listID, strconv.FormatInt(woID, 10))
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) listWorkOrderLOTOLists(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	v, err := s.Store.ListLOTOListsForWorkOrder(pathID(r))
	writeList(w, v, err)
}

func (s *Server) listAllLOTOWorkOrderLinks(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	m, err := s.Store.ListAllLOTOWorkOrderLinks()
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, m)
}

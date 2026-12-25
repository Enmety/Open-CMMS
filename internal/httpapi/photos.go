package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"open-cmms/internal/auth"
	"open-cmms/internal/campus"
	"open-cmms/internal/models"
)

func (s *Server) getCampus(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	locs, err := s.Store.ListLocations()
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	assets, err := s.Store.ListAssets()
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, campus.Build(s.Store.Setting("org_name", "Facility"), locs, assets))
}

func (s *Server) listPhotos(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	v, err := s.Store.ListPhotos()
	writeList(w, v, err)
}

func (s *Server) uploadPhoto(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !cu.User.Permissions.ManageWorkOrders && cu.User.Role != string(auth.RoleAdmin) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid upload"})
		return
	}
	file, hdr, err := r.FormFile("photo")
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "photo file required"})
		return
	}
	defer file.Close()
	head := make([]byte, 512)
	n, _ := file.Read(head)
	ctype := http.DetectContentType(head[:n])
	if !strings.HasPrefix(ctype, "image/") {
		writeJSON(w, 400, map[string]string{"error": "only image uploads are allowed"})
		return
	}
	name, err := auth.RandomToken(12)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "filename"})
		return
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
	filename := name + ext
	dstPath := filepath.Join(s.DataDir, "photos", filename)
	dst, err := os.Create(dstPath)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "store photo"})
		return
	}
	if _, err := dst.Write(head[:n]); err != nil {
		_ = dst.Close()
		writeJSON(w, 500, map[string]string{"error": "write photo"})
		return
	}
	if _, err := io.Copy(dst, file); err != nil {
		_ = dst.Close()
		writeJSON(w, 500, map[string]string{"error": "write photo"})
		return
	}
	_ = dst.Close()
	photo, err := s.Store.CreatePhoto(models.SitePhoto{
		Filename: filename, OriginalName: hdr.Filename, ContentType: ctype,
		Building: r.FormValue("building"), Floor: r.FormValue("floor"), Room: r.FormValue("room"),
		AssetName: r.FormValue("asset_name"), PinID: r.FormValue("pin_id"), Notes: r.FormValue("notes"),
	})
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "create", "photo", photo.ID, photo.OriginalName)
	writeJSON(w, 201, photo)
}

func (s *Server) updatePhoto(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !cu.User.Permissions.ManageWorkOrders && cu.User.Role != string(auth.RoleAdmin) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	existing, err := s.Store.PhotoByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	var in models.SitePhoto
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid json"})
		return
	}
	existing.Building = in.Building
	existing.Floor = in.Floor
	existing.Room = in.Room
	existing.AssetName = in.AssetName
	existing.AssetID = in.AssetID
	existing.PinID = in.PinID
	existing.Notes = in.Notes
	if err := s.Store.UpdatePhoto(existing); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "update", "photo", existing.ID, existing.AssetName)
	updated, _ := s.Store.PhotoByID(existing.ID)
	writeJSON(w, 200, updated)
}

func (s *Server) photoFile(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	photo, err := s.Store.PhotoByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "not found"})
		return
	}
	path := filepath.Join(s.DataDir, "photos", filepath.Base(photo.Filename))
	http.ServeFile(w, r, path)
}

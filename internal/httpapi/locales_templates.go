package httpapi

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"open-cmms/internal/tmpl"
	"open-cmms/web"
)

var validLocaleRe = regexp.MustCompile("^[A-Za-z]{2,3}(?:-[A-Za-z0-9]{2,8})*$")

type localeInfo struct {
	Code string `json:"code"`
	Name string `json:"name"`
	Dir  string `json:"dir"`
}

func (s *Server) localeOverrideDirs() []string {
	dirs := []string{}
	if s.DataDir != "" {
		dirs = append(dirs, filepath.Join(s.DataDir, "locales"))
	}
	if exe, err := os.Executable(); err == nil && exe != "" {
		dirs = append(dirs, filepath.Join(filepath.Dir(exe), "locales"))
	}
	dirs = append(dirs, "locales")
	return dirs
}

func parseLocaleMeta(code string, raw []byte) localeInfo {
	info := localeInfo{Code: code, Name: code, Dir: "ltr"}
	var doc struct {
		Meta struct {
			Code string `json:"code"`
			Name string `json:"name"`
			Dir  string `json:"dir"`
		} `json:"_meta"`
	}
	if err := json.Unmarshal(raw, &doc); err == nil {
		if doc.Meta.Name != "" {
			info.Name = doc.Meta.Name
		}
		if doc.Meta.Dir == "rtl" || doc.Meta.Dir == "ltr" {
			info.Dir = doc.Meta.Dir
		}
	}
	return info
}

func (s *Server) listLocales(w http.ResponseWriter, r *http.Request) {
	byCode := map[string]localeInfo{}
	if entries, err := fs.ReadDir(web.FS, "locales"); err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
				continue
			}
			code := strings.TrimSuffix(e.Name(), ".json")
			if !validLocaleRe.MatchString(code) {
				continue
			}
			if raw, err := web.FS.ReadFile("locales/" + e.Name()); err == nil {
				byCode[code] = parseLocaleMeta(code, raw)
			}
		}
	}
	for _, dir := range s.localeOverrideDirs() {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
				continue
			}
			code := strings.TrimSuffix(e.Name(), ".json")
			if !validLocaleRe.MatchString(code) {
				continue
			}
			if raw, err := os.ReadFile(filepath.Join(dir, e.Name())); err == nil {
				byCode[code] = parseLocaleMeta(code, raw)
			}
		}
	}
	allowed := map[string]bool{}
	if len(s.EnabledLanguages) > 0 {
		allowed["en-US"] = true
		for _, code := range s.EnabledLanguages {
			allowed[strings.TrimSpace(code)] = true
		}
	}
	list := make([]localeInfo, 0, len(byCode))
	for code, v := range byCode {
		if len(allowed) > 0 && !allowed[code] {
			continue
		}
		list = append(list, v)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Code == "en-US" {
			return true
		}
		if list[j].Code == "en-US" {
			return false
		}
		return list[i].Code < list[j].Code
	})
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) getLocale(w http.ResponseWriter, r *http.Request) {
	file := r.PathValue("file")
	if !strings.HasSuffix(file, ".json") {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "locale not found"})
		return
	}
	code := strings.TrimSuffix(file, ".json")
	if !validLocaleRe.MatchString(code) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid locale code"})
		return
	}
	for _, dir := range s.localeOverrideDirs() {
		if raw, err := os.ReadFile(filepath.Join(dir, code+".json")); err == nil && json.Valid(raw) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_, _ = w.Write(raw)
			return
		}
	}
	raw, err := web.FS.ReadFile("locales/" + code + ".json")
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "locale not found"})
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(raw)
}

func (s *Server) homesteadTemplate(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	b, err := web.FS.ReadFile("templates/homestead-personal.json")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "missing homestead template"})
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="homestead-personal.json"`)
	_, _ = w.Write(b)
}

func (s *Server) applyHomesteadTemplate(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireAdmin(w, cu) {
		return
	}
	raw, err := web.FS.ReadFile("templates/homestead-personal.json")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "missing homestead template"})
		return
	}
	pack, err := tmpl.Parse(raw)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if err := s.Store.WipeWorkspace(pack.Name); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if err := tmpl.Import(s.Store, pack); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	s.markUserContent()
	_ = s.Store.SetSetting("wizard_completed", "1")
	s.audit(cu, "apply", "template", 0, pack.Name)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"name":         pack.Name,
		"locations":    len(pack.Locations),
		"assets":       len(pack.Assets),
		"pm_schedules": len(pack.PMSchedules),
	})
}

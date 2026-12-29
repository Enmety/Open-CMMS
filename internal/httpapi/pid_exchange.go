package httpapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"open-cmms/internal/store"
)

func (s *Server) exportPIDDiagram(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	id := pathID(r)
	d, err := s.Store.PIDDiagramByID(id)
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "diagram not found"})
		return
	}
	out, err := s.Store.ExportPIDDiagram(id)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	safe := strings.Map(func(c rune) rune {
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' {
			return c
		}
		return '-'
	}, d.Name)
	if strings.Trim(safe, "-") == "" {
		safe = fmt.Sprintf("diagram-%d", d.ID)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.open-cmms-pid.json"`, safe))
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(out)
}

func (s *Server) importPIDDiagram(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !canManagePID(cu) {
		writeJSON(w, 403, map[string]string{"error": "forbidden"})
		return
	}
	var body []byte
	// Accept a raw JSON body or a multipart upload with a "file" field.
	if strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "multipart/form-data") {
		if err := r.ParseMultipartForm(8 << 20); err != nil {
			writeJSON(w, 400, map[string]string{"error": "invalid multipart form"})
			return
		}
		f, _, err := r.FormFile("file")
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": "file field required"})
			return
		}
		defer f.Close()
		body, err = io.ReadAll(io.LimitReader(f, 8<<20))
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": "could not read upload"})
			return
		}
	} else {
		var err error
		body, err = io.ReadAll(io.LimitReader(r.Body, 8<<20))
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": "could not read upload"})
			return
		}
	}
	var in store.PIDExport
	if err := json.Unmarshal(body, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid JSON file"})
		return
	}
	res, err := s.Store.ImportPIDDiagram(in, displayName(cu))
	if err != nil {
		writeJSON(w, pidWriteStatus(err), map[string]string{"error": friendlyDBError(err)})
		return
	}
	s.audit(cu, "import", "pid_diagram", res.DiagramID, in.Diagram.Name)
	writeJSON(w, 201, res)
}

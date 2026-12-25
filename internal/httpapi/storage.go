package httpapi

import (
	"net/http"
	"os/exec"
	"runtime"

	"open-cmms/internal/config"
)

func (s *Server) storageLayout() config.ImportsLayout {
	layout, _ := config.EnsureImportsLayout(s.DataDir, s.ImportsDir)
	return layout
}

func (s *Server) getStorageInfo(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	layout := s.storageLayout()
	writeJSON(w, http.StatusOK, map[string]any{
		"data_dir":    layout.DataDir,
		"imports_dir": layout.ImportsDir,
		"subfolders": map[string]string{
			"assets":     layout.Assets,
			"pictures":   layout.Pictures,
			"floorplans": layout.Floorplans,
			"manuals":    layout.Manuals,
		},
		"platform": runtime.GOOS,
	})
}

func (s *Server) openImportsFolder(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	layout := s.storageLayout()
	opened := false
	msg := "Imports folder ready at " + layout.ImportsDir
	if runtime.GOOS == "windows" {
		if err := exec.Command("explorer.exe", layout.ImportsDir).Start(); err == nil {
			opened = true
			msg = "Opened Imports folder in Windows Explorer: " + layout.ImportsDir
		} else {
			msg = "Imports folder path: " + layout.ImportsDir + " (Explorer launch error: " + err.Error() + ")"
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"opened":      opened,
		"path":        layout.ImportsDir,
		"imports_dir": layout.ImportsDir,
		"data_dir":    layout.DataDir,
		"subfolders": map[string]string{
			"assets":     layout.Assets,
			"pictures":   layout.Pictures,
			"floorplans": layout.Floorplans,
			"manuals":    layout.Manuals,
		},
		"platform": runtime.GOOS,
		"message":  msg,
	})
}

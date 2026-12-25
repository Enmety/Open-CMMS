package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// FileConfig is an optional config.json placed beside cmms.exe (written by the
// Windows installer or edited manually) to configure storage paths and locales.
type FileConfig struct {
	DataDir          string   `json:"data_dir,omitempty"`
	ImportsDir       string   `json:"imports_dir,omitempty"`
	EnabledLanguages []string `json:"enabled_languages,omitempty"`
	DefaultLanguage  string   `json:"default_language,omitempty"`
}

// ImportsLayout describes the single clean Imports folder and its 4 subfolders.
type ImportsLayout struct {
	DataDir    string `json:"data_dir"`
	ImportsDir string `json:"imports_dir"`
	Assets     string `json:"assets"`
	Pictures   string `json:"pictures"`
	Floorplans string `json:"floorplans"`
	Manuals    string `json:"manuals"`
}

// LoadNearExecutable looks for config.json beside the running binary, then CWD.
func LoadNearExecutable() FileConfig {
	candidates := []string{}
	if exe, err := os.Executable(); err == nil && exe != "" {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "config.json"))
	}
	candidates = append(candidates, "config.json")
	for _, p := range candidates {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var cfg FileConfig
		if err := json.Unmarshal(raw, &cfg); err == nil {
			return cfg
		}
	}
	return FileConfig{}
}

// ResolveDataDir resolves the data directory using precedence:
// explicit flag > OPEN_CMMS_DATA_DIR / CMMS_DATA env > config.json > ./data.
func ResolveDataDir(flagVal string, flagSet bool, fileCfg FileConfig) string {
	if flagSet && strings.TrimSpace(flagVal) != "" {
		return strings.TrimSpace(flagVal)
	}
	if v := strings.TrimSpace(os.Getenv("OPEN_CMMS_DATA_DIR")); v != "" {
		return v
	}
	if v := strings.TrimSpace(os.Getenv("CMMS_DATA")); v != "" {
		return v
	}
	if strings.TrimSpace(fileCfg.DataDir) != "" {
		return strings.TrimSpace(fileCfg.DataDir)
	}
	if strings.TrimSpace(flagVal) != "" {
		return strings.TrimSpace(flagVal)
	}
	return "./data"
}

// ResolveImportsDir resolves the Imports folder using precedence:
// explicit flag > OPEN_CMMS_IMPORTS_DIR env > config.json > <dataDir>/Imports.
func ResolveImportsDir(flagVal string, flagSet bool, dataDir string, fileCfg FileConfig) string {
	if flagSet && strings.TrimSpace(flagVal) != "" {
		return strings.TrimSpace(flagVal)
	}
	if v := strings.TrimSpace(os.Getenv("OPEN_CMMS_IMPORTS_DIR")); v != "" {
		return v
	}
	if strings.TrimSpace(fileCfg.ImportsDir) != "" {
		return strings.TrimSpace(fileCfg.ImportsDir)
	}
	return filepath.Join(dataDir, "Imports")
}

// EnsureImportsLayout creates the Imports folder and its 4 standard subfolders
// (Assets, Pictures, Floorplans, Manuals) and returns their absolute paths.
func EnsureImportsLayout(dataDir, importsDir string) (ImportsLayout, error) {
	if strings.TrimSpace(dataDir) == "" {
		dataDir = "./data"
	}
	if strings.TrimSpace(importsDir) == "" {
		importsDir = filepath.Join(dataDir, "Imports")
	}
	absData, err := filepath.Abs(dataDir)
	if err != nil {
		absData = dataDir
	}
	absImports, err := filepath.Abs(importsDir)
	if err != nil {
		absImports = importsDir
	}
	layout := ImportsLayout{
		DataDir:    absData,
		ImportsDir: absImports,
		Assets:     filepath.Join(absImports, "Assets"),
		Pictures:   filepath.Join(absImports, "Pictures"),
		Floorplans: filepath.Join(absImports, "Floorplans"),
		Manuals:    filepath.Join(absImports, "Manuals"),
	}
	for _, dir := range []string{absData, layout.ImportsDir, layout.Assets, layout.Pictures, layout.Floorplans, layout.Manuals} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return layout, err
		}
	}
	return layout, nil
}

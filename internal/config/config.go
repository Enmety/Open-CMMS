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

// ImportsLayout describes the Imports folder and organized subfolders used by
// the Universal Import Center (People, Vendors, Payroll, Assets, Parts,
// Locations, SOPs, Manuals, Pictures, Floorplans, PLC).
type ImportsLayout struct {
	DataDir    string `json:"data_dir"`
	ImportsDir string `json:"imports_dir"`
	People     string `json:"people"`
	Vendors    string `json:"vendors"`
	Payroll    string `json:"payroll"`
	Assets     string `json:"assets"`
	Parts      string `json:"parts"`
	Locations  string `json:"locations"`
	SOPs       string `json:"sops"`
	Pictures   string `json:"pictures"`
	Floorplans string `json:"floorplans"`
	Manuals    string `json:"manuals"`
	PLC        string `json:"plc"`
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

// ImportSubfolders lists the organized Imports subfolder names.
var ImportSubfolders = []string{
	"People", "Vendors", "Payroll", "Assets", "Parts", "Locations",
	"SOPs", "Manuals", "Pictures", "Floorplans", "PLC",
}

// EnsureImportsLayout creates the Imports folder and its organized subfolders
// and returns their absolute paths.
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
		People:     filepath.Join(absImports, "People"),
		Vendors:    filepath.Join(absImports, "Vendors"),
		Payroll:    filepath.Join(absImports, "Payroll"),
		Assets:     filepath.Join(absImports, "Assets"),
		Parts:      filepath.Join(absImports, "Parts"),
		Locations:  filepath.Join(absImports, "Locations"),
		SOPs:       filepath.Join(absImports, "SOPs"),
		Pictures:   filepath.Join(absImports, "Pictures"),
		Floorplans: filepath.Join(absImports, "Floorplans"),
		Manuals:    filepath.Join(absImports, "Manuals"),
		PLC:        filepath.Join(absImports, "PLC"),
	}
	dirs := []string{absData, layout.ImportsDir}
	dirs = append(dirs,
		layout.People, layout.Vendors, layout.Payroll, layout.Assets, layout.Parts, layout.Locations,
		layout.SOPs, layout.Manuals, layout.Pictures, layout.Floorplans, layout.PLC,
	)
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return layout, err
		}
	}
	return layout, nil
}

// SubfolderMap returns a name→path map of Imports subfolders.
func (l ImportsLayout) SubfolderMap() map[string]string {
	return map[string]string{
		"people":     l.People,
		"vendors":    l.Vendors,
		"payroll":    l.Payroll,
		"assets":     l.Assets,
		"parts":      l.Parts,
		"locations":  l.Locations,
		"sops":       l.SOPs,
		"manuals":    l.Manuals,
		"pictures":   l.Pictures,
		"floorplans": l.Floorplans,
		"plc":        l.PLC,
	}
}

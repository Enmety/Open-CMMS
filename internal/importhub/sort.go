package importhub

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"open-cmms/internal/config"
)

// ClassifyFile picks an Imports subfolder category from filename + optional parsed hint.
func ClassifyFile(filename string, hint EntityType) EntityType {
	if hint != "" && hint != EntityUnknown {
		switch hint {
		case EntityPeople, EntityPayroll, EntityVendors, EntityAssets, EntityParts, EntityLocations,
			EntitySOP, EntityManual, EntityPicture, EntityFloorplan, EntityPLC:
			return hint
		case EntityWorkOrders, EntityPM, EntityMeters, EntityCategories:
			return EntityAssets // structured data alongside assets by default for storage
		}
	}
	ext := strings.ToLower(filepath.Ext(filename))
	base := strings.ToLower(filename)
	switch ext {
	case ".pdf", ".docx", ".doc", ".rtf":
		if strings.Contains(base, "sop") {
			return EntitySOP
		}
		return EntityManual
	case ".md", ".txt":
		if strings.Contains(base, "sop") {
			return EntitySOP
		}
		if strings.Contains(base, "manual") || strings.Contains(base, "guide") {
			return EntityManual
		}
		return EntityUnknown // may be structured
	case ".png", ".jpg", ".jpeg", ".webp", ".gif", ".bmp":
		return EntityPicture
	case ".svg", ".dxf", ".dwg", ".glb", ".gltf", ".obj", ".stl":
		return EntityFloorplan
	case ".l5x", ".eds":
		return EntityPLC
	case ".vcf", ".vcard", ".ldif":
		return EntityPeople
	}
	if strings.Contains(base, "payroll") || strings.Contains(base, "hr_") || strings.Contains(base, "roster") {
		return EntityPayroll
	}
	if strings.Contains(base, "vendor") || strings.Contains(base, "supplier") || strings.Contains(base, "contractor") {
		return EntityVendors
	}
	if strings.Contains(base, "part") || strings.Contains(base, "inventory") || strings.Contains(base, "stock") {
		return EntityParts
	}
	if strings.Contains(base, "location") || strings.Contains(base, "site") || strings.Contains(base, "building") {
		return EntityLocations
	}
	if strings.Contains(base, "people") || strings.Contains(base, "user") || strings.Contains(base, "employee") || strings.Contains(base, "directory") {
		return EntityPeople
	}
	if strings.Contains(base, "plc") || strings.Contains(base, "tag") || strings.Contains(base, "modbus") {
		return EntityPLC
	}
	if strings.Contains(base, "asset") || strings.Contains(base, "equipment") {
		return EntityAssets
	}
	if strings.Contains(base, "sop") {
		return EntitySOP
	}
	if strings.Contains(base, "manual") {
		return EntityManual
	}
	return EntityUnknown
}

// CategoryFolder maps entity type to Imports subfolder name.
func CategoryFolder(cat EntityType) string {
	switch cat {
	case EntityPeople:
		return "People"
	case EntityPayroll:
		return "Payroll"
	case EntityVendors:
		return "Vendors"
	case EntityAssets, EntityWorkOrders, EntityPM, EntityMeters, EntityCategories:
		return "Assets"
	case EntityParts:
		return "Parts"
	case EntityLocations:
		return "Locations"
	case EntitySOP:
		return "SOPs"
	case EntityManual:
		return "Manuals"
	case EntityPicture:
		return "Pictures"
	case EntityFloorplan:
		return "Floorplans"
	case EntityPLC:
		return "PLC"
	default:
		return "Assets"
	}
}

// IsBinaryAttachment returns true for unstructured files that belong in the Files library.
func IsBinaryAttachment(cat EntityType) bool {
	switch cat {
	case EntitySOP, EntityManual, EntityPicture, EntityFloorplan, EntityPLC:
		return true
	default:
		return false
	}
}

// SortAndStore writes raw bytes into the correct Imports subfolder.
func SortAndStore(importsDir, originalName string, raw []byte, hint EntityType) (SortResult, error) {
	if strings.TrimSpace(importsDir) == "" {
		importsDir = "./data/Imports"
	}
	layout, err := config.EnsureImportsLayout("", importsDir)
	if err != nil {
		return SortResult{}, err
	}
	cat := ClassifyFile(originalName, hint)
	folder := CategoryFolder(cat)
	destDir := filepath.Join(layout.ImportsDir, folder)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return SortResult{}, err
	}
	safe := sanitizeFilename(originalName)
	stamp := time.Now().UTC().Format("20060102-150405")
	destName := fmt.Sprintf("%s_%s", stamp, safe)
	destPath := filepath.Join(destDir, destName)
	if err := os.WriteFile(destPath, raw, 0o644); err != nil {
		return SortResult{}, err
	}
	return SortResult{
		OriginalName: originalName,
		StoredPath:   destPath,
		Category:     cat,
	}, nil
}

func sanitizeFilename(name string) string {
	name = filepath.Base(name)
	name = strings.ReplaceAll(name, "..", "_")
	var b strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	out := b.String()
	if out == "" || out == "." {
		return "upload.bin"
	}
	return out
}

// Package importhub provides Universal Import Center parsing, auto-mapping,
// file sorting, dry-run preview, and idempotent commit for Open-CMMS.
// All code in this package is original MIT-licensed work.
package importhub

// EntityType identifies the CMMS/HR category of an import file.
type EntityType string

const (
	EntityPeople     EntityType = "people"
	EntityPayroll    EntityType = "payroll"
	EntityVendors    EntityType = "vendors"
	EntityAssets     EntityType = "assets"
	EntityParts      EntityType = "parts"
	EntityLocations  EntityType = "locations"
	EntityWorkOrders EntityType = "work_orders"
	EntityPM         EntityType = "pm"
	EntityMeters     EntityType = "meters"
	EntityCategories EntityType = "categories"
	EntitySOP        EntityType = "sops"
	EntityManual     EntityType = "manuals"
	EntityPicture    EntityType = "pictures"
	EntityFloorplan  EntityType = "floorplans"
	EntityPLC        EntityType = "plc"
	EntityUnknown    EntityType = "unknown"
)

// ParsedTable is a normalized tabular import (headers + rows of string cells).
type ParsedTable struct {
	Format     string              `json:"format"`
	Encoding   string              `json:"encoding"`
	Delimiter  string              `json:"delimiter,omitempty"`
	Headers    []string            `json:"headers"`
	Rows       []map[string]string `json:"rows"`
	EntityHint EntityType          `json:"entity_hint,omitempty"`
	Warnings   []string            `json:"warnings,omitempty"`
}

// ColumnMapping maps a source header to a canonical Open-CMMS field.
type ColumnMapping struct {
	Source     string `json:"source"`
	Target     string `json:"target"`
	Confidence float64 `json:"confidence"`
	SynonymOf  string `json:"synonym_of,omitempty"`
}

// PreviewRow is one dry-run outcome.
type PreviewRow struct {
	Index   int               `json:"index"`
	Action  string            `json:"action"` // create | update | skip | warn
	Key     string            `json:"key,omitempty"`
	Message string            `json:"message,omitempty"`
	Values  map[string]string `json:"values,omitempty"`
}

// PreviewResult is the dry-run summary before commit.
type PreviewResult struct {
	Entity      EntityType     `json:"entity"`
	Mappings    []ColumnMapping `json:"mappings"`
	CreateCount int            `json:"create_count"`
	UpdateCount int            `json:"update_count"`
	SkipCount   int            `json:"skip_count"`
	WarnCount   int            `json:"warn_count"`
	Rows        []PreviewRow   `json:"rows"`
	Warnings    []string       `json:"warnings,omitempty"`
}

// SortResult describes where an uploaded file was stored.
type SortResult struct {
	OriginalName string     `json:"original_name"`
	StoredPath   string     `json:"stored_path"`
	Category     EntityType `json:"category"`
	Registered   bool       `json:"registered"` // registered into Files library
	FileID       int64      `json:"file_id,omitempty"`
}

// CommitResult summarizes an applied import.
type CommitResult struct {
	Entity       EntityType `json:"entity"`
	Created      int        `json:"created"`
	Updated      int        `json:"updated"`
	Skipped      int        `json:"skipped"`
	Warned       int        `json:"warned"`
	Messages     []string   `json:"messages,omitempty"`
}

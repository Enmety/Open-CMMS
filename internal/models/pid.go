package models

// Maintenance-only recorded states for P&ID valves and components.
// States are entered manually by technicians; Open-CMMS performs no live equipment control.
const (
	PIDStateOpen      = "open"
	PIDStateClosed    = "closed"
	PIDStateThrottled = "throttled"
	PIDStateLockedOut = "locked_out"
)

// ValidPIDRecordedState returns true if s is one of the four valid manual recorded states.
func ValidPIDRecordedState(s string) bool {
	return s == PIDStateOpen || s == PIDStateClosed || s == PIDStateThrottled || s == PIDStateLockedOut
}

// PIDDiagram represents a maintenance-only P&ID per system or area.
type PIDDiagram struct {
	ID                int64  `json:"id"`
	Name              string `json:"name"`
	SystemArea        string `json:"system_area"`
	LocationID        *int64 `json:"location_id,omitempty"`
	Description       string `json:"description"`
	SourceKind        string `json:"source_kind"`
	ImageFilename     string `json:"image_filename,omitempty"`
	ImageOriginalName string `json:"image_original_name,omitempty"`
	ImageContentType  string `json:"image_content_type,omitempty"`
	ImageURL          string `json:"image_url,omitempty"`
	SVGMarkup         string `json:"svg_markup,omitempty"`
	CanvasJSON        string `json:"canvas_json,omitempty"`
	Width             int    `json:"width"`
	Height            int    `json:"height"`
	ComponentCount    int    `json:"component_count"`
	CreatedBy         string `json:"created_by"`
	CreatedAt         string `json:"created_at"`
	UpdatedAt         string `json:"updated_at"`
}

// PIDComponent represents a clickable valve or component placed on a P&ID diagram.
type PIDComponent struct {
	ID             int64   `json:"id"`
	DiagramID      int64   `json:"diagram_id"`
	AssetID        *int64  `json:"asset_id,omitempty"`
	AssetName      string  `json:"asset_name,omitempty"`
	Tag            string  `json:"tag"`
	Name           string  `json:"name"`
	Kind           string  `json:"kind"`
	X              float64 `json:"x"`
	Y              float64 `json:"y"`
	RecordedState  string  `json:"recorded_state"`
	Notes          string  `json:"notes"`
	WorkOrderCount int     `json:"work_order_count"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
}

// PIDStateLog tracks manual recorded-state changes and attached local photos.
type PIDStateLog struct {
	ID            int64       `json:"id"`
	ComponentID   int64       `json:"component_id"`
	PreviousState string      `json:"previous_state"`
	RecordedState string      `json:"recorded_state"`
	ChangedBy     string      `json:"changed_by"`
	ChangedAt     string      `json:"changed_at"`
	Note          string      `json:"note"`
	Photos        []SitePhoto `json:"photos"`
}

// PIDDiagramDetail combines a diagram and all placed components.
type PIDDiagramDetail struct {
	Diagram    PIDDiagram     `json:"diagram"`
	Components []PIDComponent `json:"components"`
}

// PIDComponentDetail powers the valve slide-out panel.
type PIDComponentDetail struct {
	Component  PIDComponent  `json:"component"`
	Asset      *Asset        `json:"asset,omitempty"`
	StateLogs  []PIDStateLog `json:"state_logs"`
	WorkOrders []WorkOrder   `json:"work_orders"`
}

// PIDLinkedComponent is a summary of a P&ID valve/component linked to a work order.
type PIDLinkedComponent struct {
	ComponentID   int64  `json:"component_id"`
	DiagramID     int64  `json:"diagram_id"`
	DiagramName   string `json:"diagram_name"`
	Tag           string `json:"tag"`
	Name          string `json:"name"`
	Kind          string `json:"kind"`
	RecordedState string `json:"recorded_state"`
}

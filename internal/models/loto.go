package models

// Manual lockout/tagout (LOTO) record states. These are records a technician
// enters by hand; Open-CMMS does not control equipment or decide isolation points.
const (
	LOTOStateUnlocked           = "unlocked"
	LOTOStateLocked             = "locked"
	LOTOStateVerifiedZeroEnergy = "verified_zero_energy"
)

// LOTOManualNotice is shown wherever LOTO lists appear.
const LOTOManualNotice = "Manual record only. This is not a safety system. Your site's own lockout/tagout procedure rules."

// ValidLOTOLockState reports whether s is one of the three manual lock states.
func ValidLOTOLockState(s string) bool {
	return s == LOTOStateUnlocked || s == LOTOStateLocked || s == LOTOStateVerifiedZeroEnergy
}

// LOTOList is a manual lockout/tagout list for one asset (piece of equipment).
type LOTOList struct {
	ID          int64  `json:"id"`
	AssetID     int64  `json:"asset_id"`
	AssetName   string `json:"asset_name"`
	Title       string `json:"title"`
	Notes       string `json:"notes"`
	CreatedBy   string `json:"created_by"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
	PointCount  int    `json:"point_count"`
	LockedCount int    `json:"locked_count"`
}

// LOTOPoint is one isolation point a technician picked by hand, either a P&ID
// component (ComponentID set, Tag copied from it) or a free-text point (Label).
type LOTOPoint struct {
	ID          int64  `json:"id"`
	ListID      int64  `json:"list_id"`
	ComponentID *int64 `json:"component_id,omitempty"`
	DiagramID   *int64 `json:"diagram_id,omitempty"`
	DiagramName string `json:"diagram_name"`
	Tag         string `json:"tag"`
	Label       string `json:"label"`
	LockState   string `json:"lock_state"`
	LockNumber  string `json:"lock_number"`
	RecordedBy  string `json:"recorded_by"`
	RecordedAt  string `json:"recorded_at"`
	Note        string `json:"note"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// LOTOPointLog is one history entry for a change to an isolation point.
type LOTOPointLog struct {
	ID                int64       `json:"id"`
	PointID           int64       `json:"point_id"`
	PointTag          string      `json:"point_tag"`
	PointLabel        string      `json:"point_label"`
	PreviousLockState string      `json:"previous_lock_state"`
	LockState         string      `json:"lock_state"`
	LockNumber        string      `json:"lock_number"`
	ChangedBy         string      `json:"changed_by"`
	ChangedAt         string      `json:"changed_at"`
	Note              string      `json:"note"`
	Photos            []SitePhoto `json:"photos"`
}

// LOTOListDetail is the full payload for one LOTO list.
type LOTOListDetail struct {
	List       LOTOList       `json:"list"`
	Points     []LOTOPoint    `json:"points"`
	Logs       []LOTOPointLog `json:"logs"`
	WorkOrders []WorkOrder    `json:"work_orders"`
	Notice     string         `json:"notice"`
}

// LOTOLinkedList is a summary of a LOTO list linked to a work order.
type LOTOLinkedList struct {
	ListID     int64  `json:"list_id"`
	AssetID    int64  `json:"asset_id"`
	AssetName  string `json:"asset_name"`
	Title      string `json:"title"`
	PointCount int    `json:"point_count"`
}

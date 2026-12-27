package models

import "open-cmms/internal/auth"

type User struct {
	ID                  int64                    `json:"id"`
	Username            string                   `json:"username"`
	Role                string                   `json:"role"`
	Permissions         auth.Permissions         `json:"permissions"`
	DetailedPermissions auth.DetailedPermissions `json:"detailed_permissions"`
	MustChangePassword  bool                     `json:"must_change_password"`
	LoginEnabled        bool                     `json:"login_enabled"`
	TOTPEnabled         bool                     `json:"totp_enabled"`
	TeamsEmail          string                   `json:"teams_email"`
	SlackHandle         string                   `json:"slack_handle"`
	AvatarURL           string                   `json:"avatar_url"`
	AvatarIcon          string                   `json:"avatar_icon"`
	Email               string                   `json:"email"`
	DisplayName         string                   `json:"display_name"`
	ExternalSource      string                   `json:"external_source,omitempty"`
	ExternalID          string                   `json:"external_id,omitempty"`
	Department          string                   `json:"department"`
	JobTitle            string                   `json:"job_title"`
	EmployeeID          string                   `json:"employee_id"`
	Phone               string                   `json:"phone"`
	Manager             string                   `json:"manager"`
	EmploymentStatus    string                   `json:"employment_status"`
	CreatedAt           string                   `json:"created_at"`
	PasswordHash        string                   `json:"-"`
	TOTPSecret          string                   `json:"-"`
	PermissionsJSON     string                   `json:"-"`
}

type Location struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	ParentID  *int64 `json:"parent_id"`
	Notes     string `json:"notes"`
	Color     string `json:"color"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type Vendor struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	ContactName string `json:"contact_name"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	Specialties string `json:"specialties"`
	Notes       string `json:"notes"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type Asset struct {
	ID            int64          `json:"id"`
	Name          string         `json:"name"`
	Kind          string         `json:"kind"`
	ParentAssetID *int64         `json:"parent_asset_id"`
	LocationID    *int64         `json:"location_id"`
	Status        string         `json:"status"`
	MAC           string         `json:"mac"`
	IP            string         `json:"ip"`
	Serial        string         `json:"serial"`
	LicenseInfo   string         `json:"license_info"`
	CustomFields  map[string]any `json:"custom_fields"`
	FixtureLayout any            `json:"fixture_layout"`
	ExternalSource string         `json:"external_source,omitempty"`
	ExternalID     string         `json:"external_id,omitempty"`
	Notes         string         `json:"notes"`
	CreatedAt     string         `json:"created_at"`
	UpdatedAt     string         `json:"updated_at"`
}

type WorkOrder struct {
	ID              int64          `json:"id"`
	Number          string         `json:"number"`
	Title           string         `json:"title"`
	Description     string         `json:"description"`
	AssetID         *int64         `json:"asset_id"`
	LocationID      *int64         `json:"location_id"`
	Priority        string         `json:"priority"`
	Status          string         `json:"status"`
	AssigneeID      *int64         `json:"assignee_id"`
	LaborHours      float64        `json:"labor_hours"`
	Cost            float64        `json:"cost"`
	IsPM            bool           `json:"is_pm"`
	PMScheduleID    *int64         `json:"pm_schedule_id"`
	InspectFirst    bool           `json:"inspect_first"`
	InspectionNotes string         `json:"inspection_notes"`
	CustomFields    map[string]any `json:"custom_fields"`
	DueAt           string         `json:"due_at"`
	CreatedAt       string         `json:"created_at"`
	UpdatedAt       string         `json:"updated_at"`
	ClosedAt        string         `json:"closed_at"`
}

type PMSchedule struct {
	ID            int64    `json:"id"`
	Name          string   `json:"name"`
	AssetID       *int64   `json:"asset_id"`
	LocationID    *int64   `json:"location_id"`
	InspectFirst  bool     `json:"inspect_first"`
	IntervalDays  int      `json:"interval_days"`
	WearNotes     string   `json:"wear_notes"`
	NextDue       string   `json:"next_due"`
	LastInspected string   `json:"last_inspected"`
	Checklist     []string `json:"checklist"`
	Approved      bool     `json:"approved"`
	CreatedAt     string   `json:"created_at"`
	UpdatedAt     string   `json:"updated_at"`
}

type Part struct {
	ID                   int64   `json:"id"`
	Name                 string  `json:"name"`
	SKU                  string  `json:"sku"`
	VendorID             *int64  `json:"vendor_id"`
	QtyOnHand            float64 `json:"qty_on_hand"`
	UnitCost             float64 `json:"unit_cost"`
	ReorderLevel         float64 `json:"reorder_level"`
	ManufacturerLifeDays *int    `json:"manufacturer_life_days"`
	Notes                string  `json:"notes"`
	CreatedAt            string  `json:"created_at"`
	UpdatedAt            string  `json:"updated_at"`
}

type WorkRequest struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	AssetID       *int64 `json:"asset_id"`
	LocationID    *int64 `json:"location_id"`
	Priority      string `json:"priority"`
	Status        string `json:"status"`
	RequesterID   *int64 `json:"requester_id"`
	RequesterName string `json:"requester_name"`
	WorkOrderID   *int64 `json:"work_order_id"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
	DecidedAt     string `json:"decided_at"`
	DecidedBy     string `json:"decided_by"`
}

type Meter struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	AssetID   *int64  `json:"asset_id"`
	MeterType string  `json:"meter_type"`
	Unit      string  `json:"unit"`
	Threshold float64 `json:"threshold"`
	LastValue float64 `json:"last_value"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

type MeterReading struct {
	ID         int64   `json:"id"`
	MeterID    int64   `json:"meter_id"`
	Value      float64 `json:"value"`
	Notes      string  `json:"notes"`
	RecordedBy string  `json:"recorded_by"`
	RecordedAt string  `json:"recorded_at"`
}

type Category struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Color     string `json:"color"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type FileRecord struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	Filename     string `json:"filename"`
	OriginalName string `json:"original_name"`
	ContentType  string `json:"content_type"`
	Kind         string `json:"kind"`
	SizeBytes    int64  `json:"size_bytes"`
	Notes        string `json:"notes"`
	UploadedBy   string `json:"uploaded_by"`
	URL          string `json:"url"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

type PartUsage struct {
	ID             int64   `json:"id"`
	PartID         int64   `json:"part_id"`
	WorkOrderID    *int64  `json:"work_order_id"`
	AssetID        *int64  `json:"asset_id"`
	Qty            float64 `json:"qty"`
	InstalledAt    string  `json:"installed_at"`
	RemovedAt      string  `json:"removed_at"`
	ActualLifeDays *int    `json:"actual_life_days"`
	Notes          string  `json:"notes"`
	CreatedAt      string  `json:"created_at"`
}

type CustomFieldDef struct {
	ID        int64  `json:"id"`
	Entity    string `json:"entity"`
	FieldKey  string `json:"field_key"`
	Label     string `json:"label"`
	FieldType string `json:"field_type"`
	Hidden    bool   `json:"hidden"`
	SortOrder int    `json:"sort_order"`
	Category  string `json:"category"`
}

type AuditEntry struct {
	ID         int64  `json:"id"`
	ActorID    *int64 `json:"actor_id"`
	ActorName  string `json:"actor_name"`
	Action     string `json:"action"`
	EntityType string `json:"entity_type"`
	EntityID   string `json:"entity_id"`
	Details    string `json:"details"`
	CreatedAt  string `json:"created_at"`
}

type APIToken struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Prefix     string `json:"token_prefix"`
	Scopes     string `json:"scopes"`
	CreatedAt  string `json:"created_at"`
	LastUsedAt string `json:"last_used_at"`
	Token      string `json:"token,omitempty"`
}

type Analytics struct {
	OpenWorkOrders     int              `json:"open_work_orders"`
	PMCompliancePct    float64          `json:"pm_compliance_pct"`
	AvgMTBFDays        float64          `json:"avg_mtbf_days"`
	PMCount            int              `json:"pm_count"`
	ReactiveCount      int              `json:"reactive_count"`
	PMVsReactiveRatio  string           `json:"pm_vs_reactive_ratio"`
	CostPerAsset       float64          `json:"cost_per_asset"`
	TotalCost          float64          `json:"total_cost"`
	AssetCount         int              `json:"asset_count"`
	TopFailingAssets   []NamedCount     `json:"top_failing_assets"`
	PartBurnRate       []BurnPoint      `json:"part_burn_rate"`
	LifeComparison     []LifeCompare    `json:"life_comparison"`
	DailySeries        []DayPoint       `json:"daily_series"`
	HourlySeries       []HourPoint      `json:"hourly_series"`
}

type DayPoint struct {
	Day        string  `json:"day"`
	WorkOrders int     `json:"work_orders"`
	PM         int     `json:"pm"`
	Reactive   int     `json:"reactive"`
	Cost       float64 `json:"cost"`
	Burn       float64 `json:"burn"`
}

type HourPoint struct {
	Hour       string  `json:"hour"`
	WorkOrders int     `json:"work_orders"`
	PM         int     `json:"pm"`
	Reactive   int     `json:"reactive"`
	Cost       float64 `json:"cost"`
	Burn       float64 `json:"burn"`
}

type SitePhoto struct {
	ID           int64  `json:"id"`
	Filename     string `json:"filename"`
	OriginalName string `json:"original_name"`
	ContentType  string `json:"content_type"`
	Building     string `json:"building"`
	Floor        string `json:"floor"`
	Room         string `json:"room"`
	AssetName    string `json:"asset_name"`
	AssetID      *int64 `json:"asset_id"`
	PinID        string `json:"pin_id"`
	Notes        string `json:"notes"`
	URL          string `json:"url"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

type NamedCount struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type BurnPoint struct {
	Month string  `json:"month"`
	Part  string  `json:"part"`
	Qty   float64 `json:"qty"`
}

type LifeCompare struct {
	Part                 string  `json:"part"`
	ManufacturerLifeDays int     `json:"manufacturer_life_days"`
	AvgActualLifeDays    float64 `json:"avg_actual_life_days"`
	Samples              int     `json:"samples"`
}

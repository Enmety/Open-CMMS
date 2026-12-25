package tmpl

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"open-cmms/internal/models"
	"open-cmms/internal/store"
	"gopkg.in/yaml.v3"
)


type Pack struct {
	Name            string                  `json:"name" yaml:"name"`
	Version         string                  `json:"version" yaml:"version"`
	Locations       []models.Location       `json:"locations" yaml:"locations"`
	Vendors         []models.Vendor         `json:"vendors" yaml:"vendors"`
	Assets          []models.Asset          `json:"assets" yaml:"assets"`
	Parts           []models.Part           `json:"parts" yaml:"parts"`
	PMSchedules     []models.PMSchedule     `json:"pm_schedules" yaml:"pm_schedules"`
	CustomFieldDefs []models.CustomFieldDef `json:"custom_field_defs" yaml:"custom_field_defs"`
	WorkOrders      []models.WorkOrder      `json:"work_orders,omitempty" yaml:"work_orders,omitempty"`
	PreserveNumbers bool                    `json:"-" yaml:"-"`
}

func Export(st *store.Store, includeWorkOrders bool) (Pack, error) {
	locs, err := st.ListLocations()
	if err != nil {
		return Pack{}, err
	}
	vendors, err := st.ListVendors()
	if err != nil {
		return Pack{}, err
	}
	assets, err := st.ListAssets()
	if err != nil {
		return Pack{}, err
	}
	parts, err := st.ListParts()
	if err != nil {
		return Pack{}, err
	}
	pms, err := st.ListPMSchedules()
	if err != nil {
		return Pack{}, err
	}
	defs, err := st.ListCustomFieldDefs("")
	if err != nil {
		return Pack{}, err
	}
	pack := Pack{
		Name:            st.Setting("org_name", "Sample Facility"),
		Version:         "1.2.1",
		Locations:       SortLocations(locs),
		Vendors:         vendors,
		Assets:          assets,
		Parts:           parts,
		PMSchedules:     pms,
		CustomFieldDefs: defs,
	}
	if includeWorkOrders {
		wos, err := st.ListWorkOrders()
		if err != nil {
			return Pack{}, err
		}
		pack.WorkOrders = wos
	}
	return pack, nil
}

func Parse(raw []byte) (Pack, error) {
	var p Pack
	if err := json.Unmarshal(raw, &p); err == nil && (p.Name != "" || len(p.Locations) > 0 || len(p.Assets) > 0) {
		return p, nil
	}
	if err := yaml.Unmarshal(raw, &p); err != nil {
		return Pack{}, fmt.Errorf("template must be JSON or YAML: %w", err)
	}
	return p, nil
}

func Import(st *store.Store, p Pack) error {
	return st.WithTx(func(tx *store.Store) error {
		return importPack(tx, p)
	})
}

func importPack(st *store.Store, p Pack) error {
	if p.Name != "" {
		if err := st.SetSetting("org_name", p.Name); err != nil {
			return err
		}
	}
	p.Locations = SortLocations(p.Locations)
	locIDs := map[int64]int64{}
	inPack := map[int64]bool{}
	for _, loc := range p.Locations {
		if loc.ID != 0 {
			inPack[loc.ID] = true
		}
	}
	for _, loc := range p.Locations {
		old := loc.ID
		if strings.TrimSpace(loc.Name) == "" {
			return fmt.Errorf("location name required")
		}
		if loc.ParentID != nil && inPack[*loc.ParentID] {
			mapped, ok := locIDs[*loc.ParentID]
			if !ok {
				return fmt.Errorf("location %q references a parent that is not imported yet", loc.Name)
			}
			loc.ParentID = &mapped
		}
		created, err := st.CreateLocation(loc)
		if err != nil {
			return err
		}
		if old != 0 {
			locIDs[old] = created.ID
		}
	}
	vendorIDs := map[int64]int64{}
	for _, v := range p.Vendors {
		old := v.ID
		created, err := st.CreateVendor(v)
		if err != nil {
			return err
		}
		if old != 0 {
			vendorIDs[old] = created.ID
		}
	}
	assetIDs := map[int64]int64{}
	packAssets := map[int64]bool{}
	for _, a := range p.Assets {
		if a.ID != 0 {
			packAssets[a.ID] = true
		}
	}
	pending := append([]models.Asset{}, p.Assets...)
	for pass := 0; pass < 8 && len(pending) > 0; pass++ {
		next := pending[:0]
		for _, a := range pending {
			if a.ParentAssetID != nil && packAssets[*a.ParentAssetID] {
				mapped, ok := assetIDs[*a.ParentAssetID]
				if !ok {
					next = append(next, a)
					continue
				}
				a.ParentAssetID = &mapped
			} else if a.ParentAssetID != nil {
				return fmt.Errorf("asset %q references a parent that is not in the pack", a.Name)
			}
			if a.LocationID != nil {
				if mapped, ok := locIDs[*a.LocationID]; ok {
					a.LocationID = &mapped
				}
			}
			old := a.ID
			created, err := st.CreateAsset(a)
			if err != nil {
				return err
			}
			if old != 0 {
				assetIDs[old] = created.ID
			}
		}
		if len(next) == len(pending) {
			return fmt.Errorf("could not resolve asset parents")
		}
		pending = next
	}
	for _, part := range p.Parts {
		if part.VendorID != nil {
			if mapped, ok := vendorIDs[*part.VendorID]; ok {
				part.VendorID = &mapped
			}
		}
		if _, err := st.CreatePart(part); err != nil {
			return err
		}
	}
	for _, pm := range p.PMSchedules {
		if pm.AssetID != nil {
			if mapped, ok := assetIDs[*pm.AssetID]; ok {
				pm.AssetID = &mapped
			}
		}
		if pm.LocationID != nil {
			if mapped, ok := locIDs[*pm.LocationID]; ok {
				pm.LocationID = &mapped
			}
		}
		if _, err := st.CreatePM(pm); err != nil {
			return err
		}
	}
	orders := append([]models.WorkOrder{}, p.WorkOrders...)
	if p.PreserveNumbers {
		sort.SliceStable(orders, func(i, j int) bool {
			if orders[i].CreatedAt != orders[j].CreatedAt {
				return orders[i].CreatedAt < orders[j].CreatedAt
			}
			return orders[i].ID < orders[j].ID
		})
	}
	for _, wo := range orders {
		if wo.AssetID != nil {
			if mapped, ok := assetIDs[*wo.AssetID]; ok {
				wo.AssetID = &mapped
			}
		}
		if wo.LocationID != nil {
			if mapped, ok := locIDs[*wo.LocationID]; ok {
				wo.LocationID = &mapped
			}
		}
		if !p.PreserveNumbers {
			wo.Number = ""
		}
		if _, err := st.CreateWorkOrder(wo); err != nil {
			return err
		}
	}
	existing, err := st.ListCustomFieldDefs("")
	if err != nil {
		return err
	}
	have := map[string]bool{}
	for _, d := range existing {
		have[d.Entity+"/"+d.FieldKey] = true
	}
	for _, d := range p.CustomFieldDefs {
		if d.FieldKey == "" {
			d.FieldKey = d.Label
		}
		if have[d.Entity+"/"+d.FieldKey] {
			continue
		}
		if _, err := st.CreateCustomFieldDef(d); err != nil {
			return err
		}
	}
	return nil
}

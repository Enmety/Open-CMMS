package store

import (
	"fmt"

	"open-cmms/internal/models"
)

func (s *Store) DeleteWorkOrder(id int64) error {
	if _, err := s.db().Exec(`UPDATE part_usages SET work_order_id=NULL WHERE work_order_id=?`, id); err != nil {
		return err
	}
	_, err := s.db().Exec(`DELETE FROM work_orders WHERE id=?`, id)
	return err
}

func (s *Store) DeletePart(id int64) error {
	if _, err := s.db().Exec(`DELETE FROM part_usages WHERE part_id=?`, id); err != nil {
		return err
	}
	_, err := s.db().Exec(`DELETE FROM parts WHERE id=?`, id)
	return err
}

func (s *Store) DeletePM(id int64) error {
	if _, err := s.db().Exec(`UPDATE work_orders SET pm_schedule_id=NULL WHERE pm_schedule_id=?`, id); err != nil {
		return err
	}
	_, err := s.db().Exec(`DELETE FROM pm_schedules WHERE id=?`, id)
	return err
}

func (s *Store) DeleteAssetCascade(id int64) error {
	rows, err := s.db().Query(`SELECT id FROM assets WHERE parent_asset_id=?`, id)
	if err != nil {
		return err
	}
	var kids []int64
	for rows.Next() {
		var kid int64
		if err := rows.Scan(&kid); err != nil {
			_ = rows.Close()
			return err
		}
		kids = append(kids, kid)
	}
	_ = rows.Close()
	for _, kid := range kids {
		if err := s.DeleteAssetCascade(kid); err != nil {
			return err
		}
	}
	if _, err := s.db().Exec(`UPDATE work_orders SET asset_id=NULL WHERE asset_id=?`, id); err != nil {
		return err
	}
	if _, err := s.db().Exec(`UPDATE pm_schedules SET asset_id=NULL WHERE asset_id=?`, id); err != nil {
		return err
	}
	if _, err := s.db().Exec(`UPDATE part_usages SET asset_id=NULL WHERE asset_id=?`, id); err != nil {
		return err
	}
	if _, err := s.db().Exec(`UPDATE site_photos SET asset_id=NULL WHERE asset_id=?`, id); err != nil {
		return err
	}
	_, err = s.db().Exec(`DELETE FROM assets WHERE id=?`, id)
	return err
}

func (s *Store) DeleteLocationCascade(id int64) error {
	rows, err := s.db().Query(`SELECT id FROM locations WHERE parent_id=?`, id)
	if err != nil {
		return err
	}
	var kids []int64
	for rows.Next() {
		var kid int64
		if err := rows.Scan(&kid); err != nil {
			_ = rows.Close()
			return err
		}
		kids = append(kids, kid)
	}
	_ = rows.Close()
	for _, kid := range kids {
		if err := s.DeleteLocationCascade(kid); err != nil {
			return err
		}
	}
	assetRows, err := s.db().Query(`SELECT id FROM assets WHERE location_id=?`, id)
	if err != nil {
		return err
	}
	var assets []int64
	for assetRows.Next() {
		var aid int64
		if err := assetRows.Scan(&aid); err != nil {
			_ = assetRows.Close()
			return err
		}
		assets = append(assets, aid)
	}
	_ = assetRows.Close()
	for _, aid := range assets {
		if err := s.DeleteAssetCascade(aid); err != nil {
			return err
		}
	}
	if _, err := s.db().Exec(`UPDATE work_orders SET location_id=NULL WHERE location_id=?`, id); err != nil {
		return err
	}
	if _, err := s.db().Exec(`UPDATE pm_schedules SET location_id=NULL WHERE location_id=?`, id); err != nil {
		return err
	}
	_, err = s.db().Exec(`DELETE FROM locations WHERE id=?`, id)
	return err
}

func (s *Store) WipeWorkspace(facilityName string) error {
	run := func(st *Store) error {
		stmts := []string{
			`DELETE FROM part_usages`,
			`DELETE FROM work_orders`,
			`DELETE FROM pm_schedules`,
			`DELETE FROM site_photos`,
			`DELETE FROM assets`,
			`DELETE FROM locations`,
			`DELETE FROM parts`,
			`DELETE FROM vendors`,
		}
		for _, q := range stmts {
			if _, err := st.db().Exec(q); err != nil {
				return fmt.Errorf("wipe %s: %w", q, err)
			}
		}
		if facilityName == "" {
			facilityName = "My Facility"
		}
		if err := st.SetSetting("org_name", facilityName); err != nil {
			return err
		}
		if err := st.SetSetting("campus_map", ""); err != nil {
			return err
		}
		if err := st.SetSetting("sample_cleared", "1"); err != nil {
			return err
		}
		if err := st.SetSetting("v11_seeded", "1"); err != nil {
			return err
		}
		if err := st.SetSetting("wizard_completed", "1"); err != nil {
			return err
		}
		return st.EnsureGenericAssetFields()
	}
	return s.WithTx(run)
}

func (s *Store) EnsureGenericAssetFields() error {
	defs, err := s.ListCustomFieldDefs("asset")
	if err != nil {
		return err
	}
	have := map[string]bool{}
	for _, d := range defs {
		have[d.FieldKey] = true
		if d.FieldKey == "assigned_role" || d.FieldKey == "os" || d.FieldKey == "battery_installed" {
			d.Category = "it"
			_ = s.UpdateCustomFieldDef(d)
		}
	}
	generic := []struct {
		key, label, category string
		order                int
	}{
		{"manufacturer", "Manufacturer", "equipment", 10},
		{"model", "Model", "equipment", 11},
		{"voltage_fuel", "Voltage / Fuel", "equipment", 12},
		{"install_date", "Install Date", "equipment", 13},
		{"warranty_ends", "Warranty", "all", 14},
	}
	for _, g := range generic {
		if have[g.key] {
			continue
		}
		if _, err := s.CreateCustomFieldDef(models.CustomFieldDef{
			Entity: "asset", FieldKey: g.key, Label: g.label, FieldType: "text", Category: g.category, SortOrder: g.order,
		}); err != nil {
			return err
		}
	}
	return nil
}

package httpapi

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"

	"open-cmms/internal/models"
)

func writeCSV(w http.ResponseWriter, filename string, header []string, rows [][]string) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	cw := csv.NewWriter(w)
	_ = cw.Write(header)
	for _, row := range rows {
		_ = cw.Write(row)
	}
	cw.Flush()
}

func assetsCSV(assets []models.Asset) [][]string {
	rows := make([][]string, 0, len(assets))
	for _, a := range assets {
		rows = append(rows, []string{
			strconv.FormatInt(a.ID, 10), a.Name, a.Kind, ptrStr(a.ParentAssetID), ptrStr(a.LocationID),
			a.Status, a.MAC, a.IP, a.Serial, a.LicenseInfo, a.Notes,
		})
	}
	return rows
}

func workOrdersCSV(orders []models.WorkOrder) [][]string {
	rows := make([][]string, 0, len(orders))
	for _, w := range orders {
		rows = append(rows, []string{
			w.Number, w.Title, w.Status, w.Priority, ptrStr(w.AssetID), ptrStr(w.LocationID),
			fmt.Sprintf("%v", w.IsPM), fmt.Sprintf("%.2f", w.LaborHours), fmt.Sprintf("%.2f", w.Cost), w.CreatedAt,
		})
	}
	return rows
}

func partsCSV(parts []models.Part) [][]string {
	rows := make([][]string, 0, len(parts))
	for _, p := range parts {
		life := ""
		if p.ManufacturerLifeDays != nil {
			life = strconv.Itoa(*p.ManufacturerLifeDays)
		}
		rows = append(rows, []string{
			strconv.FormatInt(p.ID, 10), p.Name, p.SKU, ptrStr(p.VendorID),
			fmt.Sprintf("%.2f", p.QtyOnHand), fmt.Sprintf("%.2f", p.UnitCost), life,
		})
	}
	return rows
}

func ptrStr(p *int64) string {
	if p == nil {
		return ""
	}
	return strconv.FormatInt(*p, 10)
}

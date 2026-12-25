package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"open-cmms/internal/models"
	"open-cmms/internal/printtpl"
)

func (s *Server) loadPrintPack() printtpl.Pack {
	raw := s.Store.Setting("print_template", "")
	org := s.Store.Setting("org_name", "Facility")
	if raw == "" {
		return printtpl.Default(org)
	}
	p, err := printtpl.Parse([]byte(raw))
	if err != nil {
		return printtpl.Default(org)
	}
	if strings.TrimSpace(p.CompanyName) == "" {
		p.CompanyName = org
	}
	return p
}

func (s *Server) savePrintPack(p printtpl.Pack) error {
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return s.Store.SetSetting("print_template", string(raw))
}

func (s *Server) getPrintTemplate(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	writeJSON(w, 200, s.loadPrintPack())
}

func (s *Server) putPrintTemplate(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireAdmin(w, cu) {
		return
	}
	var in printtpl.Pack
	if err := readJSON(r, &in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "invalid json"})
		return
	}
	p, err := printtpl.Normalize(in)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if err := s.savePrintPack(p); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "update", "print_template", 0, p.Name)
	writeJSON(w, 200, p)
}

func (s *Server) exportPrintTemplate(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	p := s.loadPrintPack()
	raw, _ := json.MarshalIndent(p, "", "  ")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="print-template-pack.json"`)
	_, _ = w.Write(raw)
}

func (s *Server) printTemplateSchema(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	raw, _ := json.MarshalIndent(printtpl.Sample(), "", "  ")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", `attachment; filename="print-template-schema.json"`)
	_, _ = w.Write(raw)
}

func (s *Server) importPrintTemplate(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	if !s.requireAdmin(w, cu) {
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "read"})
		return
	}
	p, err := printtpl.Parse(raw)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if err := s.savePrintPack(p); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	s.audit(cu, "import", "print_template", 0, p.Name)
	writeJSON(w, 200, p)
}

func (s *Server) printWorkOrder(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	wo, err := s.Store.WorkOrderByID(pathID(r))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "work order not found"})
		return
	}
	locs, _ := s.Store.ListLocations()
	assets, _ := s.Store.ListAssets()
	building, room := placeNames(locs, wo.LocationID)
	assetName, model, voltage := "", "", ""
	if wo.AssetID != nil {
		for _, a := range assets {
			if a.ID == *wo.AssetID {
				assetName = a.Name
				if a.CustomFields != nil {
					model, _ = a.CustomFields["model"].(string)
					voltage, _ = a.CustomFields["voltage_fuel"].(string)
				}
				if wo.LocationID == nil {
					building, room = placeNames(locs, a.LocationID)
				}
			}
		}
	}
	checklist := wo.InspectionNotes
	html := printtpl.RenderWorkOrder(printtpl.WorkOrderSheet{
		Pack: s.loadPrintPack(), Number: wo.Number, Title: wo.Title, Status: wo.Status, Priority: wo.Priority,
		Building: building, Room: room, Asset: assetName, Model: model, Voltage: voltage,
		Description: wo.Description, Checklist: checklist, PartsNotes: wo.InspectionNotes,
		Printed: time.Now().UTC().Format("2006-01-02"),
	})
	writeHTML(w, html)
}

func (s *Server) printKPIs(w http.ResponseWriter, r *http.Request, cu ctxUser) {
	label, since := rangeWindow(r.URL.Query().Get("range"), time.Now().UTC())
	wos, _ := s.Store.ListWorkOrders()
	pms, _ := s.Store.ListPMSchedules()
	assets, _ := s.Store.ListAssets()
	locs, _ := s.Store.ListLocations()
	names := map[int64]string{}
	for _, a := range assets {
		names[a.ID] = a.Name
	}
	today := time.Now().UTC().Format("2006-01-02")
	openN, closedN := 0, 0
	byPriority := map[string]int{}
	byBuilding := map[string]int{}
	var openRows []printtpl.OrderRow
	for _, wo := range wos {
		if !inRange(wo.CreatedAt, since) {
			continue
		}
		building, _ := placeNames(locs, wo.LocationID)
		if wo.Status == "done" || wo.Status == "cancelled" {
			if wo.Status == "done" {
				closedN++
			}
		} else {
			openN++
			openRows = append(openRows, printtpl.OrderRow{Number: wo.Number, Title: wo.Title, Priority: wo.Priority, Building: building, Status: wo.Status})
		}
		byPriority[orLabel(wo.Priority, "normal")]++
		byBuilding[orLabel(building, "Unassigned")]++
	}
	overdue := 0
	var schedules []printtpl.PMRow
	for _, pm := range pms {
		state := "upcoming"
		if pm.NextDue != "" && pm.NextDue < today {
			state = "overdue"
			overdue++
		}
		asset := ""
		if pm.AssetID != nil {
			asset = names[*pm.AssetID]
		}
		schedules = append(schedules, printtpl.PMRow{Name: pm.Name, Asset: asset, NextDue: pm.NextDue, Interval: pm.IntervalDays, State: state})
	}
	total := openN + closedN
	completion := "0%"
	if total > 0 {
		completion = fmtPercent(closedN, total)
	}
	html := printtpl.RenderKPI(printtpl.KPISheet{
		Pack: s.loadPrintPack(), ReportDate: today, RangeLabel: label,
		Open: openN, Closed: closedN, OverduePMs: overdue, Assets: len(assets), Completion: completion,
		ByBuilding: countList(byBuilding), ByPriority: countList(byPriority),
		OpenOrders: openRows, Schedules: schedules,
	})
	writeHTML(w, html)
}

func writeHTML(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(body))
}

func rangeWindow(code string, now time.Time) (string, time.Time) {
	switch code {
	case "1D":
		return "1D", now.Add(-24 * time.Hour)
	case "1W":
		return "1W", now.AddDate(0, 0, -7)
	case "3M":
		return "3M", now.AddDate(0, 0, -90)
	case "1Y":
		return "1Y", now.AddDate(-1, 0, 0)
	case "All":
		return "All", time.Time{}
	default:
		return "1M", now.AddDate(0, 0, -30)
	}
}

func inRange(created string, since time.Time) bool {
	if since.IsZero() {
		return true
	}
	t, err := time.Parse(time.RFC3339, created)
	if err != nil {
		if len(created) >= 10 {
			t, err = time.Parse("2006-01-02", created[:10])
		}
		if err != nil {
			return false
		}
	}
	return !t.Before(since)
}

func placeNames(locs []models.Location, id *int64) (building, room string) {
	if id == nil {
		return "", ""
	}
	byID := map[int64]models.Location{}
	for _, loc := range locs {
		byID[loc.ID] = loc
	}
	cur, ok := byID[*id]
	if !ok {
		return "", ""
	}
	if cur.ParentID == nil {
		return cur.Name, ""
	}
	room = cur.Name
	for cur.ParentID != nil {
		parent, ok := byID[*cur.ParentID]
		if !ok {
			break
		}
		cur = parent
	}
	return cur.Name, room
}

func countList(m map[string]int) []printtpl.Count {
	out := make([]printtpl.Count, 0, len(m))
	for name, n := range m {
		out = append(out, printtpl.Count{Name: name, Count: n})
	}
	return out
}

func orLabel(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

func fmtPercent(part, total int) string {
	pct := (100 * part) / total
	return strconv.Itoa(pct) + "%"
}

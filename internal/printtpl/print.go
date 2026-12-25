package printtpl

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"
)

type Pack struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Tier         string `json:"tier"`
	CompanyName  string `json:"companyName"`
	Tagline      string `json:"tagline"`
	Address      string `json:"address"`
	ContactLine  string `json:"contactLine"`
	LogoDataURL  string `json:"logoDataUrl"`
	AccentColor  string `json:"accentColor"`
	BorderStyle  string `json:"borderStyle"`
	HeaderAlign  string `json:"headerAlign"`
	FooterText   string `json:"footerText"`
	ShowSignoff  bool   `json:"showSignoff"`
	ShowPartsBox bool   `json:"showPartsBox"`
}

func Default(company string) Pack {
	if strings.TrimSpace(company) == "" {
		company = "Facility"
	}
	return Pack{
		ID: "baseline", Name: "Baseline (Free)", Tier: "baseline",
		CompanyName: company, Tagline: "Maintenance printout",
		AccentColor: "#1f4e79", BorderStyle: "clean", HeaderAlign: "left",
		FooterText: "Open-CMMS Baseline (Free)", ShowSignoff: true, ShowPartsBox: true,
	}
}

func Sample() Pack {
	p := Default("Sample Facility")
	p.Address = "100 Shop Lane"
	p.ContactLine = "maintenance@example.test"
	p.Tagline = "Baseline letterhead"
	return p
}

func Normalize(p Pack) (Pack, error) {
	if strings.TrimSpace(p.ID) == "" {
		p.ID = "baseline"
	}
	if strings.TrimSpace(p.Name) == "" {
		p.Name = "Baseline (Free)"
	}
	switch p.Tier {
	case "", "baseline":
		p.Tier = "baseline"
	case "branded":
	default:
		return p, fmt.Errorf("tier must be baseline or branded")
	}
	switch p.BorderStyle {
	case "", "clean":
		p.BorderStyle = "clean"
	case "double-rule", "gold-trim":
	default:
		return p, fmt.Errorf("borderStyle must be one of: clean, double-rule, gold-trim")
	}
	switch p.HeaderAlign {
	case "", "left":
		p.HeaderAlign = "left"
	case "center":
	default:
		return p, fmt.Errorf("headerAlign must be left or center")
	}
	if p.AccentColor == "" {
		p.AccentColor = "#1f4e79"
	}
	if p.FooterText == "" && p.Tier == "baseline" {
		p.FooterText = "Open-CMMS Baseline (Free)"
	}
	if p.LogoDataURL != "" && !strings.HasPrefix(p.LogoDataURL, "data:image/") {
		return p, fmt.Errorf("logoDataUrl must be an image data URL")
	}
	return p, nil
}

func Parse(raw []byte) (Pack, error) {
	var p Pack
	if err := json.Unmarshal(raw, &p); err != nil {
		return p, fmt.Errorf("print template pack must be JSON")
	}
	return Normalize(p)
}

type WorkOrderSheet struct {
	Pack        Pack
	Number      string
	Title       string
	Status      string
	Priority    string
	Building    string
	Room        string
	Asset       string
	Model       string
	Voltage     string
	Description string
	Checklist   string
	PartsNotes  string
	Printed     string
}

type Count struct {
	Name  string
	Count int
}

type OrderRow struct {
	Number   string
	Title    string
	Priority string
	Building string
	Status   string
}

type PMRow struct {
	Name     string
	Asset    string
	NextDue  string
	Interval int
	State    string
}

type KPISheet struct {
	Pack         Pack
	ReportDate   string
	RangeLabel   string
	Open         int
	Closed       int
	OverduePMs   int
	Assets       int
	Completion   string
	ByBuilding   []Count
	ByPriority   []Count
	OpenOrders   []OrderRow
	Schedules    []PMRow
}

func RenderWorkOrder(s WorkOrderSheet) string {
	var b strings.Builder
	writeHead(&b, s.Pack, "Work Order "+s.Number)
	b.WriteString(`<h1>Work Order</h1>`)
	writeMeta(&b, [][2]string{
		{"WO #", s.Number}, {"Title", s.Title}, {"Status", s.Status}, {"Priority", s.Priority},
		{"Building", s.Building}, {"Room", s.Room}, {"Asset", s.Asset},
		{"Model", s.Model}, {"Voltage / Fuel", s.Voltage}, {"Printed", s.Printed},
	})
	b.WriteString(`<h2>Description</h2><p class="box">` + esc(orDash(s.Description)) + `</p>`)
	b.WriteString(`<h2>Checklist / Steps</h2><p class="box">` + esc(orDash(s.Checklist)) + `</p>`)
	if s.Pack.ShowPartsBox {
		b.WriteString(`<h2>Parts and Labor Notes</h2><div class="notes">` + esc(orDash(s.PartsNotes)) + `</div>`)
	}
	if s.Pack.ShowSignoff {
		b.WriteString(`<div class="sign"><div><span>Technician</span><i></i></div><div><span>Supervisor</span><i></i></div></div>`)
	}
	writeFoot(&b, s.Pack)
	return b.String()
}

func RenderKPI(s KPISheet) string {
	var b strings.Builder
	writeHead(&b, s.Pack, "KPI Summary")
	b.WriteString(`<h1>KPI Summary</h1>`)
	writeMeta(&b, [][2]string{{"Report Date", s.ReportDate}, {"Time Range", s.RangeLabel}})
	b.WriteString(`<table class="kpis"><tr>`)
	for _, cell := range [][2]string{
		{"Open Work Orders", fmt.Sprint(s.Open)},
		{"Closed Work Orders", fmt.Sprint(s.Closed)},
		{"Overdue PMs", fmt.Sprint(s.OverduePMs)},
		{"Total Assets", fmt.Sprint(s.Assets)},
		{"Completion Rate", s.Completion},
	} {
		b.WriteString(`<td><div class="k">` + esc(cell[0]) + `</div><div class="v">` + esc(cell[1]) + `</div></td>`)
	}
	b.WriteString(`</tr></table>`)
	b.WriteString(`<h2>By Building</h2>`)
	writeCounts(&b, s.ByBuilding)
	b.WriteString(`<h2>By Priority</h2>`)
	writeCounts(&b, s.ByPriority)
	b.WriteString(`<h2>Open Work Orders</h2><table><thead><tr><th>Number</th><th>Title</th><th>Priority</th><th>Building</th><th>Status</th></tr></thead><tbody>`)
	if len(s.OpenOrders) == 0 {
		b.WriteString(`<tr><td colspan="5">None</td></tr>`)
	}
	for _, row := range s.OpenOrders {
		b.WriteString(`<tr><td>` + esc(row.Number) + `</td><td>` + esc(row.Title) + `</td><td>` + esc(row.Priority) + `</td><td>` + esc(row.Building) + `</td><td>` + esc(row.Status) + `</td></tr>`)
	}
	b.WriteString(`</tbody></table><h2>Upcoming and Overdue PM Schedules</h2><table><thead><tr><th>PM</th><th>Asset</th><th>Next Due</th><th>Interval</th><th>State</th></tr></thead><tbody>`)
	if len(s.Schedules) == 0 {
		b.WriteString(`<tr><td colspan="5">None</td></tr>`)
	}
	for _, row := range s.Schedules {
		b.WriteString(`<tr><td>` + esc(row.Name) + `</td><td>` + esc(row.Asset) + `</td><td class="nowrap">` + esc(row.NextDue) + `</td><td>` + fmt.Sprint(row.Interval) + ` d</td><td>` + esc(row.State) + `</td></tr>`)
	}
	b.WriteString(`</tbody></table>`)
	writeFoot(&b, s.Pack)
	return b.String()
}

func writeHead(b *strings.Builder, p Pack, title string) {
	align := "left"
	if p.HeaderAlign == "center" {
		align = "center"
	}
	rule := "clean"
	switch p.BorderStyle {
	case "double-rule", "gold-trim":
		rule = p.BorderStyle
	}
	b.WriteString(`<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>` + esc(title) + `</title><style>
@page { size: letter; margin: 0.6in; }
body { margin: 0; color: #111; background: #fff; font: 12pt Georgia, "Times New Roman", serif; }
.sheet { max-width: 7.5in; margin: 0 auto; padding: 0.4in; }
header { text-align: ` + align + `; border-bottom: 2px solid #111; padding-bottom: 8px; margin-bottom: 14px; }
header.double-rule { border-bottom: 4px double #111; }
header.gold-trim { border-bottom: 6px double #5c4a1f; }
h1 { font-size: 18pt; margin: 12px 0 8px; letter-spacing: 0.02em; }
h2 { font-size: 12pt; margin: 16px 0 6px; text-transform: uppercase; letter-spacing: 0.04em; }
.tag { color: #222; font-size: 10pt; }
.logo { max-height: 48px; max-width: 180px; }
table { width: 100%; border-collapse: collapse; margin-top: 6px; }
th, td { border: 1px solid #222; padding: 4px 6px; text-align: left; vertical-align: top; }
th, .k, .meta th { white-space: nowrap; }
.meta td { border: 0; border-bottom: 1px solid #bbb; width: 25%; }
.kpis td { width: 20%; }
.k { font-size: 8pt; text-transform: uppercase; }
.v { font-size: 14pt; font-weight: 700; }
.box, .notes { border: 1px solid #222; min-height: 72px; padding: 8px; white-space: pre-wrap; }
.notes { min-height: 110px; }
.sign { display: grid; grid-template-columns: 1fr 1fr; gap: 28px; margin-top: 28px; }
.sign span { display: block; font-size: 10pt; margin-bottom: 28px; }
.sign i { display: block; border-bottom: 1px solid #111; }
footer { margin-top: 22px; border-top: 1px solid #111; padding-top: 6px; font-size: 9pt; }
.toolbar { margin: 0 0 12px; }
.nowrap { white-space: nowrap; }
@media print { .toolbar { display: none; } .sheet { padding: 0; } }
</style></head><body><div class="sheet"><div class="toolbar"><button id="print-btn" type="button">Print</button></div>`)
	b.WriteString(`<header class="` + rule + `">`)
	if strings.HasPrefix(p.LogoDataURL, "data:image/") {
		b.WriteString(`<div><img class="logo" alt="" src="` + html.EscapeString(p.LogoDataURL) + `"></div>`)
	}
	b.WriteString(`<strong>` + esc(p.CompanyName) + `</strong>`)
	if p.Tagline != "" {
		b.WriteString(`<div class="tag">` + esc(p.Tagline) + `</div>`)
	}
	if p.Address != "" {
		b.WriteString(`<div class="tag">` + esc(p.Address) + `</div>`)
	}
	if p.ContactLine != "" {
		b.WriteString(`<div class="tag">` + esc(p.ContactLine) + `</div>`)
	}
	b.WriteString(`</header>`)
}

func writeFoot(b *strings.Builder, p Pack) {
	b.WriteString(`<footer>` + esc(p.FooterText) + `</footer></div>`)
	b.WriteString(`<script src="/static/print.js"></script>`)
	b.WriteString(`</body></html>`)
}

func writeMeta(b *strings.Builder, rows [][2]string) {
	b.WriteString(`<table class="meta">`)
	for i := 0; i < len(rows); i += 2 {
		b.WriteString(`<tr><th>` + esc(rows[i][0]) + `</th><td>` + esc(orDash(rows[i][1])) + `</td>`)
		if i+1 < len(rows) {
			b.WriteString(`<th>` + esc(rows[i+1][0]) + `</th><td>` + esc(orDash(rows[i+1][1])) + `</td>`)
		}
		b.WriteString(`</tr>`)
	}
	b.WriteString(`</table>`)
}

func writeCounts(b *strings.Builder, rows []Count) {
	b.WriteString(`<table><thead><tr><th>Name</th><th>Count</th></tr></thead><tbody>`)
	if len(rows) == 0 {
		b.WriteString(`<tr><td colspan="2">None</td></tr>`)
	}
	for _, row := range rows {
		b.WriteString(`<tr><td>` + esc(row.Name) + `</td><td>` + fmt.Sprint(row.Count) + `</td></tr>`)
	}
	b.WriteString(`</tbody></table>`)
}

func esc(s string) string { return html.EscapeString(s) }

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

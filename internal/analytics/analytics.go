package analytics

import (
	"fmt"
	"math"
	"sort"
	"time"

	"open-cmms/internal/models"
	"open-cmms/internal/store"
)

func Compute(st *store.Store) (models.Analytics, error) {
	wos, err := st.ListWorkOrders()
	if err != nil {
		return models.Analytics{}, err
	}
	assets, err := st.ListAssets()
	if err != nil {
		return models.Analytics{}, err
	}
	pms, err := st.ListPMSchedules()
	if err != nil {
		return models.Analytics{}, err
	}
	parts, err := st.ListParts()
	if err != nil {
		return models.Analytics{}, err
	}
	usages, err := st.ListPartUsages()
	if err != nil {
		return models.Analytics{}, err
	}
	return FromData(wos, assets, pms, parts, usages, time.Now().UTC()), nil
}

func FromData(wos []models.WorkOrder, assets []models.Asset, pms []models.PMSchedule, parts []models.Part, usages []models.PartUsage, now time.Time) models.Analytics {
	assetName := map[int64]string{}
	for _, a := range assets {
		assetName[a.ID] = a.Name
	}
	partByID := map[int64]models.Part{}
	for _, p := range parts {
		partByID[p.ID] = p
	}

	open := 0
	pmCount := 0
	reactive := 0
	totalCost := 0.0
	failCounts := map[int64]int{}
	failTimes := map[int64][]time.Time{}

	for _, w := range wos {
		if w.Status != "done" && w.Status != "cancelled" {
			open++
		}
		if w.IsPM {
			pmCount++
		} else {
			reactive++
			if w.AssetID != nil {
				failCounts[*w.AssetID]++
				if t, err := parseTime(w.CreatedAt); err == nil {
					failTimes[*w.AssetID] = append(failTimes[*w.AssetID], t)
				}
			}
		}
		totalCost += w.Cost
	}

	compliance := pmCompliance(pms, wos, now)
	mtbf := avgMTBF(failTimes)
	ratio := "0 : 0"
	if pmCount+reactive > 0 {
		ratio = fmt.Sprintf("%d : %d", pmCount, reactive)
	}
	costPer := 0.0
	if len(assets) > 0 {
		costPer = round2(totalCost / float64(len(assets)))
	}

	top := make([]models.NamedCount, 0, len(failCounts))
	for id, n := range failCounts {
		top = append(top, models.NamedCount{ID: id, Name: assetName[id], Count: n})
	}
	sort.Slice(top, func(i, j int) bool {
		if top[i].Count == top[j].Count {
			return top[i].Name < top[j].Name
		}
		return top[i].Count > top[j].Count
	})
	if len(top) > 8 {
		top = top[:8]
	}

	burnMap := map[string]float64{}
	lifeSum := map[int64]float64{}
	lifeN := map[int64]int{}
	for _, u := range usages {
		month := monthKey(u.CreatedAt)
		if u.InstalledAt != "" {
			month = monthKey(u.InstalledAt)
		}
		name := partByID[u.PartID].Name
		if name == "" {
			name = fmt.Sprintf("part-%d", u.PartID)
		}
		burnMap[month+"|"+name] += u.Qty
		if u.ActualLifeDays != nil {
			lifeSum[u.PartID] += float64(*u.ActualLifeDays)
			lifeN[u.PartID]++
		}
	}
	burn := make([]models.BurnPoint, 0, len(burnMap))
	for k, qty := range burnMap {
		month, part := splitBurn(k)
		burn = append(burn, models.BurnPoint{Month: month, Part: part, Qty: qty})
	}
	sort.Slice(burn, func(i, j int) bool {
		if burn[i].Month == burn[j].Month {
			return burn[i].Part < burn[j].Part
		}
		return burn[i].Month < burn[j].Month
	})

	life := []models.LifeCompare{}
	for _, p := range parts {
		if p.ManufacturerLifeDays == nil || lifeN[p.ID] == 0 {
			continue
		}
		life = append(life, models.LifeCompare{
			Part:                 p.Name,
			ManufacturerLifeDays: *p.ManufacturerLifeDays,
			AvgActualLifeDays:    round2(lifeSum[p.ID] / float64(lifeN[p.ID])),
			Samples:              lifeN[p.ID],
		})
	}

	return models.Analytics{
		OpenWorkOrders:    open,
		PMCompliancePct:   compliance,
		AvgMTBFDays:       mtbf,
		PMCount:           pmCount,
		ReactiveCount:     reactive,
		PMVsReactiveRatio: ratio,
		CostPerAsset:      costPer,
		TotalCost:         round2(totalCost),
		AssetCount:        len(assets),
		TopFailingAssets:  top,
		PartBurnRate:      burn,
		LifeComparison:    life,
		DailySeries:       dailySeries(wos, usages, now),
		HourlySeries:      hourlySeries(wos, usages, now),
	}
}

func hourlySeries(wos []models.WorkOrder, usages []models.PartUsage, now time.Time) []models.HourPoint {
	out := make([]models.HourPoint, 24)
	for h := 0; h < 24; h++ {
		out[h] = models.HourPoint{Hour: fmt.Sprintf("%02d:00", h)}
	}
	today := now.Format("2006-01-02")
	for _, w := range wos {
		if dayKey(w.CreatedAt) != today {
			continue
		}
		h := hourOf(w.CreatedAt)
		out[h].WorkOrders++
		if w.IsPM {
			out[h].PM++
		} else {
			out[h].Reactive++
		}
		out[h].Cost += w.Cost
	}
	for _, u := range usages {
		key := dayKey(u.CreatedAt)
		stamp := u.CreatedAt
		if u.InstalledAt != "" {
			key = dayKey(u.InstalledAt)
			stamp = u.InstalledAt
		}
		if key != today {
			continue
		}
		h := hourOf(stamp)
		out[h].Burn += u.Qty
	}
	for i := range out {
		out[i].Cost = round2(out[i].Cost)
	}
	return out
}

func hourOf(s string) int {
	if len(s) >= 13 && s[10] == 'T' {
		h := int(s[11]-'0')*10 + int(s[12]-'0')
		if h >= 0 && h < 24 {
			return h
		}
	}
	return 0
}

func dailySeries(wos []models.WorkOrder, usages []models.PartUsage, now time.Time) []models.DayPoint {
	byDay := map[string]*models.DayPoint{}
	start := now.AddDate(-1, 0, -5)
	for d := start; !d.After(now); d = d.AddDate(0, 0, 1) {
		key := d.Format("2006-01-02")
		byDay[key] = &models.DayPoint{Day: key}
	}
	for _, w := range wos {
		key := dayKey(w.CreatedAt)
		p := byDay[key]
		if p == nil {
			continue
		}
		p.WorkOrders++
		if w.IsPM {
			p.PM++
		} else {
			p.Reactive++
		}
		p.Cost += w.Cost
	}
	for _, u := range usages {
		key := dayKey(u.CreatedAt)
		if u.InstalledAt != "" {
			key = dayKey(u.InstalledAt)
		}
		p := byDay[key]
		if p == nil {
			continue
		}
		p.Burn += u.Qty
	}
	out := make([]models.DayPoint, 0, len(byDay))
	for d := start; !d.After(now); d = d.AddDate(0, 0, 1) {
		p := byDay[d.Format("2006-01-02")]
		p.Cost = round2(p.Cost)
		out = append(out, *p)
	}
	return out
}

func dayKey(s string) string {
	if len(s) >= 10 {
		return s[:10]
	}
	return s
}

func pmCompliance(pms []models.PMSchedule, wos []models.WorkOrder, now time.Time) float64 {
	if len(pms) == 0 {
		return 100
	}
	onTime := 0
	considered := 0
	today := now.Format("2006-01-02")
	closedByPM := map[int64][]models.WorkOrder{}
	for _, w := range wos {
		if w.IsPM && w.PMScheduleID != nil && w.Status == "done" {
			closedByPM[*w.PMScheduleID] = append(closedByPM[*w.PMScheduleID], w)
		}
	}
	for _, p := range pms {
		if !p.Approved {
			continue
		}
		considered++
		if p.NextDue >= today {
			onTime++
			continue
		}
		if len(closedByPM[p.ID]) > 0 {
			onTime++
		}
	}
	if considered == 0 {
		return 100
	}
	return round2(100 * float64(onTime) / float64(considered))
}

func avgMTBF(failTimes map[int64][]time.Time) float64 {
	var gaps []float64
	for _, times := range failTimes {
		if len(times) < 2 {
			continue
		}
		sort.Slice(times, func(i, j int) bool { return times[i].Before(times[j]) })
		for i := 1; i < len(times); i++ {
			gaps = append(gaps, times[i].Sub(times[i-1]).Hours()/24)
		}
	}
	if len(gaps) == 0 {
		return 0
	}
	sum := 0.0
	for _, g := range gaps {
		sum += g
	}
	return round2(sum / float64(len(gaps)))
}

func parseTime(s string) (time.Time, error) {
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	return time.Parse("2006-01-02", s)
}

func monthKey(s string) string {
	if len(s) >= 7 {
		return s[:7]
	}
	return s
}

func splitBurn(k string) (string, string) {
	for i := 0; i < len(k); i++ {
		if k[i] == '|' {
			return k[:i], k[i+1:]
		}
	}
	return k, ""
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

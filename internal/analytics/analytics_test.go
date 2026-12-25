package analytics

import (
	"testing"
	"time"

	"open-cmms/internal/models"
)

func TestAnalyticsKPIs(t *testing.T) {
	asset := int64(1)
	pmID := int64(9)
	lifeRated := 90
	actual := 40
	now := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	wos := []models.WorkOrder{
		{ID: 1, Status: "open", IsPM: false, AssetID: &asset, Cost: 50, CreatedAt: "2026-10-01T00:00:00Z"},
		{ID: 2, Status: "done", IsPM: false, AssetID: &asset, Cost: 80, CreatedAt: "2026-11-10T00:00:00Z", ClosedAt: "2026-11-11T00:00:00Z"},
		{ID: 3, Status: "done", IsPM: true, PMScheduleID: &pmID, AssetID: &asset, Cost: 20, CreatedAt: "2026-12-01T00:00:00Z", ClosedAt: "2026-12-01T00:00:00Z"},
	}
	assets := []models.Asset{{ID: 1, Name: "Compressor"}}
	pms := []models.PMSchedule{{ID: 9, Approved: true, NextDue: "2026-12-30"}}
	parts := []models.Part{{ID: 3, Name: "Filter", ManufacturerLifeDays: &lifeRated}}
	usages := []models.PartUsage{{PartID: 3, Qty: 2, InstalledAt: "2026-11-02", ActualLifeDays: &actual, CreatedAt: "2026-11-02T00:00:00Z"}}

	got := FromData(wos, assets, pms, parts, usages, now)
	if got.OpenWorkOrders != 1 {
		t.Fatalf("open work orders: got %d", got.OpenWorkOrders)
	}
	if got.PMCount != 1 || got.ReactiveCount != 2 {
		t.Fatalf("pm/reactive counts: %d %d", got.PMCount, got.ReactiveCount)
	}
	if got.PMVsReactiveRatio != "1 : 2" {
		t.Fatalf("ratio %s", got.PMVsReactiveRatio)
	}
	if got.CostPerAsset != 150 {
		t.Fatalf("cost per asset %v", got.CostPerAsset)
	}
	if got.AvgMTBFDays < 39 || got.AvgMTBFDays > 41 {
		t.Fatalf("mtbf %v", got.AvgMTBFDays)
	}
	if got.PMCompliancePct != 100 {
		t.Fatalf("compliance %v", got.PMCompliancePct)
	}
	if len(got.TopFailingAssets) != 1 || got.TopFailingAssets[0].Count != 2 {
		t.Fatalf("top failing %#v", got.TopFailingAssets)
	}
	if len(got.LifeComparison) != 1 || got.LifeComparison[0].AvgActualLifeDays != 40 {
		t.Fatalf("life %#v", got.LifeComparison)
	}
	if len(got.PartBurnRate) != 1 || got.PartBurnRate[0].Qty != 2 {
		t.Fatalf("burn %#v", got.PartBurnRate)
	}
	if len(got.DailySeries) < 360 {
		t.Fatalf("daily series %d", len(got.DailySeries))
	}
	if len(got.HourlySeries) != 24 {
		t.Fatalf("hourly series %d", len(got.HourlySeries))
	}
}

func TestHourlyAndEmptySeries(t *testing.T) {
	now := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)
	got := FromData(nil, nil, nil, nil, nil, now)
	if len(got.HourlySeries) != 24 || got.HourlySeries[0].Hour != "00:00" || got.HourlySeries[23].Hour != "23:00" {
		t.Fatalf("empty hourly %#v", got.HourlySeries)
	}
	if len(got.DailySeries) < 360 {
		t.Fatalf("empty daily %d", len(got.DailySeries))
	}
	wos := []models.WorkOrder{{ID: 1, Status: "open", CreatedAt: "2026-12-21T09:15:00Z"}}
	got = FromData(wos, nil, nil, nil, nil, now)
	if got.HourlySeries[9].WorkOrders != 1 {
		t.Fatalf("hour 9 %#v", got.HourlySeries[9])
	}
}

package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"open-cmms/internal/models"
	"open-cmms/internal/seed"
	"open-cmms/internal/store"
)

func TestPIDImportWarnsOnUnknownLOTOTag(t *testing.T) {
	env := newPIDEnv(t)
	srv, st, cleanup := env.open(t)
	defer cleanup()
	cookies := login(t, srv, seed.DemoAdminUser, seed.DemoAdminPass)
	assets, err := st.ListAssets()
	if err != nil || len(assets) == 0 {
		t.Fatalf("seeded assets: %v", err)
	}

	input := store.PIDExport{
		Format:  store.PIDExchangeFormat,
		Version: store.PIDExchangeVersion,
		Diagram: store.PIDExportDiagram{Name: "Warning test"},
		Components: []store.PIDExportComponent{
			{Tag: "XV-101", Name: "Inlet valve", X: 20, Y: 30},
		},
	}
	points := []store.PIDExportLOTOPoint{
		{Tag: "xv-101"},
		{Label: "MCC-2 breaker 4"},
	}

	importPoints := func(pts []store.PIDExportLOTOPoint) store.PIDImportResult {
		t.Helper()
		input.LOTOLists = []store.PIDExportLOTOList{{AssetName: assets[0].Name, Title: "Filter change", Points: pts}}
		body, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		res, data := multipartPost(t, srv, "/api/pid/import", nil, "file", "diagram.json", body, cookies)
		if res.StatusCode != http.StatusCreated {
			t.Fatalf("import: %d %s", res.StatusCode, data)
		}
		var ir store.PIDImportResult
		if err := json.Unmarshal(data, &ir); err != nil {
			t.Fatal(err)
		}
		return ir
	}

	clean := importPoints(points)
	if len(clean.Warnings) != 0 || clean.LOTOPoints != 2 {
		t.Fatalf("known tag and free-text point should import without warnings: %+v", clean)
	}

	withUnknown := append(append([]store.PIDExportLOTOPoint{}, points...),
		store.PIDExportLOTOPoint{Tag: "QQ-404", LockState: "locked"},
		store.PIDExportLOTOPoint{Tag: "QQ-405", Label: "Spare breaker"},
	)
	ir := importPoints(withUnknown)
	if ir.LOTOLists != 1 || ir.LOTOPoints != 4 {
		t.Fatalf("unknown tags should still be imported: %+v", ir)
	}
	if len(ir.Warnings) != 2 {
		t.Fatalf("want two warnings, got %+v", ir.Warnings)
	}
	for i, tag := range []string{"QQ-404", "QQ-405"} {
		w := ir.Warnings[i]
		if !strings.Contains(w, tag) || !strings.Contains(w, "Filter change") || !strings.Contains(w, "free-text") {
			t.Fatalf("unclear warning for %s: %q", tag, w)
		}
	}

	_, data := doJSON(t, srv, http.MethodGet, fmt.Sprintf("/api/pid/diagrams/%d", ir.DiagramID), nil, cookies)
	var diagram struct {
		Components []models.PIDComponent `json:"components"`
	}
	if err := json.Unmarshal(data, &diagram); err != nil || len(diagram.Components) != 1 {
		t.Fatalf("imported diagram: %v %s", err, data)
	}
	lists, err := st.ListLOTOLists(assets[0].ID)
	if err != nil || len(lists) == 0 {
		t.Fatalf("LOTO lists: %v", err)
	}
	var newest int64
	for _, l := range lists {
		if l.ID > newest {
			newest = l.ID
		}
	}
	stored, err := st.ListLOTOPoints(newest)
	if err != nil {
		t.Fatal(err)
	}
	if len(stored) != 4 {
		t.Fatalf("stored points: %+v", stored)
	}
	byTag := map[string]models.LOTOPoint{}
	for _, p := range stored {
		if p.Tag != "" {
			byTag[p.Tag] = p
		} else {
			byTag[p.Label] = p
		}
	}
	known := byTag["XV-101"]
	if known.ComponentID == nil || *known.ComponentID != diagram.Components[0].ID {
		t.Fatalf("known tag not linked: %+v", known)
	}
	unknown := byTag["QQ-404"]
	if unknown.ID == 0 || unknown.ComponentID != nil || unknown.LockState != "locked" {
		t.Fatalf("unknown tag not stored as unlinked free-text point: %+v", unknown)
	}
	labeled := byTag["QQ-405"]
	if labeled.ID == 0 || labeled.ComponentID != nil || labeled.Label != "Spare breaker" {
		t.Fatalf("labeled unknown tag not stored: %+v", labeled)
	}
	free := byTag["MCC-2 breaker 4"]
	if free.ID == 0 || free.ComponentID != nil {
		t.Fatalf("free-text point not stored: %+v", free)
	}
}

package campus

import (
	"testing"

	"open-cmms/internal/models"
)

func TestBuildingsDoNotOverlap(t *testing.T) {
	locs := []models.Location{
		{ID: 1, Name: "North Bay", Kind: "building"},
		{ID: 2, Name: "South Bay", Kind: "building"},
		{ID: 3, Name: "Paint Booth", Kind: "building"},
		{ID: 4, Name: "Weld Shop", Kind: "building"},
	}
	m := Build("Fab Shop", locs, nil)
	if len(m.Buildings) != 4 {
		t.Fatalf("buildings %d", len(m.Buildings))
	}
	for i := range m.Buildings {
		for j := i + 1; j < len(m.Buildings); j++ {
			if overlap(m.Buildings[i], m.Buildings[j], 24) {
				t.Fatalf("overlap %s and %s", m.Buildings[i].Name, m.Buildings[j].Name)
			}
		}
	}
}

func overlap(a, b Building, pad float64) bool {
	return a.X < b.X+b.W+pad && a.X+a.W+pad > b.X && a.Y < b.Y+b.D+pad && a.Y+a.D+pad > b.Y
}

package tmpl

import (
	"testing"

	"open-cmms/internal/models"
)

func TestSortLocationsParentsBeforeChildren(t *testing.T) {
	parent := int64(1)
	in := []models.Location{
		{ID: 2, Name: "Alpha Bay", Kind: "room", ParentID: &parent},
		{ID: 1, Name: "Zebra Hall", Kind: "building"},
	}
	out := SortLocations(in)
	if out[0].Name != "Zebra Hall" || out[1].Name != "Alpha Bay" {
		t.Fatalf("order %#v", out)
	}
}

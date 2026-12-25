package tmpl

import (
	"sort"
	"strings"

	"open-cmms/internal/models"
)

// SortLocations orders parents before children, then by name.
// Locations whose parent is outside the pack are treated as roots.
func SortLocations(in []models.Location) []models.Location {
	byID := map[int64]models.Location{}
	for _, loc := range in {
		if loc.ID != 0 {
			byID[loc.ID] = loc
		}
	}
	depth := map[int64]int{}
	var walk func(id int64, seen map[int64]bool) int
	walk = func(id int64, seen map[int64]bool) int {
		if n, ok := depth[id]; ok {
			return n
		}
		loc, ok := byID[id]
		if !ok || loc.ParentID == nil {
			depth[id] = 0
			return 0
		}
		if _, inPack := byID[*loc.ParentID]; !inPack || seen[id] {
			depth[id] = 0
			return 0
		}
		seen[id] = true
		depth[id] = walk(*loc.ParentID, seen) + 1
		return depth[id]
	}
	out := append([]models.Location{}, in...)
	for _, loc := range out {
		if loc.ID != 0 {
			walk(loc.ID, map[int64]bool{})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		di, dj := depth[out[i].ID], depth[out[j].ID]
		if di != dj {
			return di < dj
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

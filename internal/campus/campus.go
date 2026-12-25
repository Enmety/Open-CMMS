package campus

import (
	"math"
	"strings"

	"open-cmms/internal/models"
)

var palette = []string{"#2f6f9f", "#3f8f6b", "#c47b2b", "#8a4b3a", "#5b4b8a", "#2f7d8a", "#a15c38", "#3d6b4f"}

type Pin struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	AssetID    int64  `json:"asset_id"`
	LocationID int64  `json:"location_id"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Status     string `json:"status"`
}

type Floor struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Room  string `json:"room"`
	Pins  []Pin  `json:"pins"`
}

type Building struct {
	ID     int64   `json:"id"`
	Name   string  `json:"name"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	W      float64 `json:"w"`
	D      float64 `json:"d"`
	H      float64 `json:"h"`
	Color  string  `json:"color"`
	Floors []Floor `json:"floors"`
}

type Map struct {
	Title     string     `json:"title"`
	Buildings []Building `json:"buildings"`
}

func Build(org string, locations []models.Location, assets []models.Asset) Map {
	if org == "" {
		org = "Facility"
	}
	buildings := []models.Location{}
	children := map[int64][]models.Location{}
	for _, loc := range locations {
		if loc.ParentID == nil && (loc.Kind == "building" || loc.Kind == "") {
			buildings = append(buildings, loc)
			continue
		}
		if loc.ParentID != nil {
			children[*loc.ParentID] = append(children[*loc.ParentID], loc)
		}
	}
	assetsByLoc := map[int64][]models.Asset{}
	for _, a := range assets {
		if a.LocationID != nil {
			assetsByLoc[*a.LocationID] = append(assetsByLoc[*a.LocationID], a)
		}
	}
	out := Map{Title: org + " Campus", Buildings: []Building{}}
	cols := int(math.Ceil(math.Sqrt(float64(max(len(buildings), 1)))))
	for i, b := range buildings {
		col := i % cols
		row := i / cols
		color := b.Color
		if color == "" {
			color = palette[i%len(palette)]
		}
		rooms := children[b.ID]
		floors := []Floor{{ID: "Roof", Label: "Roof", Room: b.Name + " Roof", Pins: pinsFor(assetsByLoc[b.ID], b.ID)}}
		if len(rooms) == 0 {
			floors = append(floors, Floor{ID: "1st Floor", Label: "1st Floor", Room: b.Name, Pins: pinsFor(assetsByLoc[b.ID], b.ID)})
		}
		for _, room := range rooms {
			floors = append(floors, Floor{
				ID: room.Name, Label: room.Name, Room: room.Name,
				Pins: pinsFor(assetsByLoc[room.ID], room.ID),
			})
		}
		h := 48 + float64(len(rooms))*8
		if h > 86 {
			h = 86
		}
		out.Buildings = append(out.Buildings, Building{
			ID: b.ID, Name: b.Name,
			X: 48 + float64(col)*320, Y: 72 + float64(row)*280,
			W: 150, D: 110, H: h, Color: color, Floors: floors,
		})
	}
	return out
}

func pinsFor(assets []models.Asset, locID int64) []Pin {
	pins := make([]Pin, 0, len(assets))
	for i, a := range assets {
		pins = append(pins, Pin{
			ID: a.Name, Label: a.Name, AssetID: a.ID, LocationID: locID,
			X: 28 + float64((i%4)*22), Y: 32 + float64((i/4)*18),
			Status: pinStatus(a.Status),
		})
	}
	return pins
}

func pinStatus(status string) string {
	switch strings.ToLower(status) {
	case "down", "out", "failed", "failing":
		return "out"
	case "watch", "flickering":
		return "flickering"
	default:
		return "working"
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

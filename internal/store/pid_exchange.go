package store

import (
	"fmt"
	"strings"

	"open-cmms/internal/models"
)

// JSON export/import of one P&ID diagram in the "open-cmms-pid" format, version 1.
// Components, recorded states, state history, and manual LOTO points are keyed by
// component tag. Photos and work-order links are not part of the format.

const (
	PIDExchangeFormat  = "open-cmms-pid"
	PIDExchangeVersion = 1
)

type PIDExportDiagram struct {
	Name        string `json:"name"`
	SystemArea  string `json:"system_area"`
	Description string `json:"description"`
	SourceKind  string `json:"source_kind"`
	SVGMarkup   string `json:"svg_markup"`
	CanvasJSON  string `json:"canvas_json"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
}

type PIDExportComponent struct {
	Tag           string  `json:"tag"`
	Name          string  `json:"name"`
	Kind          string  `json:"kind"`
	X             float64 `json:"x"`
	Y             float64 `json:"y"`
	RecordedState string  `json:"recorded_state"`
	Notes         string  `json:"notes"`
	AssetName     string  `json:"asset_name"`
}

type PIDExportStateLog struct {
	Tag           string `json:"tag"`
	PreviousState string `json:"previous_state"`
	RecordedState string `json:"recorded_state"`
	ChangedBy     string `json:"changed_by"`
	ChangedAt     string `json:"changed_at"`
	Note          string `json:"note"`
}

type PIDExportLOTOLog struct {
	PreviousLockState string `json:"previous_lock_state"`
	LockState         string `json:"lock_state"`
	LockNumber        string `json:"lock_number"`
	ChangedBy         string `json:"changed_by"`
	ChangedAt         string `json:"changed_at"`
	Note              string `json:"note"`
}

type PIDExportLOTOPoint struct {
	Tag        string             `json:"tag"`
	Label      string             `json:"label"`
	LockState  string             `json:"lock_state"`
	LockNumber string             `json:"lock_number"`
	RecordedBy string             `json:"recorded_by"`
	RecordedAt string             `json:"recorded_at"`
	Note       string             `json:"note"`
	History    []PIDExportLOTOLog `json:"history"`
}

type PIDExportLOTOList struct {
	AssetName string               `json:"asset_name"`
	Title     string               `json:"title"`
	Notes     string               `json:"notes"`
	CreatedBy string               `json:"created_by"`
	Points    []PIDExportLOTOPoint `json:"points"`
}

type PIDExport struct {
	Format     string               `json:"format"`
	Version    int                  `json:"version"`
	ExportedAt string               `json:"exported_at"`
	Diagram    PIDExportDiagram     `json:"diagram"`
	Components []PIDExportComponent `json:"components"`
	StateLogs  []PIDExportStateLog  `json:"state_logs"`
	LOTOLists  []PIDExportLOTOList  `json:"loto_lists"`
}

type PIDImportResult struct {
	DiagramID  int64    `json:"diagram_id"`
	Components int      `json:"components"`
	StateLogs  int      `json:"state_logs"`
	LOTOLists  int      `json:"loto_lists"`
	LOTOPoints int      `json:"loto_points"`
	Warnings   []string `json:"warnings"`
}

func tagKey(tag string) string { return strings.ToLower(strings.TrimSpace(tag)) }

// ExportPIDDiagram builds the open-cmms-pid v1 document for one diagram.
func (s *Store) ExportPIDDiagram(diagramID int64) (PIDExport, error) {
	out := PIDExport{
		Format: PIDExchangeFormat, Version: PIDExchangeVersion, ExportedAt: now(),
		Components: []PIDExportComponent{}, StateLogs: []PIDExportStateLog{}, LOTOLists: []PIDExportLOTOList{},
	}
	d, err := s.PIDDiagramByID(diagramID)
	if err != nil {
		return out, fmt.Errorf("diagram not found")
	}
	out.Diagram = PIDExportDiagram{
		Name: d.Name, SystemArea: d.SystemArea, Description: d.Description, SourceKind: d.SourceKind,
		SVGMarkup: d.SVGMarkup, CanvasJSON: d.CanvasJSON, Width: d.Width, Height: d.Height,
	}
	comps, err := s.ListPIDComponents(diagramID)
	if err != nil {
		return out, err
	}
	for _, c := range comps {
		out.Components = append(out.Components, PIDExportComponent{
			Tag: c.Tag, Name: c.Name, Kind: c.Kind, X: c.X, Y: c.Y, RecordedState: c.RecordedState, Notes: c.Notes, AssetName: c.AssetName,
		})
		logs, err := s.ListPIDStateLogs(c.ID)
		if err != nil {
			return out, err
		}
		for i := len(logs) - 1; i >= 0; i-- {
			l := logs[i]
			out.StateLogs = append(out.StateLogs, PIDExportStateLog{
				Tag: c.Tag, PreviousState: l.PreviousState, RecordedState: l.RecordedState, ChangedBy: l.ChangedBy, ChangedAt: l.ChangedAt, Note: l.Note,
			})
		}
	}

	// LOTO lists that have at least one point on a component of this diagram.
	rows, err := s.db().Query(`
SELECT DISTINCT p.list_id FROM loto_points p
JOIN pid_components c ON c.id = p.component_id
WHERE c.diagram_id = ?
ORDER BY p.list_id ASC`, diagramID)
	if err != nil {
		return out, err
	}
	var listIDs []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return out, err
		}
		listIDs = append(listIDs, id)
	}
	rows.Close()
	for _, lid := range listIDs {
		detail, err := s.LOTOListDetail(lid)
		if err != nil {
			return out, err
		}
		el := PIDExportLOTOList{AssetName: detail.List.AssetName, Title: detail.List.Title, Notes: detail.List.Notes, CreatedBy: detail.List.CreatedBy, Points: []PIDExportLOTOPoint{}}
		for _, p := range detail.Points {
			ep := PIDExportLOTOPoint{
				Tag: p.Tag, Label: p.Label, LockState: p.LockState, LockNumber: p.LockNumber,
				RecordedBy: p.RecordedBy, RecordedAt: p.RecordedAt, Note: p.Note, History: []PIDExportLOTOLog{},
			}
			for i := len(detail.Logs) - 1; i >= 0; i-- {
				g := detail.Logs[i]
				if g.PointID != p.ID {
					continue
				}
				ep.History = append(ep.History, PIDExportLOTOLog{
					PreviousLockState: g.PreviousLockState, LockState: g.LockState, LockNumber: g.LockNumber,
					ChangedBy: g.ChangedBy, ChangedAt: g.ChangedAt, Note: g.Note,
				})
			}
			el.Points = append(el.Points, ep)
		}
		out.LOTOLists = append(out.LOTOLists, el)
	}
	return out, nil
}

func (s *Store) assetIDByName(name string) *int64 {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}
	var id int64
	if err := s.db().QueryRow(`SELECT id FROM assets WHERE name = ? COLLATE NOCASE ORDER BY id ASC LIMIT 1`, name).Scan(&id); err != nil {
		return nil
	}
	return &id
}

// ImportPIDDiagram creates a new diagram from an open-cmms-pid v1 document.
func (s *Store) ImportPIDDiagram(in PIDExport, importedBy string) (PIDImportResult, error) {
	res := PIDImportResult{Warnings: []string{}}
	if in.Format != PIDExchangeFormat {
		return res, fmt.Errorf("not an open-cmms-pid file (format %q)", in.Format)
	}
	if in.Version != PIDExchangeVersion {
		return res, fmt.Errorf("unsupported open-cmms-pid version %d (this build reads version %d)", in.Version, PIDExchangeVersion)
	}
	if strings.TrimSpace(in.Diagram.Name) == "" {
		return res, fmt.Errorf("diagram name is required")
	}
	seen := map[string]bool{}
	for _, c := range in.Components {
		k := tagKey(c.Tag)
		if k == "" {
			return res, fmt.Errorf("every component needs a tag")
		}
		if seen[k] {
			return res, &DuplicatePIDTagError{Tag: strings.TrimSpace(c.Tag)}
		}
		seen[k] = true
		if c.RecordedState != "" && !models.ValidPIDRecordedState(c.RecordedState) {
			return res, fmt.Errorf("component %s: invalid recorded_state %q", c.Tag, c.RecordedState)
		}
	}
	for _, l := range in.StateLogs {
		if !seen[tagKey(l.Tag)] {
			return res, fmt.Errorf("state log refers to unknown tag %q", l.Tag)
		}
		if !models.ValidPIDRecordedState(l.RecordedState) {
			return res, fmt.Errorf("state log for %s: invalid recorded_state %q", l.Tag, l.RecordedState)
		}
	}
	for _, ll := range in.LOTOLists {
		for _, p := range ll.Points {
			if p.LockState != "" && !models.ValidLOTOLockState(p.LockState) {
				return res, fmt.Errorf("LOTO point %s%s: invalid lock_state %q", p.Tag, p.Label, p.LockState)
			}
			for _, h := range p.History {
				if !models.ValidLOTOLockState(h.LockState) {
					return res, fmt.Errorf("LOTO history for %s%s: invalid lock_state %q", p.Tag, p.Label, h.LockState)
				}
			}
		}
	}

	err := s.WithTx(func(tx *Store) error {
		d, err := tx.CreatePIDDiagram(models.PIDDiagram{
			Name: in.Diagram.Name, SystemArea: in.Diagram.SystemArea, Description: in.Diagram.Description,
			SourceKind: in.Diagram.SourceKind, SVGMarkup: in.Diagram.SVGMarkup, CanvasJSON: in.Diagram.CanvasJSON,
			Width: in.Diagram.Width, Height: in.Diagram.Height, CreatedBy: importedBy,
		})
		if err != nil {
			return err
		}
		res.DiagramID = d.ID
		compByTag := map[string]models.PIDComponent{}
		for _, c := range in.Components {
			assetID := tx.assetIDByName(c.AssetName)
			if strings.TrimSpace(c.AssetName) != "" && assetID == nil {
				res.Warnings = append(res.Warnings, fmt.Sprintf("component %s: asset %q not found here; left unlinked", c.Tag, c.AssetName))
			}
			x, y := c.X, c.Y
			created, err := tx.CreatePIDComponent(models.PIDComponent{
				DiagramID: d.ID, AssetID: assetID, Tag: c.Tag, Name: c.Name, Kind: c.Kind, X: x, Y: y,
				RecordedState: c.RecordedState, Notes: c.Notes,
			})
			if err != nil {
				return err
			}
			compByTag[tagKey(c.Tag)] = created
			res.Components++
		}
		for _, l := range in.StateLogs {
			c := compByTag[tagKey(l.Tag)]
			at := l.ChangedAt
			if strings.TrimSpace(at) == "" {
				at = now()
			}
			if _, err := tx.db().Exec(`INSERT INTO pid_state_logs(component_id, previous_state, recorded_state, changed_by, changed_at, note) VALUES (?,?,?,?,?,?)`,
				c.ID, l.PreviousState, l.RecordedState, l.ChangedBy, at, l.Note); err != nil {
				return err
			}
			res.StateLogs++
		}
		for _, ll := range in.LOTOLists {
			assetID := tx.assetIDByName(ll.AssetName)
			if assetID == nil {
				res.Warnings = append(res.Warnings, fmt.Sprintf("LOTO list %q skipped: asset %q not found here", ll.Title, ll.AssetName))
				continue
			}
			list, err := tx.CreateLOTOList(models.LOTOList{AssetID: *assetID, Title: ll.Title, Notes: ll.Notes, CreatedBy: ll.CreatedBy})
			if err != nil {
				return err
			}
			res.LOTOLists++
			for _, p := range ll.Points {
				var compID *int64
				tag := strings.TrimSpace(p.Tag)
				if c, ok := compByTag[tagKey(p.Tag)]; ok && tag != "" {
					id := c.ID
					compID = &id
				}
				state := p.LockState
				if state == "" {
					state = models.LOTOStateUnlocked
				}
				label := strings.TrimSpace(p.Label)
				if compID == nil && tag != "" {
					res.Warnings = append(res.Warnings, fmt.Sprintf("LOTO list %q: tag %q does not match any component on this diagram; imported as a free-text point.", ll.Title, tag))
				}
				if compID == nil && label == "" && tag == "" {
					res.Warnings = append(res.Warnings, fmt.Sprintf("LOTO list %q: skipped an empty point", ll.Title))
					continue
				}
				at := p.RecordedAt
				if strings.TrimSpace(at) == "" {
					at = now()
				}
				ts := now()
				r, err := tx.db().Exec(`INSERT INTO loto_points(list_id, component_id, tag, label, lock_state, lock_number, recorded_by, recorded_at, note, created_at, updated_at) VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
					list.ID, nullInt(compID), tag, label, state, p.LockNumber, p.RecordedBy, at, p.Note, ts, ts)
				if err != nil {
					return err
				}
				pid, _ := r.LastInsertId()
				for _, h := range p.History {
					hat := h.ChangedAt
					if strings.TrimSpace(hat) == "" {
						hat = now()
					}
					if _, err := tx.db().Exec(`INSERT INTO loto_point_logs(point_id, previous_lock_state, lock_state, lock_number, changed_by, changed_at, note) VALUES (?,?,?,?,?,?,?)`,
						pid, h.PreviousLockState, h.LockState, h.LockNumber, h.ChangedBy, hat, h.Note); err != nil {
						return err
					}
				}
				res.LOTOPoints++
			}
		}
		return nil
	})
	if err != nil {
		return PIDImportResult{Warnings: []string{}}, err
	}
	return res, nil
}

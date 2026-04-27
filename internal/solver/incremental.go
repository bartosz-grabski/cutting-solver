package solver

import (
	"github.com/bgrabski/cutting-solver/internal/model"
)

// LoadFixedPlacements loads fixed placements into the placer as immovable obstacles.
// These placements are pre-committed to their sheets and cannot be moved.
func LoadFixedPlacements(placer *Placer, fixed []model.Placement, pieces []model.CutPiece) {
	pieceByID := make(map[string]*model.CutPiece, len(pieces))
	for i := range pieces {
		pieceByID[pieces[i].ID] = &pieces[i]
	}

	for _, fp := range fixed {
		piece, ok := pieceByID[fp.PieceID]
		if !ok {
			continue
		}
		poly := shapeToPolygon(piece.Shape)
		if fp.Rotation != 0 {
			poly = poly.Rotate(fp.Rotation)
		}
		if fp.Mirrored {
			poly = poly.Mirror()
		}
		poly = poly.Translate(fp.X, fp.Y)
		poly = poly.EnsureCCW()

		// Find or create the sheet for this placement
		var s *sheetState
		for _, existing := range placer.sheets {
			if existing.sheetIdx == fp.SheetIdx && existing.sheet.ID == fp.SheetID {
				s = existing
				break
			}
		}
		if s == nil {
			// Find the profile for this sheet
			for _, profile := range placer.profiles {
				if profile.Sheet.ID == fp.SheetID {
					s = &sheetState{
						sheet:    profile.Sheet,
						sheetIdx: fp.SheetIdx,
					}
					placer.sheets = append(placer.sheets, s)
					break
				}
			}
		}
		if s == nil {
			continue
		}

		bb := poly.BoundingBox()
		key := spatialKey(fp.PieceID, fp.SheetIdx)
		s.index.Insert(key, bb)
		s.placements = append(s.placements, placedPiece{
			pieceID:   fp.PieceID,
			polygon:   poly,
			placement: fp,
		})
	}
}

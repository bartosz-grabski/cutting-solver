package solver

import (
	"fmt"
	"math"

	"github.com/bgrabski/cutting-solver/internal/geometry"
	"github.com/bgrabski/cutting-solver/internal/model"
)

// sheetState tracks the current state of placements on a single sheet.
type sheetState struct {
	sheet      model.StockSheet
	placements []placedPiece
	index      geometry.SpatialIndex
	sheetIdx   int
}

type placedPiece struct {
	pieceID   string
	polygon   geometry.Polygon // actual polygon at placement position
	placement model.Placement
}

// Placer places pieces onto sheets using Bottom-Left Fill with NFP candidate positions.
type Placer struct {
	params   model.SolverParams
	sheets   []*sheetState
	profiles []model.CuttingProfile
}

// NewPlacer creates a new Placer.
func NewPlacer(params model.SolverParams, profiles []model.CuttingProfile) *Placer {
	return &Placer{
		params:   params,
		profiles: profiles,
	}
}

// PlacePiece attempts to place the given piece on an existing or new sheet.
// Returns the Placement if successful, nil if the piece cannot fit on any available sheet.
func (p *Placer) PlacePiece(piece *model.CutPiece, rotation float64, mirrored bool) *model.Placement {
	basePoly := shapeToPolygon(piece.Shape)
	if rotation != 0 {
		basePoly = basePoly.Rotate(rotation)
	}
	if mirrored {
		basePoly = basePoly.Mirror()
	}
	// Apply kerf offset
	if p.params.KerfWidth > 0 {
		basePoly = geometry.OffsetPolygon(basePoly, p.params.KerfWidth/2)
	}
	basePoly = basePoly.EnsureCCW()

	// Try each existing sheet first
	for _, s := range p.sheets {
		if placement := p.tryPlaceOnSheet(piece, basePoly, s, rotation, mirrored); placement != nil {
			return placement
		}
	}
	// Open a new sheet if allowed
	if p.params.MaxSheets > 0 && len(p.sheets) >= p.params.MaxSheets {
		return nil
	}
	s := p.openNewSheet()
	return p.tryPlaceOnSheet(piece, basePoly, s, rotation, mirrored)
}

// tryPlaceOnSheet tries to place basePoly on sheet s using BL scoring.
func (p *Placer) tryPlaceOnSheet(piece *model.CutPiece, basePoly geometry.Polygon, s *sheetState, rotation float64, mirrored bool) *model.Placement {
	candidates := p.candidatePositions(basePoly, s)

	W := s.sheet.Width
	bestScore := math.MaxFloat64
	var bestPos *model.Placement

	for _, pos := range candidates {
		placed := basePoly.Translate(pos.X, pos.Y)
		if !p.fitsInSheet(placed, s.sheet) {
			continue
		}
		if p.collidesWithPlaced(placed, s) {
			continue
		}
		// BL score: y*W + x (bottom-left corner of bounding box)
		bb := placed.BoundingBox()
		score := bb[1]*W + bb[0]
		if score < bestScore {
			bestScore = score
			placement := &model.Placement{
				PieceID:  piece.ID,
				SheetID:  s.sheet.ID,
				SheetIdx: s.sheetIdx,
				X:        pos.X,
				Y:        pos.Y,
				Rotation: rotation,
				Mirrored: mirrored,
			}
			bestPos = placement
		}
	}

	if bestPos != nil {
		placed := basePoly.Translate(bestPos.X, bestPos.Y)
		bb := placed.BoundingBox()
		key := spatialKey(piece.ID, s.sheetIdx)
		s.index.Insert(key, bb)
		s.placements = append(s.placements, placedPiece{
			pieceID:   piece.ID,
			polygon:   placed,
			placement: *bestPos,
		})
	}
	return bestPos
}

// spatialKey returns a unique key for a piece instance in the spatial index.
func spatialKey(pieceID string, sheetIdx int) string {
	return fmt.Sprintf("%s@%d", pieceID, sheetIdx)
}

// candidatePositions generates candidate positions for a piece on a sheet.
// Candidates come from:
// 1. Bottom-left corner of the sheet (origin)
// 2. NFP boundary points from already-placed pieces
func (p *Placer) candidatePositions(poly geometry.Polygon, s *sheetState) []geometry.Point {
	candidates := []geometry.Point{{X: 0, Y: 0}}

	if len(poly) == 0 {
		return candidates
	}

	// NFP boundary positions from placed pieces
	ref := poly[0]
	for _, placed := range s.placements {
		nfp := geometry.NFP(placed.polygon, poly)
		for _, pt := range nfp {
			// When poly[0] is at pt, the piece is touching the placed piece's boundary.
			candidates = append(candidates, geometry.Point{
				X: pt.X - ref.X,
				Y: pt.Y - ref.Y,
			})
		}
	}

	return candidates
}

// fitsInSheet checks if a polygon fits within the sheet boundaries.
func (p *Placer) fitsInSheet(poly geometry.Polygon, sheet model.StockSheet) bool {
	bb := poly.BoundingBox()
	return bb[0] >= -1e-9 && bb[1] >= -1e-9 && bb[2] <= sheet.Width+1e-9 && bb[3] <= sheet.Height+1e-9
}

// collidesWithPlaced checks if a polygon collides with any already-placed piece.
func (p *Placer) collidesWithPlaced(poly geometry.Polygon, s *sheetState) bool {
	bb := poly.BoundingBox()
	candidates := s.index.Search(bb)
	if len(candidates) == 0 {
		return false
	}
	// Build a quick lookup from key → placed piece
	keySet := make(map[string]struct{}, len(candidates))
	for _, id := range candidates {
		keySet[id] = struct{}{}
	}
	for _, pp := range s.placements {
		key := spatialKey(pp.pieceID, pp.placement.SheetIdx)
		if _, ok := keySet[key]; ok {
			if geometry.Intersects(poly, pp.polygon) {
				return true
			}
		}
	}
	return false
}

// openNewSheet creates a new sheet state from the next available profile.
func (p *Placer) openNewSheet() *sheetState {
	profileIdx := len(p.sheets) % len(p.profiles)
	profile := p.profiles[profileIdx]
	s := &sheetState{
		sheet:    profile.Sheet,
		sheetIdx: len(p.sheets),
	}
	p.sheets = append(p.sheets, s)
	return s
}

// AllPlacements returns all placements made so far.
func (p *Placer) AllPlacements() []model.Placement {
	var result []model.Placement
	for _, s := range p.sheets {
		for _, pp := range s.placements {
			result = append(result, pp.placement)
		}
	}
	return result
}

// SheetsUsed returns the number of sheets opened.
func (p *Placer) SheetsUsed() int {
	return len(p.sheets)
}

// Sheets returns all sheet states.
func (p *Placer) Sheets() []*sheetState {
	return p.sheets
}

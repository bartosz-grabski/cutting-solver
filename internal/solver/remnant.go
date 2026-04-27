package solver

import (
	"math"

	"github.com/bgrabski/cutting-solver/internal/model"
)

// ComputeRemnants computes the remaining free area on each used sheet.
func ComputeRemnants(sheets []*sheetState) []model.Remnant {
	var remnants []model.Remnant
	for _, s := range sheets {
		r := computeSheetRemnant(s)
		remnants = append(remnants, r)
	}
	return remnants
}

func computeSheetRemnant(s *sheetState) model.Remnant {
	// Compute the used area (sum of all placed piece areas)
	sheetArea := s.sheet.Width * s.sheet.Height
	usedArea := 0.0
	for _, pp := range s.placements {
		usedArea += pp.polygon.AbsArea()
	}
	freeArea := sheetArea - usedArea
	if freeArea < 0 {
		freeArea = 0
	}

	// Represent the remnant polygon as the full sheet bounding box.
	// (A proper implementation would use polygon clipping to subtract placed pieces.)
	sheetPoly := [][2]float64{
		{0, 0},
		{s.sheet.Width, 0},
		{s.sheet.Width, s.sheet.Height},
		{0, s.sheet.Height},
	}

	lr := largestInscribedRect(s)

	return model.Remnant{
		SheetIdx: s.sheetIdx,
		Polygon:  sheetPoly,
		Area:     freeArea,
		LargestRect: struct {
			X      float64 `json:"x"`
			Y      float64 `json:"y"`
			Width  float64 `json:"width"`
			Height float64 `json:"height"`
		}{
			X:      lr[0],
			Y:      lr[1],
			Width:  lr[2],
			Height: lr[3],
		},
	}
}

// largestInscribedRect approximates the largest free axis-aligned rectangle
// using a grid scan approach.
func largestInscribedRect(s *sheetState) [4]float64 {
	W := s.sheet.Width
	H := s.sheet.Height

	if len(s.placements) == 0 {
		return [4]float64{0, 0, W, H}
	}

	// Grid resolution
	const gridN = 20
	dx := W / gridN
	dy := H / gridN

	bestArea := 0.0
	var best [4]float64

	for yi := 0; yi < gridN; yi++ {
		for xi := 0; xi < gridN; xi++ {
			x0 := float64(xi) * dx
			y0 := float64(yi) * dy
			// Try expanding rectangle from (x0, y0)
			for xj := xi + 1; xj <= gridN; xj++ {
				x1 := float64(xj) * dx
				if x1 > W {
					break
				}
				for yj := yi + 1; yj <= gridN; yj++ {
					y1 := float64(yj) * dy
					if y1 > H {
						break
					}
					if rectCollides(x0, y0, x1, y1, s) {
						break
					}
					rw := x1 - x0
					rh := y1 - y0
					area := rw * rh
					if area > bestArea {
						bestArea = area
						best = [4]float64{x0, y0, rw, rh}
					}
				}
			}
		}
	}

	if bestArea == 0 {
		return [4]float64{0, 0, math.Min(dx, W), math.Min(dy, H)}
	}
	return best
}

// rectCollides checks if a rectangle overlaps any placed piece bounding box.
func rectCollides(x0, y0, x1, y1 float64, s *sheetState) bool {
	for _, pp := range s.placements {
		bb := pp.polygon.BoundingBox()
		if x0 < bb[2] && x1 > bb[0] && y0 < bb[3] && y1 > bb[1] {
			return true
		}
	}
	return false
}

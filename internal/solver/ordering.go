package solver

import (
	"math"
	"sort"

	"github.com/bgrabski/cutting-solver/internal/geometry"
	"github.com/bgrabski/cutting-solver/internal/model"
)

// OrderPieces sorts pieces for optimal placement:
// 1. Higher priority first
// 2. Larger area first (within same priority)
// 3. Smaller aspect ratio first (squarer pieces before thin strips)
func OrderPieces(pieces []model.CutPiece) []model.CutPiece {
	result := make([]model.CutPiece, len(pieces))
	copy(result, pieces)
	sort.SliceStable(result, func(i, j int) bool {
		pi := &result[i]
		pj := &result[j]
		if pi.Priority != pj.Priority {
			return pi.Priority > pj.Priority
		}
		ai := pieceArea(pi)
		aj := pieceArea(pj)
		if math.Abs(ai-aj) > 1e-9 {
			return ai > aj
		}
		return aspectRatio(pi) < aspectRatio(pj)
	})
	return result
}

func pieceArea(p *model.CutPiece) float64 {
	poly := shapeToPolygon(p.Shape)
	return poly.AbsArea()
}

func aspectRatio(p *model.CutPiece) float64 {
	poly := shapeToPolygon(p.Shape)
	bb := poly.BoundingBox()
	w := bb[2] - bb[0]
	h := bb[3] - bb[1]
	if h < 1e-12 {
		return math.MaxFloat64
	}
	r := w / h
	if r < 1 {
		return 1 / r
	}
	return r
}

// shapeToPolygon converts a model.Shape to a geometry.Polygon.
// It is used by ordering, placement, and incremental loading — all in the same package.
func shapeToPolygon(s model.Shape) geometry.Polygon {
	switch v := s.(type) {
	case *model.PolygonShape:
		return geometry.FromVertices(v.Vertices)
	case *model.OvalShape:
		return geometry.OvalToPolygon(v.RadiusX, v.RadiusY, v.StartAngle, v.EndAngle, 32)
	default:
		return nil
	}
}

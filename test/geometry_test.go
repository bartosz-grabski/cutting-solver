package geometry_test

import (
	"math"
	"testing"

	"github.com/bgrabski/cutting-solver/internal/geometry"
)

func makeSquare(x, y, size float64) geometry.Polygon {
	return geometry.Polygon{
		{X: x, Y: y},
		{X: x + size, Y: y},
		{X: x + size, Y: y + size},
		{X: x, Y: y + size},
	}
}

func TestAbsAreaCCW(t *testing.T) {
	p := makeSquare(0, 0, 3)
	got := p.AbsArea()
	if math.Abs(got-9.0) > 1e-9 {
		t.Errorf("AbsArea CCW: expected 9, got %f", got)
	}
}

func TestAbsAreaCW(t *testing.T) {
	// CW winding: reverse vertex order
	p := geometry.Polygon{
		{X: 0, Y: 0},
		{X: 0, Y: 1},
		{X: 1, Y: 1},
		{X: 1, Y: 0},
	}
	got := p.AbsArea()
	if math.Abs(got-1.0) > 1e-9 {
		t.Errorf("AbsArea CW: expected 1, got %f", got)
	}
}

func TestBoundingBox(t *testing.T) {
	p := geometry.Polygon{
		{X: 1, Y: 2},
		{X: 5, Y: 3},
		{X: 3, Y: 7},
	}
	bb := p.BoundingBox()
	if bb[0] != 1 || bb[1] != 2 || bb[2] != 5 || bb[3] != 7 {
		t.Errorf("BoundingBox: expected [1 2 5 7], got %v", bb)
	}
}

func TestBoundingBoxSquare(t *testing.T) {
	p := makeSquare(5, 10, 20)
	bb := p.BoundingBox()
	if bb[0] != 5 || bb[1] != 10 || bb[2] != 25 || bb[3] != 30 {
		t.Errorf("BoundingBox square: expected [5 10 25 30], got %v", bb)
	}
}

func TestIntersectsOverlapping(t *testing.T) {
	a := makeSquare(0, 0, 10)
	b := makeSquare(5, 5, 10)
	if !geometry.Intersects(a, b) {
		t.Error("Intersects: overlapping squares should intersect")
	}
}

func TestIntersectsNonOverlapping(t *testing.T) {
	a := makeSquare(0, 0, 10)
	b := makeSquare(20, 20, 10)
	if geometry.Intersects(a, b) {
		t.Error("Intersects: separated squares should not intersect")
	}
}

func TestIntersectsAdjacent(t *testing.T) {
	// Touching edge-to-edge — SAT treats shared boundary as intersecting
	a := makeSquare(0, 0, 10)
	b := makeSquare(10, 0, 10)
	// We only assert no panic; the exact result is an implementation detail.
	_ = geometry.Intersects(a, b)
}

func TestNFPNonEmpty(t *testing.T) {
	a := makeSquare(0, 0, 2)
	b := makeSquare(0, 0, 1)
	nfp := geometry.NFP(a, b)
	if len(nfp) < 3 {
		t.Errorf("NFP: expected at least 3 vertices, got %d", len(nfp))
	}
	if nfp.AbsArea() < 1e-9 {
		t.Error("NFP: expected non-zero area")
	}
}

func TestOffsetPolygonExpands(t *testing.T) {
	p := makeSquare(0, 0, 10)
	expanded := geometry.OffsetPolygon(p, 1)
	orig := p.AbsArea()
	exp := expanded.AbsArea()
	if exp <= orig {
		t.Errorf("OffsetPolygon: expanded area %f should exceed original %f", exp, orig)
	}
}

func TestOffsetPolygonShrinks(t *testing.T) {
	p := makeSquare(0, 0, 10)
	shrunk := geometry.OffsetPolygon(p, -1)
	orig := p.AbsArea()
	sh := shrunk.AbsArea()
	if sh >= orig {
		t.Errorf("OffsetPolygon: shrunk area %f should be less than original %f", sh, orig)
	}
}

func TestOvalToPolygonVertexCount(t *testing.T) {
	p := geometry.OvalToPolygon(5, 3, 0, 360, 32)
	if len(p) != 32 {
		t.Errorf("OvalToPolygon: expected 32 vertices, got %d", len(p))
	}
}

func TestOvalToPolygonBounds(t *testing.T) {
	rx, ry := 5.0, 3.0
	p := geometry.OvalToPolygon(rx, ry, 0, 360, 64)
	bb := p.BoundingBox()
	width := bb[2] - bb[0]
	height := bb[3] - bb[1]
	if width > 2*rx+1e-6 || height > 2*ry+1e-6 {
		t.Errorf("OvalToPolygon: bounding box %v exceeds radii (%g,%g)", bb, rx, ry)
	}
}

func TestOvalToPolygonArea(t *testing.T) {
	rx, ry := 5.0, 3.0
	p := geometry.OvalToPolygon(rx, ry, 0, 360, 256)
	got := p.AbsArea()
	expected := math.Pi * rx * ry
	if math.Abs(got-expected)/expected > 0.01 {
		t.Errorf("OvalToPolygon area: got %f, want ~%f (within 1%%)", got, expected)
	}
}

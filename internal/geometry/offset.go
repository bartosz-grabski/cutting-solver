package geometry

import "math"

// OffsetPolygon offsets a polygon outward by delta (negative = inward).
// Uses edge offsetting with miter joins.
// Returns the offset polygon in CCW winding.
func OffsetPolygon(p Polygon, delta float64) Polygon {
	if len(p) < 3 || math.Abs(delta) < 1e-12 {
		return p
	}
	p = p.EnsureCCW()
	n := len(p)

	// Compute offset edges: each edge moved outward by delta (perpendicular to edge normal)
	type offsetEdge struct {
		x1, y1, x2, y2 float64
	}
	edges := make([]offsetEdge, n)
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		dx := p[j].X - p[i].X
		dy := p[j].Y - p[i].Y
		length := math.Sqrt(dx*dx + dy*dy)
		if length < 1e-12 {
			edges[i] = offsetEdge{p[i].X, p[i].Y, p[j].X, p[j].Y}
			continue
		}
		// Outward normal for CCW polygon is (dy, -dx) / length (right perpendicular of edge direction)
		nx := dy / length * delta
		ny := -dx / length * delta
		edges[i] = offsetEdge{
			p[i].X + nx, p[i].Y + ny,
			p[j].X + nx, p[j].Y + ny,
		}
	}

	// Compute intersection of consecutive offset edges (miter join)
	result := make(Polygon, 0, n)
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		e1 := edges[i]
		e2 := edges[j]
		pt, ok := lineIntersection(
			Point{e1.x1, e1.y1}, Point{e1.x2, e1.y2},
			Point{e2.x1, e2.y1}, Point{e2.x2, e2.y2},
		)
		if !ok {
			// Parallel edges: use the endpoint of e1
			pt = Point{e1.x2, e1.y2}
		}
		result = append(result, pt)
	}
	return result
}

// lineIntersection finds the intersection of two lines defined by (p1,p2) and (p3,p4).
// Returns (intersection, true) or (zero, false) if parallel.
func lineIntersection(p1, p2, p3, p4 Point) (Point, bool) {
	d1x := p2.X - p1.X
	d1y := p2.Y - p1.Y
	d2x := p4.X - p3.X
	d2y := p4.Y - p3.Y
	denom := d1x*d2y - d1y*d2x
	if math.Abs(denom) < 1e-12 {
		return Point{}, false
	}
	t := ((p3.X-p1.X)*d2y - (p3.Y-p1.Y)*d2x) / denom
	return Point{
		X: p1.X + t*d1x,
		Y: p1.Y + t*d1y,
	}, true
}

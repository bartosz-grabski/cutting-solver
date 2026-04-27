package geometry

import "math"

// Intersects reports whether polygons a and b overlap.
// Uses SAT for convex polygons; falls back to edge-intersection + containment for concave.
func Intersects(a, b Polygon) bool {
	if a.IsConvex() && b.IsConvex() {
		return satIntersects(a, b)
	}
	return generalIntersects(a, b)
}

// OverlapDepth returns the minimum translation vector (MTV) magnitude to separate a from b.
// Returns 0 if they do not intersect.
func OverlapDepth(a, b Polygon) float64 {
	if !Intersects(a, b) {
		return 0
	}
	if a.IsConvex() && b.IsConvex() {
		return satOverlap(a, b)
	}
	// For non-convex, return a rough estimate based on bounding box overlap
	bb1 := a.BoundingBox()
	bb2 := b.BoundingBox()
	ox := math.Min(bb1[2], bb2[2]) - math.Max(bb1[0], bb2[0])
	oy := math.Min(bb1[3], bb2[3]) - math.Max(bb1[1], bb2[1])
	if ox < 0 || oy < 0 {
		return 0
	}
	return math.Min(ox, oy)
}

// satIntersects uses the Separating Axis Theorem for two convex polygons.
func satIntersects(a, b Polygon) bool {
	axes := satAxes(a)
	axes = append(axes, satAxes(b)...)
	for _, axis := range axes {
		minA, maxA := project(a, axis)
		minB, maxB := project(b, axis)
		if maxA < minB || maxB < minA {
			return false // separating axis found
		}
	}
	return true
}

// satOverlap returns the minimum overlap depth across all SAT axes.
func satOverlap(a, b Polygon) float64 {
	axes := satAxes(a)
	axes = append(axes, satAxes(b)...)
	minOverlap := math.MaxFloat64
	for _, axis := range axes {
		minA, maxA := project(a, axis)
		minB, maxB := project(b, axis)
		overlap := math.Min(maxA, maxB) - math.Max(minA, minB)
		if overlap <= 0 {
			return 0
		}
		if overlap < minOverlap {
			minOverlap = overlap
		}
	}
	return minOverlap
}

// satAxes returns the face normals for SAT.
func satAxes(p Polygon) []Point {
	n := len(p)
	axes := make([]Point, 0, n)
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		edge := Point{p[j].X - p[i].X, p[j].Y - p[i].Y}
		// perpendicular normal
		normal := Point{-edge.Y, edge.X}
		// normalize
		length := math.Sqrt(normal.X*normal.X + normal.Y*normal.Y)
		if length > 1e-12 {
			axes = append(axes, Point{normal.X / length, normal.Y / length})
		}
	}
	return axes
}

// project projects polygon p onto axis and returns [min, max].
func project(p Polygon, axis Point) (min, max float64) {
	min = p[0].X*axis.X + p[0].Y*axis.Y
	max = min
	for _, v := range p[1:] {
		d := v.X*axis.X + v.Y*axis.Y
		if d < min {
			min = d
		}
		if d > max {
			max = d
		}
	}
	return
}

// generalIntersects handles concave polygons by checking edge intersections and containment.
func generalIntersects(a, b Polygon) bool {
	// Check if any edge of a intersects any edge of b
	for i := 0; i < len(a); i++ {
		j := (i + 1) % len(a)
		for k := 0; k < len(b); k++ {
			l := (k + 1) % len(b)
			if segmentsIntersect(a[i], a[j], b[k], b[l]) {
				return true
			}
		}
	}
	// Check containment: a point of a inside b, or a point of b inside a
	if len(a) > 0 && b.ContainsPoint(a[0]) {
		return true
	}
	if len(b) > 0 && a.ContainsPoint(b[0]) {
		return true
	}
	return false
}

// segmentsIntersect returns true if segment (p1,p2) intersects (p3,p4).
func segmentsIntersect(p1, p2, p3, p4 Point) bool {
	d1 := cross(p4.X-p3.X, p4.Y-p3.Y, p1.X-p3.X, p1.Y-p3.Y)
	d2 := cross(p4.X-p3.X, p4.Y-p3.Y, p2.X-p3.X, p2.Y-p3.Y)
	d3 := cross(p2.X-p1.X, p2.Y-p1.Y, p3.X-p1.X, p3.Y-p1.Y)
	d4 := cross(p2.X-p1.X, p2.Y-p1.Y, p4.X-p1.X, p4.Y-p1.Y)
	if ((d1 > 0 && d2 < 0) || (d1 < 0 && d2 > 0)) &&
		((d3 > 0 && d4 < 0) || (d3 < 0 && d4 > 0)) {
		return true
	}
	if d1 == 0 && onSegment(p3, p4, p1) {
		return true
	}
	if d2 == 0 && onSegment(p3, p4, p2) {
		return true
	}
	if d3 == 0 && onSegment(p1, p2, p3) {
		return true
	}
	if d4 == 0 && onSegment(p1, p2, p4) {
		return true
	}
	return false
}

func cross(ax, ay, bx, by float64) float64 { return ax*by - ay*bx }

func onSegment(p, q, r Point) bool {
	return math.Min(p.X, q.X) <= r.X && r.X <= math.Max(p.X, q.X) &&
		math.Min(p.Y, q.Y) <= r.Y && r.Y <= math.Max(p.Y, q.Y)
}

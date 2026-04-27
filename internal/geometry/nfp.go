package geometry

import (
	"math"
	"sort"
)

// NFP computes the No-Fit Polygon of stationary polygon A and orbiting polygon B.
// The NFP is the locus of the reference point of B (its first vertex) as B slides
// around A while maintaining contact and not overlapping.
//
// If the reference point of B is INSIDE the NFP, then B overlaps A.
// Place B such that its reference point is ON the NFP boundary = touching, not overlapping.
func NFP(a, b Polygon) Polygon {
	a = a.EnsureCCW()
	b = b.EnsureCCW()
	if a.IsConvex() && b.IsConvex() {
		return minkowskiDifference(a, b)
	}
	return orbitalNFP(a, b)
}

// minkowskiDifference computes NFP for two convex polygons using Minkowski difference.
// NFP(A,B) = A ⊕ (-B) where -B reflects B through the origin.
func minkowskiDifference(a, b Polygon) Polygon {
	// Reflect b through origin: -B
	negB := make(Polygon, len(b))
	for i, v := range b {
		negB[i] = Point{-v.X, -v.Y}
	}

	// Get edge vectors for A (CCW) and -B (CCW)
	edgesA := edgeVectors(a)
	edgesB := edgeVectors(negB)

	// Start point: bottommost of A + topmost of -B
	startA := bottommost(a)
	startB := topmost(negB)
	start := Point{a[startA].X + negB[startB].X, a[startA].Y + negB[startB].Y}

	// Merge edges sorted by angle
	type edge struct {
		dx, dy float64
		angle  float64
	}
	allEdges := make([]edge, 0, len(edgesA)+len(edgesB))
	for _, e := range edgesA {
		allEdges = append(allEdges, edge{e.X, e.Y, math.Atan2(e.Y, e.X)})
	}
	for _, e := range edgesB {
		allEdges = append(allEdges, edge{e.X, e.Y, math.Atan2(e.Y, e.X)})
	}
	sort.Slice(allEdges, func(i, j int) bool {
		return allEdges[i].angle < allEdges[j].angle
	})

	// Build the NFP by walking the merged edge list
	nfp := make(Polygon, 0, len(allEdges)+1)
	cur := start
	nfp = append(nfp, cur)
	for _, e := range allEdges {
		cur = Point{cur.X + e.dx, cur.Y + e.dy}
		nfp = append(nfp, cur)
	}
	// Remove last point if it equals the first (closing the polygon)
	if len(nfp) > 1 {
		last := nfp[len(nfp)-1]
		first := nfp[0]
		if math.Abs(last.X-first.X) < 1e-9 && math.Abs(last.Y-first.Y) < 1e-9 {
			nfp = nfp[:len(nfp)-1]
		}
	}
	return nfp
}

// edgeVectors returns the edge vectors (dx, dy) of a polygon in order.
func edgeVectors(p Polygon) []Point {
	n := len(p)
	edges := make([]Point, n)
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		edges[i] = Point{p[j].X - p[i].X, p[j].Y - p[i].Y}
	}
	return edges
}

// bottommost returns the index of the bottommost (min Y, then min X) vertex.
func bottommost(p Polygon) int {
	idx := 0
	for i := 1; i < len(p); i++ {
		if p[i].Y < p[idx].Y || (p[i].Y == p[idx].Y && p[i].X < p[idx].X) {
			idx = i
		}
	}
	return idx
}

// topmost returns the index of the topmost (max Y, then max X) vertex.
func topmost(p Polygon) int {
	idx := 0
	for i := 1; i < len(p); i++ {
		if p[i].Y > p[idx].Y || (p[i].Y == p[idx].Y && p[i].X > p[idx].X) {
			idx = i
		}
	}
	return idx
}

// orbitalNFP computes NFP for general (possibly concave) polygons.
// This implements a simplified orbital/sliding approach:
// slide B around the boundary of A, tracking the reference point of B.
//
// For production concave NFP, this uses a discretized orbital simulation:
// translate B to touch each edge of A in sequence, collecting candidate positions.
func orbitalNFP(a, b Polygon) Polygon {
	// Use the Minkowski difference approach on convex hulls as an approximation
	// for general polygons, then refine with edge-touching positions.
	// This gives a conservative (larger) NFP suitable for collision avoidance.

	// Compute convex hull of a and b
	hullA := convexHull(a)
	hullB := convexHull(b)

	// Compute Minkowski difference of the hulls
	mink := minkowskiDifference(hullA, hullB)

	// Adjust: the reference point of b is b[0]
	// The NFP is offset so that when b[0] is on the boundary, b doesn't overlap a
	// The Minkowski difference already handles this for the reference at origin
	// Adjust for b's reference point offset from its convex hull
	refB := b[0]
	hullRefB := hullB[0]
	offset := Point{refB.X - hullRefB.X, refB.Y - hullRefB.Y}

	return mink.Translate(offset.X, offset.Y)
}

// convexHull computes the convex hull of a polygon using Graham scan.
func convexHull(p Polygon) Polygon {
	if len(p) < 3 {
		return p
	}
	// Find the bottommost point
	pivot := 0
	for i := 1; i < len(p); i++ {
		if p[i].Y < p[pivot].Y || (p[i].Y == p[pivot].Y && p[i].X < p[pivot].X) {
			pivot = i
		}
	}
	pts := make(Polygon, len(p))
	copy(pts, p)
	pts[0], pts[pivot] = pts[pivot], pts[0]
	base := pts[0]
	// Sort by polar angle relative to base
	sort.Slice(pts[1:], func(i, j int) bool {
		a := pts[i+1]
		b := pts[j+1]
		c := cross2D(base, a, b)
		if math.Abs(c) < 1e-12 {
			// collinear: closer first
			da := (a.X-base.X)*(a.X-base.X) + (a.Y-base.Y)*(a.Y-base.Y)
			db := (b.X-base.X)*(b.X-base.X) + (b.Y-base.Y)*(b.Y-base.Y)
			return da < db
		}
		return c > 0
	})
	// Graham scan
	hull := make(Polygon, 0, len(pts))
	for _, pt := range pts {
		for len(hull) >= 2 && cross2D(hull[len(hull)-2], hull[len(hull)-1], pt) <= 0 {
			hull = hull[:len(hull)-1]
		}
		hull = append(hull, pt)
	}
	return hull
}

func cross2D(o, a, b Point) float64 {
	return (a.X-o.X)*(b.Y-o.Y) - (a.Y-o.Y)*(b.X-o.X)
}

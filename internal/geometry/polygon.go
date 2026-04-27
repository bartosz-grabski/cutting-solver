package geometry

import "math"

// Point is a 2D point.
type Point struct{ X, Y float64 }

// Polygon is a list of vertices in counter-clockwise (CCW) winding order.
// The polygon is assumed to be closed (last vertex connects to first).
type Polygon []Point

// BoundingBox returns [minX, minY, maxX, maxY].
func (p Polygon) BoundingBox() [4]float64 {
	if len(p) == 0 {
		return [4]float64{}
	}
	minX, minY := p[0].X, p[0].Y
	maxX, maxY := p[0].X, p[0].Y
	for _, v := range p[1:] {
		if v.X < minX {
			minX = v.X
		}
		if v.Y < minY {
			minY = v.Y
		}
		if v.X > maxX {
			maxX = v.X
		}
		if v.Y > maxY {
			maxY = v.Y
		}
	}
	return [4]float64{minX, minY, maxX, maxY}
}

// Area returns the signed area using the shoelace formula.
// Positive = CCW, negative = CW.
func (p Polygon) Area() float64 {
	n := len(p)
	if n < 3 {
		return 0
	}
	sum := 0.0
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		sum += p[i].X * p[j].Y
		sum -= p[j].X * p[i].Y
	}
	return sum / 2
}

// AbsArea returns the absolute area.
func (p Polygon) AbsArea() float64 {
	a := p.Area()
	if a < 0 {
		return -a
	}
	return a
}

// Centroid returns the centroid of the polygon.
func (p Polygon) Centroid() Point {
	n := len(p)
	if n == 0 {
		return Point{}
	}
	cx, cy, area := 0.0, 0.0, 0.0
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		cross := p[i].X*p[j].Y - p[j].X*p[i].Y
		cx += (p[i].X + p[j].X) * cross
		cy += (p[i].Y + p[j].Y) * cross
		area += cross
	}
	area /= 2
	if math.Abs(area) < 1e-12 {
		// degenerate — return average of vertices
		cx, cy = 0, 0
		for _, v := range p {
			cx += v.X
			cy += v.Y
		}
		return Point{cx / float64(n), cy / float64(n)}
	}
	cx /= 6 * area
	cy /= 6 * area
	return Point{cx, cy}
}

// ContainsPoint reports whether point q is strictly inside p using ray casting.
func (p Polygon) ContainsPoint(q Point) bool {
	n := len(p)
	inside := false
	j := n - 1
	for i := 0; i < n; i++ {
		xi, yi := p[i].X, p[i].Y
		xj, yj := p[j].X, p[j].Y
		if ((yi > q.Y) != (yj > q.Y)) &&
			(q.X < (xj-xi)*(q.Y-yi)/(yj-yi)+xi) {
			inside = !inside
		}
		j = i
	}
	return inside
}

// Translate returns a new polygon shifted by (dx, dy).
func (p Polygon) Translate(dx, dy float64) Polygon {
	out := make(Polygon, len(p))
	for i, v := range p {
		out[i] = Point{v.X + dx, v.Y + dy}
	}
	return out
}

// Rotate returns a new polygon rotated by angle degrees around the origin.
func (p Polygon) Rotate(degrees float64) Polygon {
	rad := degrees * math.Pi / 180
	cos, sin := math.Cos(rad), math.Sin(rad)
	out := make(Polygon, len(p))
	for i, v := range p {
		out[i] = Point{
			X: v.X*cos - v.Y*sin,
			Y: v.X*sin + v.Y*cos,
		}
	}
	return out
}

// Mirror returns a new polygon mirrored horizontally (x = -x).
func (p Polygon) Mirror() Polygon {
	out := make(Polygon, len(p))
	for i, v := range p {
		out[i] = Point{-v.X, v.Y}
	}
	return out
}

// EnsureCCW returns the polygon in CCW winding. If it is CW, reverses it.
func (p Polygon) EnsureCCW() Polygon {
	if p.Area() < 0 {
		out := make(Polygon, len(p))
		for i, v := range p {
			out[len(p)-1-i] = v
		}
		return out
	}
	return p
}

// IsConvex reports whether the polygon is convex.
func (p Polygon) IsConvex() bool {
	n := len(p)
	if n < 3 {
		return false
	}
	sign := 0
	for i := 0; i < n; i++ {
		o := p[i]
		a := p[(i+1)%n]
		b := p[(i+2)%n]
		cross := (a.X-o.X)*(b.Y-o.Y) - (a.Y-o.Y)*(b.X-o.X)
		if cross > 1e-9 {
			if sign < 0 {
				return false
			}
			sign = 1
		} else if cross < -1e-9 {
			if sign > 0 {
				return false
			}
			sign = -1
		}
	}
	return true
}

// FromVertices converts [][2]float64 (from model) to Polygon.
func FromVertices(verts [][2]float64) Polygon {
	p := make(Polygon, len(verts))
	for i, v := range verts {
		p[i] = Point{v[0], v[1]}
	}
	return p
}

// ToVertices converts Polygon to [][2]float64.
func (p Polygon) ToVertices() [][2]float64 {
	out := make([][2]float64, len(p))
	for i, v := range p {
		out[i] = [2]float64{v.X, v.Y}
	}
	return out
}

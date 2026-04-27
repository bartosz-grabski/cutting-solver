package geometry

import "math"

// OvalToPolygon tessellates an ellipse/arc into a polygon with `resolution` vertices.
// rx, ry are the semi-axes; startAngle and endAngle are in degrees.
// The result is in CCW winding.
func OvalToPolygon(rx, ry, startAngle, endAngle float64, resolution int) Polygon {
	if resolution < 3 {
		resolution = 3
	}
	start := startAngle * math.Pi / 180
	end := endAngle * math.Pi / 180
	span := end - start
	pts := make(Polygon, resolution)
	for i := 0; i < resolution; i++ {
		t := start + span*float64(i)/float64(resolution)
		pts[i] = Point{
			X: rx * math.Cos(t),
			Y: ry * math.Sin(t),
		}
	}
	// Ensure CCW
	return pts.EnsureCCW()
}

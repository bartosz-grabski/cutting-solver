package model

import (
	"encoding/json"
	"fmt"
)

// Shape is a discriminated union: type = "polygon" | "oval"
type Shape interface {
	ShapeType() string
	Validate() error
}

// PolygonShape holds a list of [x,y] vertices (CCW winding, float64)
type PolygonShape struct {
	Vertices [][2]float64 `json:"vertices"` // minimum 3 points
}

func (p *PolygonShape) ShapeType() string { return "polygon" }
func (p *PolygonShape) Validate() error {
	if len(p.Vertices) < 3 {
		return fmt.Errorf("polygon must have at least 3 vertices")
	}
	return nil
}

// OvalShape describes an ellipse or arc
type OvalShape struct {
	RadiusX    float64 `json:"radius_x"`    // > 0
	RadiusY    float64 `json:"radius_y"`    // > 0
	StartAngle float64 `json:"start_angle"` // degrees, default 0
	EndAngle   float64 `json:"end_angle"`   // degrees, default 360
}

func (o *OvalShape) ShapeType() string { return "oval" }
func (o *OvalShape) Validate() error {
	if o.RadiusX <= 0 || o.RadiusY <= 0 {
		return fmt.Errorf("oval radii must be positive")
	}
	if o.EndAngle <= o.StartAngle {
		return fmt.Errorf("end_angle must be greater than start_angle")
	}
	return nil
}

// shapeWrapper is used for two-pass JSON unmarshalling
type shapeWrapper struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"-"`
}

// UnmarshalShapeJSON unmarshals a JSON object with "type" discriminator into a Shape.
// The JSON must have a top-level "type" field of "polygon" or "oval".
// All other fields are the shape-specific data.
func UnmarshalShapeJSON(data []byte) (Shape, error) {
	var w struct {
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &w); err != nil {
		return nil, fmt.Errorf("shape: %w", err)
	}
	switch w.Type {
	case "polygon":
		var s PolygonShape
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		return &s, s.Validate()
	case "oval":
		var s OvalShape
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, err
		}
		if s.EndAngle == 0 && s.StartAngle == 0 {
			s.EndAngle = 360 // sensible default
		}
		return &s, s.Validate()
	default:
		return nil, fmt.Errorf("unknown shape type: %q", w.Type)
	}
}

// MarshalShapeJSON marshals a Shape to JSON, injecting the "type" field.
func MarshalShapeJSON(s Shape) ([]byte, error) {
	// Marshal the concrete value, then inject "type"
	raw, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	typeBytes, _ := json.Marshal(s.ShapeType())
	m["type"] = typeBytes
	return json.Marshal(m)
}

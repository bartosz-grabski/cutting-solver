package model

import (
	"encoding/json"
	"fmt"
)

// CutPiece is a piece to be cut from stock material.
type CutPiece struct {
	ID               string          `json:"id"`
	Shape            Shape           `json:"-"` // populated by custom unmarshal
	Quantity         int             `json:"quantity"`          // how many to cut; default 1
	Priority         int             `json:"priority"`          // higher = place first
	AllowedRotations []int           `json:"allowed_rotations"` // degrees, e.g. [0,90,180,270]; nil = [0]
	CanMirror        bool            `json:"can_mirror"`
	ShapeRaw         json.RawMessage `json:"shape"`
}

func (p *CutPiece) UnmarshalJSON(data []byte) error {
	type alias CutPiece
	aux := &struct {
		*alias
		ShapeRaw json.RawMessage `json:"shape"`
	}{alias: (*alias)(p)}
	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	p.ShapeRaw = aux.ShapeRaw
	if len(p.ShapeRaw) > 0 {
		s, err := UnmarshalShapeJSON(p.ShapeRaw)
		if err != nil {
			return fmt.Errorf("piece %q shape: %w", p.ID, err)
		}
		p.Shape = s
	}
	if p.Quantity == 0 {
		p.Quantity = 1
	}
	if len(p.AllowedRotations) == 0 {
		p.AllowedRotations = []int{0}
	}
	return nil
}

func (p CutPiece) MarshalJSON() ([]byte, error) {
	type alias CutPiece
	shapeRaw, err := MarshalShapeJSON(p.Shape)
	if err != nil {
		return nil, err
	}
	return json.Marshal(&struct {
		alias
		Shape json.RawMessage `json:"shape"`
	}{
		alias: (alias)(p),
		Shape: shapeRaw,
	})
}

func (p *CutPiece) Validate() error {
	if p.ID == "" {
		return fmt.Errorf("piece id is required")
	}
	if p.Shape == nil {
		return fmt.Errorf("piece %q: shape is required", p.ID)
	}
	if p.Quantity < 1 {
		return fmt.Errorf("piece %q: quantity must be >= 1", p.ID)
	}
	return p.Shape.Validate()
}

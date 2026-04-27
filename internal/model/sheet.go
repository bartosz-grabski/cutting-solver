package model

import "fmt"

// StockSheet describes a rectangular sheet of material.
type StockSheet struct {
	ID       string  `json:"id"`
	Width    float64 `json:"width"`              // > 0
	Height   float64 `json:"height"`             // > 0
	Material string  `json:"material,omitempty"`
	Quantity int     `json:"quantity"` // how many of this sheet are available; 0 = unlimited
}

func (s *StockSheet) Validate() error {
	if s.Width <= 0 {
		return fmt.Errorf("sheet %q: width must be positive", s.ID)
	}
	if s.Height <= 0 {
		return fmt.Errorf("sheet %q: height must be positive", s.ID)
	}
	return nil
}

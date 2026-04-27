package model

import (
	"encoding/json"
	"fmt"
)

// SolverParams controls solver behavior.
type SolverParams struct {
	TimeoutSecs    float64 `json:"timeout_secs"`    // wall-clock budget; 0 = no limit
	KerfWidth      float64 `json:"kerf_width"`      // blade/laser width offset in same units
	RotationSteps  int     `json:"rotation_steps"`  // global default rotation granularity (ignored if piece has AllowedRotations)
	AllowMirroring bool    `json:"allow_mirroring"`
	Objective      string  `json:"objective"` // "minimize_sheets" | "maximize_utilization" | "minimize_remnant"
	MaxSheets      int     `json:"max_sheets"` // 0 = unlimited
}

func (p *SolverParams) SetDefaults() {
	if p.Objective == "" {
		p.Objective = "minimize_sheets"
	}
	if p.RotationSteps == 0 {
		p.RotationSteps = 4
	}
}

func (p *SolverParams) Validate() error {
	switch p.Objective {
	case "", "minimize_sheets", "maximize_utilization", "minimize_remnant":
	default:
		return fmt.Errorf("unknown objective: %q", p.Objective)
	}
	if p.KerfWidth < 0 {
		return fmt.Errorf("kerf_width must be >= 0")
	}
	return nil
}

// Region is an axis-aligned rectangular region on a sheet (e.g., no-cut zone).
type Region struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// CuttingProfile groups sheet + optional excluded regions.
type CuttingProfile struct {
	Sheet           StockSheet `json:"sheet"`
	ExcludedRegions []Region   `json:"excluded_regions,omitempty"`
}

// SolveRequest is the top-level request body for POST /v1/solve.
type SolveRequest struct {
	Profiles        []CuttingProfile `json:"profiles"`
	Pieces          []CutPiece       `json:"pieces"`
	Params          SolverParams     `json:"params"`
	FixedPlacements []Placement      `json:"fixed_placements,omitempty"`
}

func (r *SolveRequest) Validate() error {
	if len(r.Profiles) == 0 {
		return fmt.Errorf("at least one cutting profile is required")
	}
	for i, p := range r.Profiles {
		if err := p.Sheet.Validate(); err != nil {
			return fmt.Errorf("profile[%d]: %w", i, err)
		}
	}
	if len(r.Pieces) == 0 {
		return fmt.Errorf("at least one piece is required")
	}
	for i := range r.Pieces {
		if err := r.Pieces[i].Validate(); err != nil {
			return fmt.Errorf("piece[%d]: %w", i, err)
		}
	}
	return r.Params.Validate()
}

// SolveMetrics tracks solver performance statistics.
type SolveMetrics struct {
	SolveTimeMS    int64   `json:"solve_time_ms"`
	SheetsUsed     int     `json:"sheets_used"`
	TotalPieces    int     `json:"total_pieces"`
	PlacedPieces   int     `json:"placed_pieces"`
	UnplacedPieces int     `json:"unplaced_pieces"`
	UtilizationPct float64 `json:"utilization_pct"` // 0–100
}

// SolveResult is the response body for POST /v1/solve.
type SolveResult struct {
	Status     string       `json:"status"` // "ok" | "partial" | "infeasible"
	Placements []Placement  `json:"placements"`
	Remnants   []Remnant    `json:"remnants"`
	Metrics    SolveMetrics `json:"metrics"`
	Warnings   []string     `json:"warnings,omitempty"`
}

// UnplacedPiece describes a piece that could not be placed.
type UnplacedPiece struct {
	PieceID string `json:"piece_id"`
	Reason  string `json:"reason"`
}

// Ensure json round-trip works for SolveRequest by implementing custom piece unmarshal.
// (CutPiece already has custom UnmarshalJSON so this is just a compile check type alias.)
var _ json.Unmarshaler = (*CutPiece)(nil)

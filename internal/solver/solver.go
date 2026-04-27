package solver

import (
	"context"
	"fmt"
	"time"

	"github.com/bgrabski/cutting-solver/internal/model"
)

// Solve runs the full cutting solver pipeline.
// It respects the context deadline for timeout.
func Solve(ctx context.Context, req *model.SolveRequest) (*model.SolveResult, error) {
	start := time.Now()

	req.Params.SetDefaults()
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// Set timeout from params if no deadline already set
	if req.Params.TimeoutSecs > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(req.Params.TimeoutSecs*float64(time.Second)))
		defer cancel()
	}

	// Create placer
	placer := NewPlacer(req.Params, req.Profiles)

	// Load fixed placements as immovable obstacles
	if len(req.FixedPlacements) > 0 {
		LoadFixedPlacements(placer, req.FixedPlacements, req.Pieces)
	}

	// Order pieces
	ordered := OrderPieces(req.Pieces)

	// Expand pieces by quantity
	type pieceInstance struct {
		piece    model.CutPiece
		instance int
	}
	var instances []pieceInstance
	totalPieces := 0
	for _, p := range ordered {
		for i := 0; i < p.Quantity; i++ {
			inst := p
			inst.ID = fmt.Sprintf("%s#%d", p.ID, i)
			instances = append(instances, pieceInstance{piece: inst, instance: i})
			totalPieces++
		}
	}

	var placements []model.Placement
	var warnings []string
	unplacedCount := 0

	for _, inst := range instances {
		// Check context deadline
		select {
		case <-ctx.Done():
			warnings = append(warnings, fmt.Sprintf("timeout: %d pieces unplaced", totalPieces-len(placements)))
			goto done
		default:
		}

		placed := tryAllRotations(placer, &inst.piece, req.Params)
		if placed != nil {
			placements = append(placements, *placed)
		} else {
			unplacedCount++
			warnings = append(warnings, fmt.Sprintf("piece %q could not be placed", inst.piece.ID))
		}
	}

done:
	// Compute remnants
	remnants := ComputeRemnants(placer.Sheets())

	// Compute metrics
	sheetsUsed := placer.SheetsUsed()

	totalArea := 0.0
	for _, s := range placer.Sheets() {
		totalArea += s.sheet.Width * s.sheet.Height
	}
	usedArea := 0.0
	for _, s := range placer.Sheets() {
		for _, pp := range s.placements {
			usedArea += pp.polygon.AbsArea()
		}
	}
	utilizationPct := 0.0
	if totalArea > 0 {
		utilizationPct = usedArea / totalArea * 100
	}

	status := "ok"
	if unplacedCount > 0 && len(placements) == 0 {
		status = "infeasible"
	} else if unplacedCount > 0 {
		status = "partial"
	}

	elapsed := time.Since(start)

	return &model.SolveResult{
		Status:     status,
		Placements: placements,
		Remnants:   remnants,
		Metrics: model.SolveMetrics{
			SolveTimeMS:    elapsed.Milliseconds(),
			SheetsUsed:     sheetsUsed,
			TotalPieces:    totalPieces,
			PlacedPieces:   len(placements),
			UnplacedPieces: unplacedCount,
			UtilizationPct: utilizationPct,
		},
		Warnings: warnings,
	}, nil
}

// tryAllRotations tries all allowed rotations (and mirroring) for a piece
// and returns the best placement, or nil if none fit.
func tryAllRotations(placer *Placer, piece *model.CutPiece, params model.SolverParams) *model.Placement {
	rotations := piece.AllowedRotations
	if len(rotations) == 0 {
		rotations = []int{0}
	}

	for _, rot := range rotations {
		placement := placer.PlacePiece(piece, float64(rot), false)
		if placement != nil {
			return placement
		}
		if params.AllowMirroring || piece.CanMirror {
			placement = placer.PlacePiece(piece, float64(rot), true)
			if placement != nil {
				return placement
			}
		}
	}
	return nil
}

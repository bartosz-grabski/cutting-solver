package geometry_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/bgrabski/cutting-solver/internal/model"
	"github.com/bgrabski/cutting-solver/internal/solver"
)

func loadFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("fixtures", name))
	if err != nil {
		t.Fatalf("load fixture %s: %v", name, err)
	}
	return data
}

func TestSolveResultShape(t *testing.T) {
	data := loadFixture(t, "basic_solve.json")
	var req model.SolveRequest
	if err := json.Unmarshal(data, &req); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	result, err := solver.Solve(context.Background(), &req)
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}

	if result.Status == "" {
		t.Error("SolveResult.Status must not be empty")
	}
	if result.Metrics.SheetsUsed < 0 {
		t.Error("Metrics.SheetsUsed must be >= 0")
	}
	if result.Metrics.PlacedPieces < 0 {
		t.Error("Metrics.PlacedPieces must be >= 0")
	}
	if result.Metrics.UnplacedPieces < 0 {
		t.Error("Metrics.UnplacedPieces must be >= 0")
	}
	total := result.Metrics.PlacedPieces + result.Metrics.UnplacedPieces
	if total != result.Metrics.TotalPieces {
		t.Errorf("PlacedPieces(%d) + UnplacedPieces(%d) != TotalPieces(%d)",
			result.Metrics.PlacedPieces, result.Metrics.UnplacedPieces, result.Metrics.TotalPieces)
	}
}

func TestSolveAllPiecesPlaced(t *testing.T) {
	data := loadFixture(t, "basic_solve.json")
	var req model.SolveRequest
	if err := json.Unmarshal(data, &req); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	result, err := solver.Solve(context.Background(), &req)
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}

	if result.Status != "ok" {
		t.Errorf("expected status 'ok', got %q (warnings: %v)", result.Status, result.Warnings)
	}
	if result.Metrics.PlacedPieces != result.Metrics.TotalPieces {
		t.Errorf("expected all %d pieces placed, got %d", result.Metrics.TotalPieces, result.Metrics.PlacedPieces)
	}
	if len(result.Placements) != result.Metrics.TotalPieces {
		t.Errorf("len(Placements)=%d does not match TotalPieces=%d", len(result.Placements), result.Metrics.TotalPieces)
	}
}

func TestSolveProducesRemnants(t *testing.T) {
	data := loadFixture(t, "basic_solve.json")
	var req model.SolveRequest
	if err := json.Unmarshal(data, &req); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	result, err := solver.Solve(context.Background(), &req)
	if err != nil {
		t.Fatalf("Solve: %v", err)
	}

	if len(result.Remnants) == 0 {
		t.Error("expected at least one remnant after placing pieces")
	}
	for i, r := range result.Remnants {
		if r.Area < 0 {
			t.Errorf("remnant[%d].Area is negative: %f", i, r.Area)
		}
	}
}

func TestSolveContextCancellation(t *testing.T) {
	data := loadFixture(t, "basic_solve.json")
	var req model.SolveRequest
	if err := json.Unmarshal(data, &req); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	result, err := solver.Solve(ctx, &req)
	// Solver may return partial result or honour cancellation; either is fine.
	// It must not panic and must return a non-nil result or a clear error.
	if err != nil {
		return // acceptable
	}
	if result == nil {
		t.Fatal("Solve returned nil result without error")
	}
}

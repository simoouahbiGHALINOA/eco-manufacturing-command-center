package commandcenter

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestAssessWorkCellsCalculatesOEEAndRanksRisks(t *testing.T) {
	asOf := time.Date(2026, 12, 9, 8, 0, 0, 0, time.UTC)
	assessments, err := AssessWorkCells([]WorkCell{
		{
			ID: "line-b", Name: "Packaging", PlannedMinutes: 480, DowntimeMinutes: 60,
			IdealUnitsPerMinute: 2, TotalUnits: 756, GoodUnits: 720,
			MaintenanceDue: asOf.Add(24 * time.Hour),
		},
		{
			ID: "line-a", Name: "Assembly", PlannedMinutes: 480, DowntimeMinutes: 480,
			IdealUnitsPerMinute: 1.5, MaintenanceDue: asOf.Add(-time.Hour),
		},
		{
			ID: "line-c", Name: "Finishing", PlannedMinutes: 480, DowntimeMinutes: 180,
			IdealUnitsPerMinute: 1, TotalUnits: 100, GoodUnits: 80,
			MaintenanceDue: asOf.Add(48 * time.Hour),
		},
	}, asOf)
	if err != nil {
		t.Fatal(err)
	}
	if len(assessments) != 3 || assessments[0].CellID != "line-a" || assessments[0].State != StateMaintenanceDue {
		t.Fatalf("assessments not risk-ranked: %#v", assessments)
	}
	if assessments[1].CellID != "line-c" || assessments[1].State != StateBottleneck {
		t.Fatalf("low-performing cell was not ranked before running cells: %#v", assessments)
	}
	healthy := assessments[2]
	if healthy.CellID != "line-b" || math.Abs(healthy.Availability-0.875) > 1e-9 ||
		math.Abs(healthy.Performance-0.9) > 1e-9 ||
		math.Abs(healthy.Quality-(720.0/756.0)) > 1e-9 ||
		math.Abs(healthy.OEE-0.75) > 1e-9 || healthy.ExpectedCapacity != 840 {
		t.Fatalf("unexpected OEE assessment: %#v", healthy)
	}
	if assessments[1].RecommendedAction == "" {
		t.Fatalf("low-performing cell has no recommendation: %#v", assessments[1])
	}
}

func TestAssessWorkCellsRejectsImpossibleProductionSnapshots(t *testing.T) {
	asOf := time.Date(2026, 12, 9, 8, 0, 0, 0, time.UTC)
	_, err := AssessWorkCells([]WorkCell{{
		ID: "line-a", Name: "Assembly", PlannedMinutes: 60,
		IdealUnitsPerMinute: math.Inf(1), MaintenanceDue: asOf,
	}}, asOf)
	if !errors.Is(err, ErrInvalidProductionData) {
		t.Fatalf("AssessWorkCells() error = %v, want invalid production data", err)
	}
	_, err = AssessWorkCells(nil, time.Time{})
	if !errors.Is(err, ErrInvalidProductionData) {
		t.Fatalf("zero-time AssessWorkCells() error = %v, want invalid production data", err)
	}
}

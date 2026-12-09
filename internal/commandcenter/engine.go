package commandcenter

import (
	"errors"
	"math"
	"sort"
	"time"
)

var ErrInvalidProductionData = errors.New("invalid production data")

const (
	StateMaintenanceDue = "maintenance-due"
	StateStopped        = "stopped"
	StateBottleneck     = "bottleneck"
	StateRunning        = "running"
)

type WorkCell struct {
	ID                  string
	Name                string
	PlannedMinutes      int
	DowntimeMinutes     int
	IdealUnitsPerMinute float64
	TotalUnits          int
	GoodUnits           int
	MaintenanceDue      time.Time
}

type CellAssessment struct {
	CellID            string
	Name              string
	State             string
	Availability      float64
	Performance       float64
	Quality           float64
	OEE               float64
	ExpectedCapacity  int
	RecommendedAction string
}

func AssessWorkCells(cells []WorkCell, asOf time.Time) ([]CellAssessment, error) {
	if asOf.IsZero() {
		return nil, ErrInvalidProductionData
	}

	assessments := make([]CellAssessment, 0, len(cells))
	seen := make(map[string]bool)
	for _, cell := range cells {
		if cell.ID == "" || cell.Name == "" || seen[cell.ID] ||
			cell.PlannedMinutes <= 0 || cell.DowntimeMinutes < 0 ||
			cell.DowntimeMinutes > cell.PlannedMinutes ||
			cell.IdealUnitsPerMinute <= 0 || math.IsNaN(cell.IdealUnitsPerMinute) ||
			math.IsInf(cell.IdealUnitsPerMinute, 0) || cell.TotalUnits < 0 ||
			cell.GoodUnits < 0 || cell.GoodUnits > cell.TotalUnits ||
			cell.MaintenanceDue.IsZero() {
			return nil, ErrInvalidProductionData
		}
		seen[cell.ID] = true

		runMinutes := cell.PlannedMinutes - cell.DowntimeMinutes
		if runMinutes == 0 && cell.TotalUnits > 0 {
			return nil, ErrInvalidProductionData
		}
		availability := float64(runMinutes) / float64(cell.PlannedMinutes)
		performance := 0.0
		expectedUnits := float64(runMinutes) * cell.IdealUnitsPerMinute
		maxInt := float64(int(^uint(0) >> 1))
		if expectedUnits >= maxInt {
			return nil, ErrInvalidProductionData
		}
		expectedCapacity := int(math.Floor(expectedUnits))
		if expectedUnits > 0 {
			performance = math.Min(1, float64(cell.TotalUnits)/expectedUnits)
		}
		quality := 0.0
		if cell.TotalUnits > 0 {
			quality = float64(cell.GoodUnits) / float64(cell.TotalUnits)
		}
		oee := availability * performance * quality

		state := StateRunning
		recommendation := "continue routine monitoring"
		switch {
		case !cell.MaintenanceDue.After(asOf):
			state = StateMaintenanceDue
			recommendation = "schedule a maintenance inspection"
		case runMinutes == 0:
			state = StateStopped
			recommendation = "investigate the work-cell stoppage"
		case oee < 0.60:
			state = StateBottleneck
			recommendation = "review downtime, cycle rate, and quality losses"
		}
		assessments = append(assessments, CellAssessment{
			CellID:            cell.ID,
			Name:              cell.Name,
			State:             state,
			Availability:      availability,
			Performance:       performance,
			Quality:           quality,
			OEE:               oee,
			ExpectedCapacity:  expectedCapacity,
			RecommendedAction: recommendation,
		})
	}

	sort.Slice(assessments, func(i, j int) bool {
		left, right := stateRank(assessments[i].State), stateRank(assessments[j].State)
		if left != right {
			return left < right
		}
		if assessments[i].OEE != assessments[j].OEE {
			return assessments[i].OEE < assessments[j].OEE
		}
		return assessments[i].CellID < assessments[j].CellID
	})
	return assessments, nil
}

func stateRank(state string) int {
	switch state {
	case StateMaintenanceDue:
		return 0
	case StateStopped:
		return 1
	case StateBottleneck:
		return 2
	default:
		return 3
	}
}

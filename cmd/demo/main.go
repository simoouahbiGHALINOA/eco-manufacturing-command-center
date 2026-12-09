package main

import (
	"fmt"
	"log"
	"time"

	"github.com/simoouahbiGHALINOA/eco-manufacturing-command-center/internal/commandcenter"
)

func main() {
	now := time.Date(2026, 12, 9, 8, 0, 0, 0, time.UTC)
	assessments, err := commandcenter.AssessWorkCells([]commandcenter.WorkCell{
		{
			ID: "cell-cut", Name: "Cutting", PlannedMinutes: 480, DowntimeMinutes: 25,
			IdealUnitsPerMinute: 2.4, TotalUnits: 980, GoodUnits: 961,
			MaintenanceDue: now.Add(72 * time.Hour),
		},
		{
			ID: "cell-pack", Name: "Packaging", PlannedMinutes: 480, DowntimeMinutes: 110,
			IdealUnitsPerMinute: 1.8, TotalUnits: 540, GoodUnits: 514,
			MaintenanceDue: now.Add(-6 * time.Hour),
		},
	}, now)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Manufacturing shift board (synthetic data):")
	for _, cell := range assessments {
		fmt.Printf("- cell=%s state=%s oee=%.1f%% capacity=%d next=%s\n",
			cell.Name, cell.State, cell.OEE*100, cell.ExpectedCapacity, cell.RecommendedAction)
	}
}

package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-manufacturing-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "job", Priority: 5},
		{ID: "secondary", Action: "job", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Manufacturing operations: %v\n", result.Accepted)
}

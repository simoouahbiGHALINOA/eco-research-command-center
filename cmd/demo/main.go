package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-research-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "measurement", Priority: 5},
		{ID: "secondary", Action: "measurement", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Research operations: %v\n", result.Accepted)
}

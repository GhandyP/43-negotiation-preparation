package main

import (
	"context"
	"log"
	"os"

	"github.com/GhandyP/adk-go-enterprise-cookbook/internal/adkhelper"
)

func main() {
	if err := adkhelper.Run(
		context.Background(),
		os.Args[1:],
		"case_43_negotiation_preparation",
		"A text-only starting point for negotiation preparation.",
		"Prepare a negotiation brief from the facts and constraints supplied by the user. Separate evidence, assumptions, BATNA, scenarios, and questions; do not approve concessions.",
	); err != nil {
		log.Fatal(err)
	}
}

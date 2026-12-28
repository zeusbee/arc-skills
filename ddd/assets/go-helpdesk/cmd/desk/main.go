package main

import (
	"context"
	"log"
	"os"

	"example.com/ddd/helpdesk/internal/intake/application"
	"example.com/ddd/helpdesk/internal/intake/domain"
	"example.com/ddd/helpdesk/internal/intake/infrastructure/memory"
	"example.com/ddd/helpdesk/internal/intake/interfaces/cli"
)

func main() {
	ticket, err := domain.Open("case-42")
	if err != nil {
		log.Fatal(err)
	}
	service := application.NewClaimService(memory.NewTickets(ticket))
	if err := cli.Run(context.Background(), os.Args[1:], os.Stdout, service); err != nil {
		log.Fatal(err)
	}
}

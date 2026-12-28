package application

import (
	"context"

	"example.com/ddd/helpdesk/internal/intake/domain"
)

type ClaimCommand struct {
	TicketID string
	AgentID  string
}

type ClaimResult struct {
	TicketID string
	Owner    string
}

type ClaimService struct {
	tickets domain.TicketRepository
}

func NewClaimService(tickets domain.TicketRepository) ClaimService {
	return ClaimService{tickets: tickets}
}

func (service ClaimService) Claim(ctx context.Context, command ClaimCommand) (ClaimResult, error) {
	claimed, err := service.tickets.Update(ctx, domain.TicketID(command.TicketID), func(current domain.Ticket) (domain.Ticket, error) {
		return current.Claim(domain.AgentID(command.AgentID))
	})
	if err != nil {
		return ClaimResult{}, err
	}
	return ClaimResult{TicketID: string(claimed.ID()), Owner: string(claimed.Owner())}, nil
}

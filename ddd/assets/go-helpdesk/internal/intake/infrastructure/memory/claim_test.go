package memory_test

import (
	"context"
	"errors"
	"testing"

	"example.com/ddd/helpdesk/internal/intake/application"
	"example.com/ddd/helpdesk/internal/intake/domain"
	"example.com/ddd/helpdesk/internal/intake/infrastructure/memory"
)

func newTickets(test *testing.T) *memory.Tickets {
	test.Helper()
	ticket, err := domain.Open("case-42")
	if err != nil {
		test.Fatal(err)
	}
	return memory.NewTickets(ticket)
}

func TestRejectedCommandsDoNotClaim(test *testing.T) {
	service := application.NewClaimService(newTickets(test))
	ctx := context.Background()
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	for _, check := range []struct {
		ctx   context.Context
		id    string
		agent string
		want  error
	}{
		{canceled, "case-42", "loser", context.Canceled},
		{ctx, "missing", "loser", domain.ErrTicketNotFound},
		{ctx, "case-42", "", domain.ErrMissingAgent},
	} {
		if _, err := service.Claim(check.ctx, application.ClaimCommand{TicketID: check.id, AgentID: check.agent}); !errors.Is(err, check.want) {
			test.Fatalf("claim %q: got %v, want %v", check.id, err, check.want)
		}
	}
	if got, err := service.Claim(ctx, application.ClaimCommand{TicketID: "case-42", AgentID: "winner"}); err != nil || got.Owner != "winner" {
		test.Fatalf("claim after rejections: %v, %v", got, err)
	}
}

func TestConcurrentClaims(test *testing.T) {
	ctx := context.Background()
	service := application.NewClaimService(newTickets(test))
	start := make(chan struct{})
	type result struct {
		agent string
		owner string
		err   error
	}
	results := make(chan result, 2)
	for _, agent := range []string{"agent-1", "agent-2"} {
		go func(agent string) {
			<-start
			ticket, err := service.Claim(ctx, application.ClaimCommand{TicketID: "case-42", AgentID: agent})
			results <- result{agent, ticket.Owner, err}
		}(agent)
	}
	close(start)
	winner := ""
	conflicts := 0
	for count := 0; count < 2; count++ {
		outcome := <-results
		switch {
		case outcome.err == nil && outcome.owner == outcome.agent:
			winner = outcome.agent
		case errors.Is(outcome.err, domain.ErrAlreadyClaimed):
			conflicts++
		default:
			test.Fatalf("unexpected result: %+v", outcome)
		}
	}
	if winner == "" || conflicts != 1 {
		test.Fatalf("winner=%q conflicts=%d", winner, conflicts)
	}
	if got, err := service.Claim(ctx, application.ClaimCommand{TicketID: "case-42", AgentID: winner}); err != nil || got.Owner != winner {
		test.Fatalf("winner retry: %v, %v", got, err)
	}
}

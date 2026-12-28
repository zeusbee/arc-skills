package cli_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"example.com/ddd/helpdesk/internal/intake/application"
	"example.com/ddd/helpdesk/internal/intake/domain"
	"example.com/ddd/helpdesk/internal/intake/infrastructure/memory"
	"example.com/ddd/helpdesk/internal/intake/interfaces/cli"
)

func TestClaimThroughCLI(test *testing.T) {
	ticket, err := domain.Open("case-42")
	if err != nil {
		test.Fatal(err)
	}
	service := application.NewClaimService(memory.NewTickets(ticket))
	for _, step := range []struct {
		name   string
		args   []string
		output string
		err    error
	}{
		{"default claim", nil, "case-42 claimed by agent-7\n", nil},
		{"explicit retry", []string{"case-42", "agent-7"}, "case-42 claimed by agent-7\n", nil},
		{"conflict", []string{"case-42", "agent-8"}, "", domain.ErrAlreadyClaimed},
		{"missing", []string{"unknown", "agent-7"}, "", domain.ErrTicketNotFound},
	} {
		test.Run(step.name, func(test *testing.T) {
			var output bytes.Buffer
			err := cli.Run(context.Background(), step.args, &output, service)
			if output.String() != step.output || !errors.Is(err, step.err) {
				test.Fatalf("got (%q, %v), want (%q, %v)", output.String(), err, step.output, step.err)
			}
		})
	}
}

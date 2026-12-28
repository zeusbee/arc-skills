package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"example.com/ddd/helpdesk/internal/intake/application"
)

func Run(ctx context.Context, args []string, output io.Writer, service application.ClaimService) error {
	command := application.ClaimCommand{TicketID: "case-42", AgentID: "agent-7"}
	if len(args) == 2 {
		command = application.ClaimCommand{TicketID: args[0], AgentID: args[1]}
	} else if len(args) != 0 {
		return errors.New("usage: desk [ticket-id agent-id]")
	}
	claimed, err := service.Claim(ctx, command)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(output, "%s claimed by %s\n", claimed.TicketID, claimed.Owner)
	return err
}

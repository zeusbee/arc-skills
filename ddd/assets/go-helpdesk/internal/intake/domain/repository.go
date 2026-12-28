package domain

import (
	"context"
	"errors"
)

var ErrTicketNotFound = errors.New("ticket not found")

type TicketRepository interface {
	Update(context.Context, TicketID, func(Ticket) (Ticket, error)) (Ticket, error)
}

package memory

import (
	"context"
	"sync"

	"example.com/ddd/helpdesk/internal/intake/domain"
)

var _ domain.TicketRepository = (*Tickets)(nil)

type Tickets struct {
	mu   sync.Mutex
	byID map[domain.TicketID]domain.Ticket
}

func NewTickets(seed domain.Ticket) *Tickets {
	return &Tickets{byID: map[domain.TicketID]domain.Ticket{seed.ID(): seed}}
}

func (store *Tickets) Update(ctx context.Context, id domain.TicketID, change func(domain.Ticket) (domain.Ticket, error)) (domain.Ticket, error) {
	store.mu.Lock()
	defer store.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return domain.Ticket{}, err
	}
	current, exists := store.byID[id]
	if !exists {
		return domain.Ticket{}, domain.ErrTicketNotFound
	}
	next, err := change(current)
	if err != nil {
		return domain.Ticket{}, err
	}
	store.byID[id] = next
	return next, nil
}

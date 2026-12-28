package domain

import "errors"

var (
	ErrMissingID      = errors.New("ticket ID is required")
	ErrMissingAgent   = errors.New("agent ID is required")
	ErrAlreadyClaimed = errors.New("ticket belongs to another agent")
)

type TicketID string
type AgentID string

type Ticket struct {
	id    TicketID
	owner AgentID
}

func Open(id TicketID) (Ticket, error) {
	if id == "" {
		return Ticket{}, ErrMissingID
	}
	return Ticket{id: id}, nil
}

func (ticket Ticket) ID() TicketID   { return ticket.id }
func (ticket Ticket) Owner() AgentID { return ticket.owner }

func (ticket Ticket) Claim(agent AgentID) (Ticket, error) {
	if ticket.id == "" {
		return ticket, ErrMissingID
	}
	if agent == "" {
		return ticket, ErrMissingAgent
	}
	if ticket.owner != "" && ticket.owner != agent {
		return ticket, ErrAlreadyClaimed
	}
	ticket.owner = agent
	return ticket, nil
}

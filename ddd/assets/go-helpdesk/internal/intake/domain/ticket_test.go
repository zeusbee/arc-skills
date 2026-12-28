package domain

import (
	"errors"
	"testing"
)

func TestClaim(test *testing.T) {
	open, err := Open("case-42")
	if err != nil {
		test.Fatal(err)
	}
	owned, err := open.Claim("agent-7")
	if err != nil {
		test.Fatal(err)
	}
	cases := []struct {
		name  string
		start Ticket
		agent AgentID
		want  Ticket
		err   error
	}{
		{"first claim", open, "agent-7", owned, nil},
		{"repeat", owned, "agent-7", owned, nil},
		{"other agent", owned, "agent-8", owned, ErrAlreadyClaimed},
		{"missing agent", open, "", open, ErrMissingAgent},
		{"missing ticket ID", Ticket{}, "agent-7", Ticket{}, ErrMissingID},
	}
	if owned.Owner() != "agent-7" || owned.ID() != "case-42" || open.Owner() != "" {
		test.Fatal("claim must preserve identity and return the newly owned ticket")
	}
	for _, check := range cases {
		test.Run(check.name, func(test *testing.T) {
			got, err := check.start.Claim(check.agent)
			if got != check.want || !errors.Is(err, check.err) {
				test.Fatalf("got (%v, %v), want (%v, %v)", got, err, check.want, check.err)
			}
		})
	}
}

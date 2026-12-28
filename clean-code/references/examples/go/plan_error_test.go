package plans

import (
	"errors"
	"fmt"
	"testing"
)

var errPlanMissing = errors.New("plan not found")

func planReadErrorBefore(cause error) error {
	if cause == nil {
		return nil
	}
	return fmt.Errorf("read plan: %v", cause)
}

func planReadErrorAfter(cause error) error {
	if cause == nil {
		return nil
	}
	return fmt.Errorf("read plan: %w", cause)
}

func TestPlanReadError(test *testing.T) {
	cases := []struct {
		name    string
		cause   error
		missing bool
	}{
		{"missing", errPlanMissing, true},
		{"unavailable", errors.New("store offline"), false},
		{"success", nil, false},
	}
	for _, check := range cases {
		test.Run(check.name, func(test *testing.T) {
			before := planReadErrorBefore(check.cause)
			after := planReadErrorAfter(check.cause)
			if errors.Is(before, errPlanMissing) || errors.Is(after, errPlanMissing) != check.missing {
				test.Fatalf("missing classification: before=%v after=%v", before, after)
			}
			if (before == nil) != (check.cause == nil) || (after == nil) != (check.cause == nil) {
				test.Fatalf("unexpected success/failure: before=%v after=%v", before, after)
			}
		})
	}
}

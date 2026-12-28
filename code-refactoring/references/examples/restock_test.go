package restock

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

type item struct {
	sku          string
	enabled      bool
	stock        int
	reorderPoint int
}

type sender func(context.Context, string) error

func notifyOriginal(ctx context.Context, items []item, send sender) (int, error) {
	sent := 0
	for _, current := range items {
		if current.enabled {
			if current.stock <= current.reorderPoint {
				if err := send(ctx, current.sku); err != nil {
					return sent, err
				}
				sent++
			}
		}
	}
	return sent, nil
}

func notifyWithGuards(ctx context.Context, items []item, send sender) (int, error) {
	sent := 0
	for _, current := range items {
		if !current.enabled || current.stock > current.reorderPoint {
			continue
		}
		if err := send(ctx, current.sku); err != nil {
			return sent, err
		}
		sent++
	}
	return sent, nil
}

func needsRestock(current item) bool {
	return current.enabled && current.stock <= current.reorderPoint
}

func notifyRestocks(ctx context.Context, items []item, send sender) (int, error) {
	sent := 0
	for _, current := range items {
		if !needsRestock(current) {
			continue
		}
		if err := send(ctx, current.sku); err != nil {
			return sent, err
		}
		sent++
	}
	return sent, nil
}

func TestNotificationContract(test *testing.T) {
	atLimit := item{sku: "tea", enabled: true, stock: 3, reorderPoint: 3}
	below := item{sku: "rice", enabled: true, stock: 2, reorderPoint: 3}
	above := item{sku: "pear", enabled: true, stock: 4, reorderPoint: 3}
	disabled := item{sku: "corn", stock: 1, reorderPoint: 3}
	sendError := errors.New("notification unavailable")

	cases := []struct {
		name     string
		items    []item
		failAt   int
		attempts []string
		sent     int
		wantErr  error
	}{
		{"empty", nil, 0, nil, 0, nil},
		{"threshold-order-and-duplicates", []item{above, atLimit, disabled, below, atLimit}, 0, []string{"tea", "rice", "tea"}, 3, nil},
		{"stop-on-first-failure", []item{below, atLimit}, 1, []string{"rice"}, 0, sendError},
		{"partial-success", []item{below, below, below}, 2, []string{"rice", "rice"}, 1, sendError},
	}
	stages := []struct {
		name   string
		notify func(context.Context, []item, sender) (int, error)
	}{
		{"original", notifyOriginal},
		{"guards", notifyWithGuards},
		{"extracted", notifyRestocks},
	}
	for _, stage := range stages {
		for _, check := range cases {
			test.Run(stage.name+"/"+check.name, func(test *testing.T) {
				var attempts []string
				record := func(_ context.Context, sku string) error {
					attempts = append(attempts, sku)
					if len(attempts) == check.failAt {
						return sendError
					}
					return nil
				}
				sent, err := stage.notify(context.Background(), check.items, record)
				if sent != check.sent || err != check.wantErr || !reflect.DeepEqual(attempts, check.attempts) {
					test.Fatalf("got (%d, %v, %v), want (%d, %v, %v)", sent, err, attempts, check.sent, check.wantErr, check.attempts)
				}
			})
		}
	}
}

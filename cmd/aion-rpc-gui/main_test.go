package main

import (
	"context"
	"testing"
	"testing/synctest"
)

func TestHoldUntilWaitsForReady(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ready := make(chan struct{})
		var got []int
		go holdUntil(context.Background(), ready, func(v int) { got = append(got, v) })(7)

		synctest.Wait()
		if len(got) != 0 {
			t.Fatalf("ran before ready: %v", got)
		}
		close(ready)
		synctest.Wait()
		if len(got) != 1 || got[0] != 7 {
			t.Fatalf("got %v after ready, want [7]", got)
		}
	})
}

func TestHoldUntilDropsCallOnShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	holdUntil(ctx, make(chan struct{}), func(int) { t.Fatal("ran after shutdown") })(1)
}

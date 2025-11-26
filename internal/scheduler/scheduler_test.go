package scheduler

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type mockDeliveryService struct {
	retN   int64
	retErr error

	calls atomic.Int64
}

func (m *mockDeliveryService) ChangeStatusCourier(ctx context.Context) (int64, error) {
	m.calls.Add(1)
	return m.retN, m.retErr
}

func discardLogger() *slog.Logger {
	h := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError})
	return slog.New(h)
}

func TestScheduler_run_OK(t *testing.T) {
	t.Parallel()

	mds := &mockDeliveryService{retN: 5, retErr: nil}
	s := NewScheduler(mds, discardLogger(), 10*time.Second)

	s.run(context.Background()) 

	if got := mds.calls.Load(); got != 1 {
		t.Fatalf("ChangeStatusCourier calls = %d, want 1", got)
	}
}

func TestScheduler_run_Error(t *testing.T) {
	t.Parallel()

	mds := &mockDeliveryService{retN: 0, retErr: errors.New("boom")}
	s := NewScheduler(mds, discardLogger(), 10*time.Second)

	s.run(context.Background())

	if got := mds.calls.Load(); got != 1 {
		t.Fatalf("ChangeStatusCourier calls = %d, want 1", got)
	}
}

func TestScheduler_Start_ImmediateAndTicks(t *testing.T) {
	t.Parallel()

	interval := 20 * time.Millisecond

	mds := &mockDeliveryService{retN: 0, retErr: nil}
	s := NewScheduler(mds, discardLogger(), interval)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		s.Start(ctx)
	}()

	time.Sleep(55 * time.Millisecond)

	cancel()
	wg.Wait()

	got := mds.calls.Load()
	if got < 2 {
		t.Fatalf("ChangeStatusCourier calls = %d, want >= 2 (immediate + at least one tick)", got)
	}
}

func TestScheduler_Start_StopsOnContextDone(t *testing.T) {
	t.Parallel()

	mds := &mockDeliveryService{}
	s := NewScheduler(mds, discardLogger(), 15*time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	go func() {
		s.Start(ctx)
		close(done)
	}()

	time.Sleep(25 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("scheduler did not stop after context cancel")
	}
}

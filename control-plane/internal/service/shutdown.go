package service

import (
	"context"
	"sync"
	"time"
)

// provisioningRounds tracks the Create and Restore rounds in flight. They are
// detached from their caller, so nothing else would end them when the process
// does, and the pods of a round killed before it wrote its record are named by
// no record and reclaimed by nobody.
type provisioningRounds struct {
	mu      sync.Mutex
	closing bool
	cancels map[*context.CancelFunc]struct{}
	running sync.WaitGroup
}

// detach returns a context that outlives the caller's but not the service. The
// returned func must run after the round has reclaimed whatever it is giving up.
func (r *provisioningRounds) detach(ctx context.Context, timeout time.Duration) (context.Context, func()) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closing {
		cancel()
		return ctx, cancel
	}
	if r.cancels == nil {
		r.cancels = map[*context.CancelFunc]struct{}{}
	}
	key := &cancel
	r.cancels[key] = struct{}{}
	r.running.Add(1)
	return ctx, func() {
		cancel()
		r.mu.Lock()
		delete(r.cancels, key)
		r.mu.Unlock()
		r.running.Done()
	}
}

// Shutdown cancels the provisioning rounds in flight, refuses new ones, and
// waits for the cancelled ones to reclaim their pods or for ctx to end. A
// session whose restore is cut off stays a snapshot and can be restored again.
func (s *Service) Shutdown(ctx context.Context) error {
	s.rounds.mu.Lock()
	s.rounds.closing = true
	for cancel := range s.rounds.cancels {
		(*cancel)()
	}
	s.rounds.mu.Unlock()
	done := make(chan struct{})
	go func() {
		s.rounds.running.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

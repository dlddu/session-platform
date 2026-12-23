package main

import (
	"encoding/json"
	"log/slog"
	"sync"
	"time"
)

const transcriptChunkBytes = 12 << 10

func (a *agent) startTranscripts(workload string, logger *slog.Logger) func() {
	if a.claude == nil {
		return func() {}
	}
	drain := make(chan struct{})
	var workers sync.WaitGroup
	follow := func(c *claudeWorkload, lane string) {
		log := logger.With("workload", workload, "lane", lane, "run", agentEpoch)
		workers.Add(1)
		go func() {
			defer workers.Done()
			c.out.logTranscript(log, drain)
		}()
	}
	lane := "main"
	if workload == workloadCodexManager || workload == legacyWorkloadCodexChat {
		lane = laneParent
	}
	follow(a.claude, lane)
	if a.monitor != nil {
		follow(a.monitor, laneMonitor)
	}
	return func() {
		close(drain)
		done := make(chan struct{})
		go func() { workers.Wait(); close(done) }()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
	}
}

func (b *scrollback) logTranscript(logger *slog.Logger, drain <-chan struct{}) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	offset := 0
	for {
		if drain != nil {
			select {
			case <-ticker.C:
			case <-drain:
				drain = nil
			}
		}
		data, _, next, reset, _ := b.streamChunk(offset, transcriptChunkBytes)
		if reset {
			offset = 0
			continue
		}
		if len(data) == 0 {
			if drain == nil {
				return
			}
			continue
		}
		for {
			encoded, _ := json.Marshal(string(data))
			if len(encoded) <= 14<<10 {
				break
			}
			data = data[:validUTF8PrefixAtMost(data, len(data)/2)]
			next = offset + len(data)
		}
		logger.Info("session_transcript", "offset", offset, "next_offset", next, "payload", string(data))
		offset = next
	}
}

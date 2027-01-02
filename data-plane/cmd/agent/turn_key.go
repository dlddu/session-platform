// A caller's own key for the turn a write queues, kept in the session's state
// tree so a resend and a restart both find the turn the key already has
// (docs/test/state-api.md AC-C3).
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"sync"
)

const (
	turnKeyParam = "turnKey"
	turnKeyDir   = "turn-keys"
	// turnKeyNotStarted is a prompt its run dropped from the queue before it
	// ran. Unlike absent it proves nothing ran, so a resend is safe.
	turnKeyNotStarted = "not_started"
)

var (
	turnKeyPattern    = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
	errTurnKeyInvalid = errors.New("turnKey must be 1..128 letters, digits, _ or -")
	errTurnKeyReused  = errors.New("this turnKey already names a turn with a different prompt")
	errTurnKeyStorage = errors.New("the turn key record could not be kept or read")
)

type turnKeyRecord struct {
	Key          string   `json:"key"`
	PromptSHA256 string   `json:"prompt_sha256"`
	Ticket       string   `json:"ticket"`
	Seq          int      `json:"seq"`
	State        string   `json:"state"`
	Status       string   `json:"status,omitempty"`
	FinalAnswer  string   `json:"final_answer,omitempty"`
	CostUSD      *float64 `json:"cost_usd,omitempty"`
	QueuedAt     string   `json:"queued_at"`
	StartedAt    string   `json:"started_at,omitempty"`
	EndedAt      string   `json:"ended_at,omitempty"`
}

func (r turnKeyRecord) thisRun() bool {
	_, thisRun, err := parseTurnTicket(r.Ticket)
	return err == nil && thisRun
}

type turnKeyBook struct {
	mu  sync.Mutex
	dir string
}

func turnKeyChosen(query url.Values) (string, error) {
	if !query.Has(turnKeyParam) {
		return "", nil
	}
	key := query.Get(turnKeyParam)
	if !turnKeyPattern.MatchString(key) {
		return "", errTurnKeyInvalid
	}
	return key, nil
}

func promptDigest(prompt string) string {
	sum := sha256.Sum256([]byte(prompt))
	return hex.EncodeToString(sum[:])
}

func (b *turnKeyBook) path(key string) string { return filepath.Join(b.dir, key+".json") }

func (b *turnKeyBook) load(key string) (turnKeyRecord, bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.loadLocked(key)
}

func (b *turnKeyBook) loadLocked(key string) (turnKeyRecord, bool, error) {
	raw, err := os.ReadFile(b.path(key))
	if errors.Is(err, fs.ErrNotExist) {
		return turnKeyRecord{}, false, nil
	}
	if err != nil {
		return turnKeyRecord{}, false, fmt.Errorf("read turn key: %w", err)
	}
	var record turnKeyRecord
	if err := json.Unmarshal(raw, &record); err != nil || record.Key != key {
		return turnKeyRecord{}, false, fmt.Errorf("turn key %s has an unreadable record", key)
	}
	return record, true, nil
}

func (b *turnKeyBook) save(record turnKeyRecord) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.saveLocked(record)
}

func (b *turnKeyBook) saveLocked(record turnKeyRecord) error {
	if err := saveStateRecord(b.dir, b.path(record.Key), record); err != nil {
		return fmt.Errorf("save turn key record: %w", err)
	}
	return nil
}

func saveStateRecord(dir, path string, record any) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	raw, err := json.Marshal(record)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".record-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(raw)
	err = errors.Join(err, f.Sync(), f.Close())
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		return err
	}
	return syncDirectory(dir)
}

func syncDirectory(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}

func (b *turnKeyBook) update(key string, change func(*turnKeyRecord)) error {
	if key == "" {
		return nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	record, ok, err := b.loadLocked(key)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("turn key %s has no record to update", key)
	}
	change(&record)
	return b.saveLocked(record)
}

// settle decides what became of the turns an earlier run left open. The
// scrollback is asked first: that run may have written the turn's start or end
// and died before this record.
func (b *turnKeyBook) settle(scrollback []byte, now string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	entries, err := os.ReadDir(b.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("list turn keys: %w", err)
	}
	var failed error
	for _, entry := range entries {
		key, isRecord := bytes.CutSuffix([]byte(entry.Name()), []byte(".json"))
		if !isRecord {
			continue
		}
		record, ok, err := b.loadLocked(string(key))
		if err != nil {
			failed = errors.Join(failed, err)
			continue
		}
		open := record.State == turnTicketRunning || record.State == turnTicketQueued
		if !ok || !open || record.thisRun() {
			continue
		}
		started := []byte(claudeTurnMarkerLead + "input seq=" + strconv.Itoa(record.Seq) + " ")
		if record.State == turnTicketQueued && !bytes.Contains(scrollback, started) {
			record.State = turnKeyNotStarted
		} else {
			record.State, record.Status, record.EndedAt = turnTicketDone, "canceled", now
			if status, at, ended := turnEndIn(scrollback, record.Seq); ended {
				record.Status, record.EndedAt = status, at
			}
		}
		failed = errors.Join(failed, b.saveLocked(record))
	}
	return failed
}

func turnEndIn(scrollback []byte, seq int) (status, at string, ended bool) {
	lead := []byte(claudeTurnMarkerLead + "end seq=" + strconv.Itoa(seq) + " ")
	i := bytes.LastIndex(scrollback, lead)
	if i < 0 {
		return "", "", false
	}
	line, _, _ := bytes.Cut(scrollback[i+len(lead):], []byte("\n"))
	for _, field := range bytes.Fields(line) {
		name, value, _ := bytes.Cut(field, []byte("="))
		switch string(name) {
		case "status":
			status = string(value)
		case "at":
			at = string(value)
		}
	}
	return status, at, status != "" && at != ""
}

func (c *claudeWorkload) settleTurnKeys(scrollback []byte) {
	if err := c.turnKeys.settle(scrollback, c.timestamp()); err != nil {
		c.logger.Error("settle turn keys of the previous run", "err", c.redactString(err.Error()))
	}
}

func (c *claudeWorkload) beginTurnKey(key string, seq int) {
	err := c.turnKeys.update(key, func(r *turnKeyRecord) {
		r.State, r.Seq, r.StartedAt = turnTicketRunning, seq, c.timestamp()
	})
	if err != nil {
		c.logger.Error("record the start of a keyed turn", "err", c.redactString(err.Error()))
	}
}

func (c *claudeWorkload) finishTurnKey(key string, ticket uint64, status string) {
	outcome, _ := c.tickets.lookup(ticket)
	err := c.turnKeys.update(key, func(r *turnKeyRecord) {
		r.State, r.Status, r.EndedAt, r.CostUSD = turnTicketDone, status, outcome.endedAt, outcome.costUSD
		if status == "ok" {
			r.FinalAnswer = outcome.finalAnswer
		}
		if r.EndedAt == "" {
			r.EndedAt = c.timestamp()
		}
	})
	if err != nil {
		c.logger.Error("record the end of a keyed turn", "err", c.redactString(err.Error()))
	}
}

func (c *claudeWorkload) turnKeyOutcome(key string) (turnTicketAnswer, error) {
	record, ok, err := c.turnKeys.load(key)
	if err != nil {
		return turnTicketAnswer{}, err
	}
	if !ok {
		return turnTicketAnswer{TurnKey: key, Epoch: agentEpoch, State: turnTicketAbsent}, nil
	}
	answer := turnTicketAnswer{
		TurnKey: key, Ticket: record.Ticket, Epoch: agentEpoch, Seq: record.Seq, State: record.State, Status: record.Status,
		FinalAnswer: record.FinalAnswer, CostUSD: record.CostUSD, QueuedAt: record.QueuedAt, StartedAt: record.StartedAt, EndedAt: record.EndedAt,
	}
	if record.State == turnKeyNotStarted {
		answer.Seq = 0
	}
	return answer, nil
}

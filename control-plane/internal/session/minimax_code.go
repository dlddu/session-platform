package session

// WorkloadTypeMiniMaxCode selects the MiniMax Code CLI (`mcode`) workload
// (docs/prd/minimax-code-workload.md, AC-G1~G6).
const WorkloadTypeMiniMaxCode WorkloadType = "minimax-code"

// HasApprovalGate reports whether a session of this type runs behind a helper
// pod that fronts the approval gate. The gate is a capability a type opts into,
// not a type of its own: a new agent type that needs it is added here, and
// AC-F2~F6 then hold for it as written.
func (w WorkloadType) HasApprovalGate() bool {
	return w == WorkloadTypeMiniMaxCode
}

// QueuesPrompts reports whether a session of this type takes prompts that its
// agent queues for a CLI run, rather than raw shell stdin. The service bounds
// those prompts before activation so an oversized one never restores a
// snapshot only to be rejected by the agent (AC-E2, AC-G1).
func (w WorkloadType) QueuesPrompts() bool {
	return w == WorkloadTypeClaudeCode || w == WorkloadTypeMiniMaxCode || w.IsCodex()
}

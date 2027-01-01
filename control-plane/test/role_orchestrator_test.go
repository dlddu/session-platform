//go:build integration

// AC-R1 on the real client-go orchestrator: a role session's mark reaches the
// workload container of the types that read it, and only that container.
package integration_test

import (
	"context"
	"testing"

	"github.com/dlddu/session-platform/control-plane/internal/adapter/k8s"
	"github.com/dlddu/session-platform/control-plane/internal/session"
)

func TestRoleSession_WorkloadContainer(t *testing.T) {
	for _, tc := range []struct {
		workload session.WorkloadType
		opts     []k8s.Option
	}{
		{session.WorkloadTypeClaudeCode, []k8s.Option{
			k8s.WithWorkloadImage(session.WorkloadTypeClaudeCode, claudeCodeImage),
			k8s.WithClaudeCredentialsSecret("provider-credentials"),
			k8s.WithClaudeConfigConfigMap("provider-config"),
		}},
		{session.WorkloadTypeCodexTask, []k8s.Option{
			k8s.WithWorkloadImage(session.WorkloadTypeCodexTask, codexImage),
			k8s.WithCodexTaskCredentialsSecret("codex-task-k3s"),
			k8s.WithCodexTaskConfigConfigMap("codex-task-cfg"),
		}},
	} {
		for _, role := range []bool{true, false} {
			opts := append([]k8s.Option{k8s.WithImage("ghcr.io/dlddu/session-platform-data-plane:dev")}, tc.opts...)
			orch, cs := newReadyOrchestrator(t, opts...)
			spec := k8s.WorkloadSpec{Type: tc.workload, Model: session.PlatformDefaultModel, Role: role}
			if tc.workload == session.WorkloadTypeCodexTask {
				spec.AuthSlot = slot(1)
			}
			if _, err := orch.Start(context.Background(), "role01", spec); err != nil {
				t.Fatalf("%s start: %v", tc.workload, err)
			}
			pod := listPods(t, cs)[0]
			got, ok := envOf(container(t, pod, k8s.ContainerName), k8s.RoleSessionEnvVar)
			if ok != role || (role && got != "1") {
				t.Errorf("%s role=%v: %s = %q (set %v)", tc.workload, role, k8s.RoleSessionEnvVar, got, ok)
			}
			for _, c := range pod.Spec.Containers {
				if _, ok := envVarOf(c, k8s.RoleSessionEnvVar); ok && c.Name != k8s.ContainerName {
					t.Errorf("%s: sidecar %s receives %s", tc.workload, c.Name, k8s.RoleSessionEnvVar)
				}
			}
		}
	}
}

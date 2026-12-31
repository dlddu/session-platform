package k8s

import corev1 "k8s.io/api/core/v1"

// Platform tools (docs/prd/codex-workload.md AC-J10): a manager's sidecar calls
// the control plane and PocketAide as the pod's ServiceAccount.
const (
	// Keep in sync with data-plane/cmd/agent (platform_tools_mcp.go).
	SessionAPIURLEnvVar       = "SESSION_API_URL"
	SessionAPITokenFileEnvVar = "SESSION_API_TOKEN_FILE"
	PocketAideURLEnvVar       = "POCKET_AIDE_URL"
	PocketAideTokenFileEnvVar = "POCKET_AIDE_TOKEN_FILE"
	PlatformToolsMCPURLEnvVar = "PLATFORM_TOOLS_MCP_URL"
	platformToolsMCPPath      = "/platform-tools/mcp"

	// SessionAPITokenAudience must equal the control plane's tenant token
	// audience (tenancy.DefaultAudience).
	SessionAPITokenAudience = "session-platform"

	PlatformToolsTokenVolume    = "platform-tools-tokens"
	platformToolsTokenDir       = "/var/run/secrets/platform-tools"
	platformToolsTokenExpirySec = int64(3600)
)

// platformToolsVolumes puts the tokens in the sidecar alone and gives the
// workload container only the loopback address. A deployment that names neither
// upstream gets no volume and no address.
func (o *ClientOrchestrator) platformToolsVolumes(workload *corev1.Container, sidecars []corev1.Container) []corev1.Volume {
	upstreams := []struct{ url, urlEnv, tokenEnv, audience, path string }{
		// The control plane's in-cluster address is the one the internal repo
		// access API and the pod reclaim use.
		{o.repoAccessURL, SessionAPIURLEnvVar, SessionAPITokenFileEnvVar, SessionAPITokenAudience, "session-platform"},
		{o.approvalGatewayURL, PocketAideURLEnvVar, PocketAideTokenFileEnvVar, ApprovalGatewayTokenAudience, "pocket-aide"},
	}
	for i := range sidecars {
		proxy := &sidecars[i]
		if proxy.Name != K3SMCPProxyContainerName {
			continue
		}
		var tokens []corev1.VolumeProjection
		for _, up := range upstreams {
			if up.url == "" {
				continue
			}
			expiry := platformToolsTokenExpirySec
			tokens = append(tokens, corev1.VolumeProjection{ServiceAccountToken: &corev1.ServiceAccountTokenProjection{
				Audience: up.audience, ExpirationSeconds: &expiry, Path: up.path,
			}})
			proxy.Env = append(proxy.Env,
				corev1.EnvVar{Name: up.urlEnv, Value: up.url},
				corev1.EnvVar{Name: up.tokenEnv, Value: platformToolsTokenDir + "/" + up.path})
		}
		if len(tokens) == 0 {
			return nil
		}
		proxy.VolumeMounts = append(proxy.VolumeMounts, corev1.VolumeMount{
			Name: PlatformToolsTokenVolume, MountPath: platformToolsTokenDir, ReadOnly: true,
		})
		workload.Env = append(workload.Env, corev1.EnvVar{
			Name: PlatformToolsMCPURLEnvVar, Value: K3SMCPProxyLoopbackURL + platformToolsMCPPath,
		})
		return []corev1.Volume{{Name: PlatformToolsTokenVolume, VolumeSource: corev1.VolumeSource{
			Projected: &corev1.ProjectedVolumeSource{Sources: tokens},
		}}}
	}
	return nil
}

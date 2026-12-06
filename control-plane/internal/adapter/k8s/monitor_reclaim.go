package k8s

import corev1 "k8s.io/api/core/v1"

const MonitorReclaimAudience = "session-platform-monitor-reclaim"

func monitorReclaimVolumes(workload *corev1.Container, sidecars []corev1.Container, endpoint string) []corev1.Volume {
	const dir = "/run/session-monitor"
	for i := range sidecars {
		proxy := &sidecars[i]
		if proxy.Name != K3SMCPProxyContainerName {
			continue
		}
		shared := corev1.VolumeMount{Name: "monitor-lane-proof", MountPath: dir}
		workload.VolumeMounts = append(workload.VolumeMounts, shared)
		file := corev1.EnvVar{Name: "MONITOR_LANE_PROOF_FILE", Value: dir + "/proof"}
		workload.Env = append(workload.Env, file)
		shared.ReadOnly = true
		proxy.VolumeMounts = append(proxy.VolumeMounts, shared, corev1.VolumeMount{Name: "monitor-control-token", MountPath: dir + "-control", ReadOnly: true})
		proxy.Env = append(proxy.Env, file, corev1.EnvVar{Name: "MONITOR_RECLAIM_URL", Value: endpoint})
		return []corev1.Volume{
			{Name: shared.Name, VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{Medium: corev1.StorageMediumMemory}}},
			{Name: "monitor-control-token", VolumeSource: corev1.VolumeSource{Projected: &corev1.ProjectedVolumeSource{Sources: []corev1.VolumeProjection{{ServiceAccountToken: &corev1.ServiceAccountTokenProjection{Audience: MonitorReclaimAudience, Path: "token"}}}}}},
		}
	}
	return nil
}

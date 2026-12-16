#!/usr/bin/env bash
# Bring up the kind-based e2e SUT: a *deployed* control-plane, reachable at
# http://localhost:8080 through the NodePort extraPortMapping (host :8080 ->
# node :30080, see deploy/overlays/e2e/kind-config.yaml). Session state lives in ConfigMaps +
# Leases in the cluster, so there is no separate state-store deployment to wait
# on.
#
#   scripts/e2e/up.sh                     # create cluster (if needed) + build + load + deploy
#   SKIP_IMAGE_BUILD=1 scripts/e2e/up.sh  # same, but images are already built locally
#
# Idempotent: if the cluster already exists (e.g. created earlier in the CI
# job) the create step is skipped and only build/load/deploy/wait run. Pair with
# scripts/e2e/down.sh to reclaim the cluster.
set -euo pipefail

CLUSTER="${KIND_CLUSTER:-session-platform}"
IMAGE="${CP_IMAGE:-session-platform/control-plane:dev}"
# Data plane session agent image (PTY shell + attach/healthz, AC-D1) the
# control plane provisions per session. Built locally and loaded into kind so
# pods come up without a per-pod registry pull (pullPolicy IfNotPresent). Keep
# in sync with the deploy/overlays/e2e/ overlay's DATA_PLANE_IMAGE patch.
DP_IMAGE="${DATA_PLANE_IMAGE:-session-platform/data-plane:dev}"
BASE_URL="${E2E_BASE_URL:-http://localhost:8080}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"

require() {
  command -v "$1" >/dev/null 2>&1 || {
    echo "e2e: missing required tool: $1" >&2
    exit 1
  }
}
require kind
require kubectl
require docker

cd "$ROOT"

# The fixture images (scripts/e2e/fixtures.sh) need no cluster. CI builds them
# while kind starts and sets SKIP_FIXTURE_BUILD=1; otherwise they build here in
# the background, alongside the cluster create and the image builds below.
FIXTURES=(pocket-aide:e2e oidc-mock:e2e drop:e2e)
fixtures_pid=""
if [ "${SKIP_FIXTURE_BUILD:-0}" = 1 ]; then
  docker image inspect "${FIXTURES[@]}" >/dev/null
else
  "$ROOT/scripts/e2e/fixtures.sh" &
  fixtures_pid=$!
fi

if kind get clusters 2>/dev/null | grep -qx "$CLUSTER"; then
  echo "e2e: kind cluster '$CLUSTER' already exists — skipping create"
else
  echo "e2e: creating kind cluster '$CLUSTER'"
  kind create cluster --config deploy/overlays/e2e/kind-config.yaml
fi

# SKIP_IMAGE_BUILD=1: both images are already in the local docker image store
# (CI pulls the ones image.yml published for this SHA, .github/workflows/e2e.yml),
# so only check they exist. Unset, this script builds them itself.
SKIP_BUILD="${SKIP_IMAGE_BUILD:-0}"

if [ "$SKIP_BUILD" = 1 ]; then
  echo "e2e: SKIP_IMAGE_BUILD=1 — using prebuilt $IMAGE"
  docker image inspect "$IMAGE" >/dev/null
else
  echo "e2e: building image $IMAGE"
  make docker
fi

if [ "$SKIP_BUILD" = 1 ]; then
  echo "e2e: SKIP_IMAGE_BUILD=1 — using prebuilt $DP_IMAGE"
  docker image inspect "$DP_IMAGE" >/dev/null
elif [ "$DP_IMAGE" = "session-platform/data-plane:dev" ]; then
  echo "e2e: building data plane agent image $DP_IMAGE"
  make docker-data-plane
else
  echo "e2e: ensuring data plane image '$DP_IMAGE' is present locally"
  docker image inspect "$DP_IMAGE" >/dev/null 2>&1 || docker pull "$DP_IMAGE"
fi

docker build --build-arg BASE="$DP_IMAGE" -t session-platform/e2e-manager:dev scripts/e2e/lane-runner

if [ -n "$fixtures_pid" ]; then
  wait "$fixtures_pid"
fi

# One load for every image: kind saves them into one archive, so e2e-manager
# (the data plane image plus one file) costs a layer, not a second full copy.
# Only nodes that run these pods get them: with a worker present, kind keeps
# the control-plane taint, and the one pod tolerating it (the shared-volume
# provisioner) runs images baked into the node.
nodes="$(kind get nodes --name "$CLUSTER" | grep -v -- '-control-plane$' | paste -sd, - || true)"
echo "e2e: loading images into kind cluster '$CLUSTER' (${nodes:-all nodes})"
kind load docker-image "$IMAGE" "$DP_IMAGE" session-platform/e2e-manager:dev \
  "${FIXTURES[@]}" --name "$CLUSTER" ${nodes:+--nodes "$nodes"}

echo "e2e: applying deploy/overlays/e2e/ overlay (kustomize: base deploy/base/ + kind patches)"
kubectl apply -k deploy/overlays/e2e/

echo "e2e: verifying data-plane read-only RBAC excludes Secrets"
DATA_PLANE_USER="system:serviceaccount:default:data-plane"
kubectl auth can-i get pods --all-namespaces --as="$DATA_PLANE_USER" >/dev/null
if kubectl auth can-i get secrets --all-namespaces --as="$DATA_PLANE_USER" >/dev/null; then
  echo "e2e: data-plane ServiceAccount unexpectedly has Secret read access" >&2
  exit 1
fi

echo "e2e: waiting for rollouts"
# MinIO backs the workload snapshot archives (deploy/overlays/e2e/minio.yaml). Wait for it too,
# so the first snapshot cannot race its startup or bucket creation.
kubectl rollout status deploy/minio --timeout=180s
# The provider stand-in a claude-code session talks to once it is running. Same
# reason again: the first prompt must not race its TLS listener coming up.
kubectl rollout status deploy/anthropic-fake --timeout=120s
# The approval gateway a gated session's helper pod calls before every
# external tool call. Same reason once more: the first gated call must not race
# its listener. The IdP first — PocketAide fetches its discovery document at
# start and exits if it cannot, so it may restart once before going Ready.
kubectl -n oidc-mock rollout status deploy/oidc-mock --timeout=120s
kubectl -n pocket-aide rollout status deploy/pocket-aide --timeout=180s
# The origin an approved external tool call fetches (deploy/overlays/e2e/fetch-origin.yaml).
# Same reason once more: the approval round trip ends in a real GET, and the
# first one must not race this listener — a refused connection there would look
# like the tool failing rather than the origin still starting.
kubectl rollout status deploy/fetch-origin --timeout=120s
# drop, which drop_upload/drop_download reach (deploy/overlays/e2e/e2e-drop.yaml). Same
# reason: the first exchange must not race its listener.
kubectl -n drop rollout status deploy/drop --timeout=120s
# The ReadWriteMany provisioner behind AC-F5's session-shared volume
# (deploy/overlays/e2e/shared-volume-provisioner.yaml). Same reason as the fixtures above:
# the first gated session must not race it. Without the class its
# claim never binds and the session hangs instead of failing, so the existence
# check below turns a 90-second mystery into one line.
kubectl -n session-shared-storage rollout status deploy/local-path-provisioner --timeout=120s
if ! kubectl get storageclass session-shared >/dev/null 2>&1; then
  echo "e2e: StorageClass 'session-shared' is missing — AC-F5's shared volume cannot be provisioned" >&2
  exit 1
fi
kubectl rollout status deploy/control-plane --timeout=120s

echo "e2e: polling $BASE_URL/api/v1/healthz"
for _ in $(seq 1 60); do
  if curl -fsS "$BASE_URL/api/v1/healthz" >/dev/null 2>&1; then
    echo "e2e: SUT healthy at $BASE_URL"
    exit 0
  fi
  sleep 2
done

echo "e2e: SUT did not become healthy at $BASE_URL within timeout" >&2
kubectl get pods -o wide || true
exit 1

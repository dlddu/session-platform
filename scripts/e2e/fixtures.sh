#!/usr/bin/env bash
# Build the e2e fixture images (pocket-aide:e2e, oidc-mock:e2e, drop:e2e) into
# the local docker image store. No cluster needed: up.sh loads them into kind.
# CI runs this in the background while kind starts, then calls up.sh with
# SKIP_FIXTURE_BUILD=1; on a laptop up.sh runs it itself, alongside its loads.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$ROOT"

for tool in go git docker; do
  command -v "$tool" >/dev/null 2>&1 || {
    echo "e2e fixtures: missing required tool: $tool" >&2
    exit 1
  }
done

# The approval gateway is the real PocketAide (deploy/overlays/e2e/e2e-pocket-aide.yaml).
# Its published image carries the server only, not the IdP the harness logs in
# through, so both are built here from one commit. POCKET_AIDE_SHA is the only
# pin of that dependency: move it when PocketAide's external approval API or
# its user API changes.
POCKET_AIDE_SHA="${POCKET_AIDE_SHA:-f50b2463aca6904ec861bd91adf3be304824e832}"
PA_SRC="$(mktemp -d)"
PA_CTX="$(mktemp -d)"
# The file-share service a session MCP's drop_* tools reach is the real drop
# (deploy/overlays/e2e/e2e-drop.yaml). Its published image is arm64 only, so an amd64 machine
# cannot run it; it is built here from the pinned commit like PocketAide, on any arch. DROP_SHA is
# the only pin: move it when drop's ServiceAccount exchange, upload or get API
# changes. The distroless packer is the same one, since both are one static
# binary run as nonroot.
DROP_SHA="${DROP_SHA:-4360deffa833b3d06aec45330af864cb5e2d831f}"
DROP_SRC="$(mktemp -d)"
DROP_CTX="$(mktemp -d)"
trap 'rm -rf "$PA_SRC" "$PA_CTX" "$DROP_SRC" "$DROP_CTX"' EXIT

echo "e2e: building PocketAide server + oidcmock at $POCKET_AIDE_SHA"
git init -q "$PA_SRC"
git -C "$PA_SRC" fetch -q --depth 1 https://github.com/dlddu/pocket-aide "$POCKET_AIDE_SHA"
git -C "$PA_SRC" checkout -q FETCH_HEAD
test "$(git -C "$PA_SRC" rev-parse HEAD)" = "$POCKET_AIDE_SHA"
(
  cd "$PA_SRC/backend"
  CGO_ENABLED=0 go build -ldflags="-s -w" -o "$PA_CTX/pocket-aide" ./cmd/server
  CGO_ENABLED=0 go build -ldflags="-s -w" -o "$PA_CTX/oidcmock" ./cmd/oidcmock
)
docker build -q -f scripts/e2e/pocket-aide.Dockerfile --build-arg BINARY=pocket-aide \
  -t pocket-aide:e2e "$PA_CTX" >/dev/null
docker build -q -f scripts/e2e/pocket-aide.Dockerfile --build-arg BINARY=oidcmock \
  -t oidc-mock:e2e "$PA_CTX" >/dev/null

echo "e2e: building drop at $DROP_SHA"
git init -q "$DROP_SRC"
git -C "$DROP_SRC" fetch -q --depth 1 https://github.com/dlddu/drop "$DROP_SHA"
git -C "$DROP_SRC" checkout -q FETCH_HEAD
test "$(git -C "$DROP_SRC" rev-parse HEAD)" = "$DROP_SHA"
(
  cd "$DROP_SRC"
  CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$DROP_CTX/drop" .
)
docker build -q -f scripts/e2e/pocket-aide.Dockerfile --build-arg BINARY=drop \
  -t drop:e2e "$DROP_CTX" >/dev/null

echo "e2e: fixture images built (pocket-aide:e2e oidc-mock:e2e drop:e2e)"

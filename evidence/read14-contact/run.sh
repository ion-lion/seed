#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
cd "${SEED_WORKTREE:?set SEED_WORKTREE to the path of a Seed checkout}"
scratch=$(cd -- "$(dirname -- "$0")" && pwd)
export READ14_GATEWAY_CAPTURE="$scratch/wire"
backend=backend/api/documents/v3alpha/resources.go
go_probe=backend/api/documents/v3alpha/read14_gateway_probe_test.go
ts_probe=read14_gateway_probe.ts
source_hashes() {
  sha256sum "$backend" frontend/packages/shared/src/{api-server,api-resource,resource-loader,contact-utils}.ts frontend/packages/client/src/hm-types.ts
}

printf 'Waiting for heavy lock at %s\n' "$(date -u +%FT%TZ)"
lslocks -o PID,COMMAND,MODE,PATH | grep -F "$HOME/.heavy.lock" || :
(
  flock -x 9
  printf 'Acquired heavy lock at %s\n' "$(date -u +%FT%TZ)"
  set -x
  git status --short --branch
  git rev-parse HEAD
  git diff -- "$backend"
  before=$(source_hashes)
  [[ ! -e "$go_probe" && ! -L "$go_probe" && ! -e "$ts_probe" && ! -L "$ts_probe" ]]
  trap 'rm -f -- "$go_probe" "$ts_probe"' EXIT
  trap 'exit 130' INT
  trap 'exit 143' TERM
  cp -- "$scratch/read14_gateway_probe_test.go" "$go_probe"
  cp -- "$scratch/read14_gateway_probe.ts" "$ts_probe"
  GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -count=1 -run '^TestRead14GatewayProbeCapture$' -v ./backend/api/documents/v3alpha
  bun run "$ts_probe"
  sha256sum "$READ14_GATEWAY_CAPTURE"/*
  [[ "$before" == "$(source_hashes)" ]]
  printf 'Verified source hashes before/after:\n%s\n' "$before"
) 9<>"$HOME/.heavy.lock"
[[ ! -e "$go_probe" && ! -e "$ts_probe" ]]
printf 'Temporary worktree probes removed.\n'

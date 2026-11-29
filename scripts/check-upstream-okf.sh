#!/usr/bin/env bash
# check-upstream-okf.sh — compares binder's pinned upstream OKF spec manifest
# (scripts/upstream-okf.json) against live open-knowledge-format/open-knowledge-format
# SPEC.md and okfcli/okf releases.
#
# Exits 0 when upstream SPEC.md and okfcli/okf match the pinned manifest.
# Exits 1 when upstream SPEC.md or okfcli/okf has moved, printing the exact
# commit/hash/tag delta so maintainers can review and run `okf-migrate`.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MANIFEST="$ROOT/scripts/upstream-okf.json"

read_json() {
  python3 -c 'import json, sys; print(json.load(open(sys.argv[1]))[sys.argv[2]])' "$MANIFEST" "$1"
}

UPSTREAM_REPO="$(read_json upstream_repo)"
SPEC_PATH="$(read_json spec_path)"
PINNED_SHA="$(read_json spec_sha256)"
PINNED_COMMIT="$(read_json commit_sha)"
OKFCLI_REPO="$(read_json okfcli_repo)"
PINNED_OKFCLI="$(read_json okfcli_version)"

LIVE_SPEC_URL="https://raw.githubusercontent.com/${UPSTREAM_REPO}/main/${SPEC_PATH}"
LIVE_SHA="$(curl -fsSL "$LIVE_SPEC_URL" | shasum -a 256 | awk '{print $1}')"

DRIFT=0

if [[ "$LIVE_SHA" == "$PINNED_SHA" ]]; then
  echo "OK    upstream ${UPSTREAM_REPO}/${SPEC_PATH} matches pinned sha256 (${PINNED_SHA:0:12})"
else
  echo "DRIFT upstream ${UPSTREAM_REPO}/${SPEC_PATH} changed!"
  echo "      pinned: ${PINNED_SHA} (commit ${PINNED_COMMIT:0:12})"
  echo "      live:   ${LIVE_SHA}"
  echo "      compare: https://github.com/${UPSTREAM_REPO}/compare/${PINNED_COMMIT}...main"
  DRIFT=1
fi

LIVE_OKFCLI="$(curl -fsSL "https://api.github.com/repos/${OKFCLI_REPO}/releases/latest" | python3 -c 'import json,sys; print(json.load(sys.stdin).get("tag_name",""))')"
if [[ -n "$LIVE_OKFCLI" && "$LIVE_OKFCLI" == "$PINNED_OKFCLI" ]]; then
  echo "OK    upstream ${OKFCLI_REPO} release matches pinned ${PINNED_OKFCLI}"
elif [[ -n "$LIVE_OKFCLI" ]]; then
  echo "DRIFT upstream ${OKFCLI_REPO} has newer release: ${LIVE_OKFCLI} (pinned: ${PINNED_OKFCLI})"
  DRIFT=1
fi

exit "$DRIFT"

#!/usr/bin/env bash
# Local CI — runs every CI check that can run on this machine, so you
# don't have to wait for (or trust) GitHub CI for the Linux-runnable set.
# GitHub CI (push to main) is the second gate, not the first.
set -euo pipefail

cd "$(dirname "$0")/.."

echo "=== local-ci: Oh-My-Learner ==="
fail=0

run() {
  echo ""
  echo "--- $* ---"
  if ! "$@"; then
    echo "!!! FAILED: $*"
    fail=1
  fi
}

run gofmt -l .
run go vet ./...
run go build ./...
run go test -race ./... -count=1 -timeout=60s

# Secrets scan (matches CI secrets_scan step)
if command -v gitleaks >/dev/null 2>&1; then
  run gitleaks detect --source . --verbose
else
  echo "--- gitleaks not installed; skipping (see https://github.com/gitleaks/gitleaks) ---"
fi

# Commit message lint (matches .commitlintrc.json)
if command -v commitlint >/dev/null 2>&1; then
  echo "--- commitlint: check last commit message ---"
  commitlint --from HEAD~1 --to HEAD || { echo "!!! FAILED: commitlint"; fail=1; }
else
  echo "--- commitlint not installed; skipping (install: npm i -g @commitlint/cli @commitlint/config-conventional) ---"
fi

# Dependency updates — dev-first alternative to dependabot: run this, then
# commit upgrades on dev and ship them like any other change (T1 quarterly).
if command -v go >/dev/null 2>&1; then
  echo "--- dependency status (go list -m -u, informational) ---"
  go list -m -u -m all 2>/dev/null | awk '$3 != "" {print "UPDATE:", $1, $2, "->", $3}' | head -20 || true
else
  echo "--- go not installed; skipping ---"
fi

echo ""
if [ "$fail" -eq 0 ]; then
  echo "=== local-ci: ALL CHECKS PASSED ==="
else
  echo "=== local-ci: SOME CHECKS FAILED (see above) ==="
  exit 1
fi

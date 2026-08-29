# TECH_DEBT_AUDIT.md: Technical Debt Triage

> **Audit date:** 2026-08-29
> **Scope:** Oh-My-Learner full codebase
> **Methodology:** 9-dimension scan (structure, style, test, build, deps, docs, security, performance, maintainability)

## Debt Inventory

### TD-001: coverage.out Committed to Repo

- **Severity:** low
- **Effort:** 5 min
- **Status:** resolved
- **Location:** root `coverage.out`
- **Finding:** Build artifact present on disk. Whitelist `.gitignore` already blocks tracking (`git ls-files coverage.out` empty). Add explicit entry for clarity.
- **Fix:** Add `coverage.out` to `.gitignore` explicit list.

### TD-002: Root Directory Bloat — SPEC-as-built.md & SPEC-plan.md

- **Severity:** medium
- **Effort:** 15 min
- **Status:** resolved
- **Location:** root `SPEC-as-built.md` (424L), `SPEC-plan.md` (167L)
- **Finding:** 8 markdown files at root violates flat-root convention. SPEC-as-built and SPEC-plan are planning artifacts that belong in `docs/`.
- **Fix:** Move to `docs/`, add deprecation headers pointing to `SPECIFICATION.md`.

### TD-003: RULES.md Oversized (471L)

- **Severity:** low
- **Effort:** 30 min (defer)
- **Status:** open
- **Location:** root `RULES.md`
- **Finding:** 471 lines — constitutional rules + bootstrap protocol + stop rules + verification gates + test philosophy + failure patterns all in one file. Functional but hard to navigate.
- **Recommendation:** Split into `RULES.md` (constitution only) + `docs/BOOTSTRAP.md` (protocol). Deferred — not blocking.

### TD-004: Stale Test Count in RULES.md

- **Severity:** low
- **Effort:** 5 min
- **Status:** resolved
- **Location:** `RULES.md` references "26 tests"
- **Finding:** reviews/v3 flagged stale count. Actual: 92 test functions.
- **Fix:** Update count in RULES.md.

### TD-005: EXPLAINER.md References Non-existent File

- **Severity:** low
- **Effort:** 5 min
- **Status:** resolved
- **Location:** `docs/EXPLAINER.md` references `agent/generator.go`
- **Finding:** reviews/v3 flagged. The file `agent/agent.go` exists and contains generation logic. Reference needs update.
- **Fix:** Update reference to `agent/agent.go`.

### TD-006: Unchecked DB Errors in storage.go

- **Severity:** medium
- **Effort:** 20 min
- **Status:** open
- **Location:** `core/storage.go` — 4 instances of `_, _ = db.Exec()`
- **Finding:** reviews/v3 flagged. Non-critical metadata writes (daily_activity, streaks) silently ignore errors.
- **Recommendation:** Log errors at minimum. Full fix: propagate or wrap.

### TD-007: Stale CHANGELOG.md

- **Severity:** low
- **Effort:** 10 min
- **Status:** open
- **Location:** root `CHANGELOG.md` (17L)
- **Finding:** 17 lines, last entry appears outdated. Needs sync with actual release state.
- **Recommendation:** Update with current v3 status.

### TD-008: ARCHITECTURE.md Test Count Stale

- **Severity:** low
- **Effort:** 5 min
- **Status:** resolved
- **Location:** `docs/ARCHITECTURE.md` references "26 tests"
- **Finding:** Quality guarantees section claims 26 tests. Actual: 92.
- **Fix:** Update count.

## Severity × Effort Matrix

| | Low Effort (< 15 min) | Medium Effort (15-60 min) | High Effort (> 1 hr) |
|---|---|---|---|
| **High Severity** | — | — | — |
| **Medium Severity** | — | TD-006 | — |
| **Low Severity** | TD-001, TD-004, TD-005, TD-008 | TD-002, TD-007 | TD-003 |

## Summary

- **Total items:** 8
- **Resolved:** 5 (TD-001, TD-002, TD-004, TD-005, TD-008)
- **Open:** 3 (TD-003, TD-006, TD-007)
- **No high-severity items**

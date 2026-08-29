# FEATURES.md: Standing Feature & Behavior Inventory

> **Backfill note:** this inventory was created at the REVIEW gate (August 2026) for a codebase that shipped before the inventory discipline landed. Every feature below is `applied` (implemented, tested, spec-synced). Tests anchor to features via the Test Anchoring tables; per-test F-### tags are the forward convention. FR-## traceability added to SPECIFICATION.md (§16).

## Lifecycle

```
proposed -> approved -> applied -> archived
```

| Status | Meaning | Can be shipped? |
| --- | --- | --- |
| `proposed` | Intended, not yet ratified into V1 | No |
| `approved` | In V1 scope (IN SCOPE, RULES section 5) | No: needs `applied` |
| `applied` | Implemented, tests anchored, spec-synced | Yes |
| `archived` | Removed/superseded; entry kept for history | No |

## Features

### F-001: FSRS Scheduler (Spaced Repetition Engine)

- **Status:** applied
- **Reviewed:** 2026-08-29 (review cadence: 6 months)

**Behavior Contract:** Preconditions: card with valid state (new, learning, review, relearning). Postconditions: next review date, stability, difficulty computed per FSRS-4.5 algorithm. Invariants: easiness factor clamped ≥1.3; intervals monotonically increase across successful reviews; quality grade 0-5 maps to FSRS grade. Error cases: invalid card state returns error; negative quality rejected.

**Test Anchoring:**

| Test file / name | Covers |
|---|---|
| `core/scheduler_fsrs_test.go` | `TestFSRSReviewCard_NewCardEasy`, `TestFSRSReviewCard_NewCardAgain`, `TestFSRSReviewCard_HardPenalty`, `TestFSRSReviewCard_MaxInterval`, `TestFSRSReviewCard_Sequence`, `TestFSRSReviewCard_ImplementsInterface` |
| `core/scheduler_test.go` | `TestReviewCard_PerfectRecall`, `TestReviewCard_SecondReview`, `TestReviewCard_ThirdReview`, `TestReviewCard_FailedReview`, `TestReviewCard_EasinessFactorFloor`, `TestQualityToFSRSGrade`, `TestRetrievability`, `TestStabilityAfterRecall`, `TestStabilityAfterForget`, `TestDifficultyClamp` |
| `core/core_test.go` | `TestDefaultCardState` |

### F-002: Subject TOML Pack System

- **Status:** applied
- **Reviewed:** 2026-08-29

**Behavior Contract:** Preconditions: valid TOML file in `subjects/` directory. Postconditions: parsed `SubjectPack` struct with name, id, description, templates, prerequisites. Invariants: missing optional fields use defaults; invalid TOML returns parse error. Error cases: nonexistent pack returns "not found"; malformed TOML returns `ParseError`.

**Test Anchoring:**

| Test file / name | Covers |
|---|---|
| `core/storage_subjects_test.go` | `TestLoadSubjectPack`, `TestLoadSubjectPack_InvalidTOML`, `TestShowSubjectOverview_Empty`, `TestShowSubjectOverview_WithSubject`, `TestShowSubjectOverview_WithPrerequisites`, `TestShowSubjectDetail_NotFound`, `TestShowSubjectDetail_Found`, `TestShowSubjectDetail_WithPrereqs`, `TestShowSubjectDetail_FindsByName` |
| `core/templater_test.go` | `TestRenderTemplate`, `TestRenderTemplate_MissingVariableError`, `TestRenderTemplate_EmptyVariableError`, `TestRenderTemplate_SingleVariable`, `TestRenderTemplate_WithSubjectPackRoundtrip` |

### F-003: SQLite Storage Layer

- **Status:** applied
- **Reviewed:** 2026-08-29

**Behavior Contract:** Preconditions: valid DB path or in-memory path (`:memory:`). Postconditions: WAL-mode SQLite with 7 tables (cards, reviews, subjects, templates, daily_activity, knowledge_types, subject_metadata). Invariants: all writes use prepared statements; concurrent reads safe; schema auto-migration on open. Error cases: locked DB returns timeout error; corrupt DB returns repair suggestion.

**Test Anchoring:**

| Test file / name | Covers |
|---|---|
| `core/storage_test.go` | `TestGetDBPath`, `TestConfigDir`, `TestDailyReviewLimit_Default`, `TestReviewModeDefault`, `TestUpdateNonExistentCard`, `TestSubjectDueCountsEmpty` |
| `core/storage_subjects_test.go` | `TestStreakTracking`, `TestStreakTracking_MissThreeDays_Resets`, `TestDueCardsWithKnowledgeTypeFilter`, `TestDailyActivityLogging`, `TestWeeklyRetentionFromReviews` |

### F-004: Cobra CLI Framework

- **Status:** applied
- **Reviewed:** 2026-08-29

**Behavior Contract:** Preconditions: binary in PATH. Postconditions: 8 subcommands (add, review, explore, report, hook, map, status, config) with `--help` and `--version`. Invariants: all commands share global `--db` flag; unknown commands return usage hint; help text includes all subcommands. Error cases: missing required args returns Cobra usage error.

**Test Anchoring:**

| Test file / name | Covers |
|---|---|
| `cmd/cmd_test.go` | `TestHelpIncludesCommands`, `TestRootCommandNoArgs`, `TestInvalidCommand`, `TestSubcommandHelp` |
| `cmd/helpers_test.go` | `TestPercentComplete`, `TestDisplayQuestion_Standard`, `TestDisplayQuestion_CodeTrace`, `TestDisplayQuestion_DebugFind`, `TestDisplayQuestion_ExplainWhy`, `TestDisplayAnswer_Standard`, `TestDisplayAnswer_CodeTrace`, `TestShowNextReview_Tomorrow`, `TestShowNextReview_InDays`, `TestFindSubjectPack_NotFound`, `TestFindSubjectPack_Found`, `TestPrintChain_NoPrereqs`, `TestPrintChain_Transitive`, `TestPrintChain_CycleDetection`, `TestPrintChain_FallbackToID`, `TestPrintChain_MultiplePrereqs`, `TestPrintChain_IndentIncreasesDepth` |

### F-005: Interactive Review Session

- **Status:** applied
- **Reviewed:** 2026-08-29

**Behavior Contract:** Preconditions: at least one due card in DB. Postconditions: card displayed, answer revealed, quality grade recorded, next review date updated. Invariants: review loop continues until user quits; daily limit enforced; knowledge type filter applied. Error cases: no due cards returns "nothing due" message; DB write failure rolls back session.

**Test Anchoring:**

| Test file / name | Covers |
|---|---|
| `cmd/cmd_test.go` | `TestShowNextReview_Tomorrow`, `TestShowNextReview_InDays` |
| `core/scheduler_test.go` | `TestStreakTracking`, `TestStreakTracking_MissThreeDays_Resets`, `TestDueCardsWithKnowledgeTypeFilter`, `TestDailyActivityLogging` |

### F-006: Template Generation System

- **Status:** applied
- **Reviewed:** 2026-08-29

**Behavior Contract:** Preconditions: subject pack with templates defined. Postconditions: generated card content from template with variable substitution. Invariants: missing required variables produce error (not silent empty); template roundtrip preserves structure. Error cases: undefined variable returns `MissingVariableError`; empty variable returns `EmptyVariableError`.

**Test Anchoring:**

| Test file / name | Covers |
|---|---|
| `core/templater_test.go` | `TestRenderTemplate`, `TestRenderTemplate_MissingVariableError`, `TestRenderTemplate_EmptyVariableError`, `TestRenderTemplate_SingleVariable`, `TestRenderTemplate_WithSubjectPackRoundtrip` |
| `core/storage_subjects_test.go` | `TestTemplateKnowledgeTypeField` |

### F-007: Card Knowledge Type System

- **Status:** applied
- **Reviewed:** 2026-08-29

**Behavior Contract:** Preconditions: card with associated knowledge type. Postconditions: knowledge type used for filtering, display, and analytics. Invariants: knowledge types are string constants (CodeTrace, ExplainWhy, DebugFind, Standard); filtering is case-sensitive; unknown types pass through without error. Error cases: N/A (filtering by unknown type returns empty set).

**Test Anchoring:**

| Test file / name | Covers |
|---|---|
| `core/storage_subjects_test.go` | `TestKnowledgeTypeConstants`, `TestTemplateKnowledgeTypeField`, `TestDueCardsWithKnowledgeTypeFilter` |
| `cmd/helpers_test.go` | `TestDisplayQuestion_CodeTrace`, `TestDisplayQuestion_DebugFind`, `TestDisplayQuestion_ExplainWhy` |

### F-008: AI Card Generation (DeepSeek Agent)

- **Status:** applied
- **Reviewed:** 2026-08-29

**Behavior Contract:** Preconditions: valid API key (or env var `DEEPSEEK_API_KEY`). Postconditions: structured card response parsed from AI output. Invariants: agent gracefully handles missing key; mixed validity responses are filtered; garbage input returns empty. Error cases: no API key returns `NoAPIKey` error; invalid JSON returns parse error.

**Test Anchoring:**

| Test file / name | Covers |
|---|---|
| `agent/agent_test.go` | `TestNewDeepSeekAgent_NoKey`, `TestNewDeepSeekAgent_WithKey`, `TestGenerateCards_MockServer` |
| `agent/generator_test.go` | `TestParseCardsResponse_Valid`, `TestParseCardsResponse_MarkdownWrapped`, `TestParseCardsResponse_Garbage`, `TestParseCardsResponse_Empty`, `TestParseCardsResponse_InvalidTypes`, `TestParseCardsResponse_KnowledgeTypes`, `TestParseCardsResponse_MixedValidity`, `TestParseCardsResponse_AllInvalid` |

---

> **Relationship to SPECIFICATION.md:** SPECIFICATION.md is the static locked scope document. This file is the living reference. When a feature is added or removed, update this file first, then sync SPECIFICATION.md at the next review gate.

package cmd

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/B67687/Oh-My-Learner/core"
	"github.com/google/uuid"
)

// newCmdTestStorage creates a temp storage in the cmd package for testing.
func newCmdTestStorage(t *testing.T) *core.Storage {
	t.Helper()
	s, err := core.NewStorage(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatalf("NewStorage failed: %v", err)
	}
	return s
}

// insertCmdTestCard inserts a card into the given storage.
func insertCmdTestCard(t *testing.T, s *core.Storage, subjectID string, kt core.KnowledgeType) {
	t.Helper()
	tmpl := core.Template{
		ID:               subjectID + "-test-card",
		SubjectID:        subjectID,
		KnowledgeType:    kt,
		Type:             core.TemplateStandard,
		QuestionTemplate: "Q: test?",
		AnswerTemplate:   "A: test answer.",
		Variables:        nil,
	}
	if err := s.InsertCard(core.DefaultCardState(uuid.NewString(), subjectID), tmpl); err != nil {
		t.Fatalf("InsertCard failed: %v", err)
	}
}

// captureStdout runs fn while capturing os.Stdout and returns the output.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	fn()

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	return buf.String()
}

// ── showSubjectOverview ────────────────────────────────────────────────────

func TestShowSubjectOverview_Empty(t *testing.T) {
	s := newCmdTestStorage(t)
	defer s.Close()

	output := captureStdout(t, func() {
		if err := showSubjectOverview(s, time.Now()); err != nil {
			t.Fatalf("showSubjectOverview failed: %v", err)
		}
	})

	if !strings.Contains(output, "No subjects installed") {
		t.Errorf("expected 'No subjects installed' for empty storage, got: %s", output)
	}
}

func TestShowSubjectOverview_WithSubject(t *testing.T) {
	s := newCmdTestStorage(t)
	defer s.Close()

	if err := s.UpsertSubject("go-basics", "Go Basics"); err != nil {
		t.Fatalf("UpsertSubject failed: %v", err)
	}
	insertCmdTestCard(t, s, "go-basics", core.KnowledgeDeclarative)

	output := captureStdout(t, func() {
		if err := showSubjectOverview(s, time.Now()); err != nil {
			t.Fatalf("showSubjectOverview failed: %v", err)
		}
	})

	if !strings.Contains(output, "Go Basics") {
		t.Errorf("expected subject name 'Go Basics' in output, got: %s", output)
	}
	// Overview shows subject name, not ID.
	if !strings.Contains(output, "1") {
		t.Errorf("expected card count '1' in output, got: %s", output)
	}
}

func TestShowSubjectOverview_WithPrerequisites(t *testing.T) {
	s := newCmdTestStorage(t)
	defer s.Close()

	if err := s.UpsertSubject("go-adv", "Go Advanced"); err != nil {
		t.Fatalf("UpsertSubject failed: %v", err)
	}
	if err := s.SetPrerequisites("go-adv", []string{"go-basics"}); err != nil {
		t.Fatalf("SetPrerequisites failed: %v", err)
	}
	insertCmdTestCard(t, s, "go-adv", core.KnowledgeProcedural)

	output := captureStdout(t, func() {
		if err := showSubjectOverview(s, time.Now()); err != nil {
			t.Fatalf("showSubjectOverview failed: %v", err)
		}
	})

	if !strings.Contains(output, "need:") {
		t.Errorf("expected prerequisite display 'need:' in output, got: %s", output)
	}
}

// ── showSubjectDetail ──────────────────────────────────────────────────────

func TestShowSubjectDetail_NotFound(t *testing.T) {
	s := newCmdTestStorage(t)
	defer s.Close()

	err := showSubjectDetail(s, "nonexistent", time.Now())
	if err == nil {
		t.Fatal("expected error for nonexistent subject, got nil")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected 'not found' in error, got: %v", err)
	}
}

func TestShowSubjectDetail_Found(t *testing.T) {
	s := newCmdTestStorage(t)
	defer s.Close()

	if err := s.UpsertSubject("rust-basics", "Rust Basics"); err != nil {
		t.Fatalf("UpsertSubject failed: %v", err)
	}
	insertCmdTestCard(t, s, "rust-basics", core.KnowledgeDeclarative)
	insertCmdTestCard(t, s, "rust-basics", core.KnowledgeProcedural)

	output := captureStdout(t, func() {
		if err := showSubjectDetail(s, "rust-basics", time.Now()); err != nil {
			t.Fatalf("showSubjectDetail failed: %v", err)
		}
	})

	if !strings.Contains(output, "Rust Basics") {
		t.Errorf("expected subject name 'Rust Basics' in output, got: %s", output)
	}
	if !strings.Contains(output, "rust-basics") {
		t.Errorf("expected subject ID 'rust-basics' in output, got: %s", output)
	}
	if !strings.Contains(output, "2 total") {
		t.Errorf("expected '2 total' in output, got: %s", output)
	}
	if !strings.Contains(output, "No prerequisites") {
		t.Errorf("expected 'No prerequisites' in output, got: %s", output)
	}
}

func TestShowSubjectDetail_WithPrereqs(t *testing.T) {
	s := newCmdTestStorage(t)
	defer s.Close()

	if err := s.UpsertSubject("go-basics", "Go Basics"); err != nil {
		t.Fatalf("UpsertSubject failed: %v", err)
	}
	if err := s.UpsertSubject("go-adv", "Go Advanced"); err != nil {
		t.Fatalf("UpsertSubject failed: %v", err)
	}
	if err := s.SetPrerequisites("go-adv", []string{"go-basics"}); err != nil {
		t.Fatalf("SetPrerequisites failed: %v", err)
	}
	insertCmdTestCard(t, s, "go-adv", core.KnowledgeProcedural)

	output := captureStdout(t, func() {
		if err := showSubjectDetail(s, "go-adv", time.Now()); err != nil {
			t.Fatalf("showSubjectDetail failed: %v", err)
		}
	})

	if !strings.Contains(output, "Prerequisites:") {
		t.Errorf("expected 'Prerequisites:' in output, got: %s", output)
	}
}

func TestShowSubjectDetail_FindsByName(t *testing.T) {
	s := newCmdTestStorage(t)
	defer s.Close()

	if err := s.UpsertSubject("py-basics", "Python Basics"); err != nil {
		t.Fatalf("UpsertSubject failed: %v", err)
	}
	insertCmdTestCard(t, s, "py-basics", core.KnowledgeDeclarative)

	// Search by name instead of ID.
	output := captureStdout(t, func() {
		if err := showSubjectDetail(s, "Python Basics", time.Now()); err != nil {
			t.Fatalf("showSubjectDetail failed: %v", err)
		}
	})

	if !strings.Contains(output, "Python Basics") {
		t.Errorf("expected 'Python Basics' in output, got: %s", output)
	}
}

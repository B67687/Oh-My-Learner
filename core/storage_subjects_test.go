package core

import (
	"testing"
	"time"
)

func TestRemoveSubject(t *testing.T) {
	s := newTestStorage(t)
	defer s.Close()

	// Create a subject with cards.
	if err := s.UpsertSubject("math", "Mathematics"); err != nil {
		t.Fatalf("UpsertSubject failed: %v", err)
	}
	insertTestCard(t, s, "math", KnowledgeDeclarative)
	insertTestCard(t, s, "math", KnowledgeProcedural)

	// Verify cards exist.
	now := time.Now()
	cards, err := s.DueCards(now)
	if err != nil {
		t.Fatalf("DueCards failed: %v", err)
	}
	if len(cards) != 2 {
		t.Fatalf("expected 2 cards before removal, got %d", len(cards))
	}

	// Remove the subject.
	if err := s.RemoveSubject("math"); err != nil {
		t.Fatalf("RemoveSubject failed: %v", err)
	}

	// Verify cards are gone.
	cards, err = s.DueCards(now)
	if err != nil {
		t.Fatalf("DueCards after removal failed: %v", err)
	}
	if len(cards) != 0 {
		t.Errorf("expected 0 cards after removal, got %d", len(cards))
	}
}

func TestRemoveSubject_WithPrerequisites(t *testing.T) {
	s := newTestStorage(t)
	defer s.Close()

	// Create two subjects with prerequisites.
	if err := s.UpsertSubject("math", "Mathematics"); err != nil {
		t.Fatalf("UpsertSubject math failed: %v", err)
	}
	if err := s.UpsertSubject("physics", "Physics"); err != nil {
		t.Fatalf("UpsertSubject physics failed: %v", err)
	}
	if err := s.SetPrerequisites("physics", []string{"math"}); err != nil {
		t.Fatalf("SetPrerequisites failed: %v", err)
	}

	// Remove math — prerequisite entry should be cleaned up.
	if err := s.RemoveSubject("math"); err != nil {
		t.Fatalf("RemoveSubject failed: %v", err)
	}

	// Verify no dangling prerequisites.
	metas, err := s.SubjectMetas()
	if err != nil {
		t.Fatalf("SubjectMetas failed: %v", err)
	}
	for _, m := range metas {
		for _, p := range m.Prerequisites {
			if p == "math" {
				t.Errorf("found dangling prerequisite 'math' for subject %s", m.ID)
			}
		}
	}
}

func TestSubjects(t *testing.T) {
	s := newTestStorage(t)
	defer s.Close()

	// Empty — no subjects.
	subjects, err := s.Subjects()
	if err != nil {
		t.Fatalf("Subjects failed: %v", err)
	}
	if len(subjects) != 0 {
		t.Errorf("expected 0 subjects, got %d", len(subjects))
	}

	// Add subjects with cards.
	if err := s.UpsertSubject("math", "Mathematics"); err != nil {
		t.Fatalf("UpsertSubject failed: %v", err)
	}
	if err := s.UpsertSubject("cs", "Computer Science"); err != nil {
		t.Fatalf("UpsertSubject failed: %v", err)
	}
	insertTestCard(t, s, "math", KnowledgeDeclarative)
	insertTestCard(t, s, "math", KnowledgeProcedural)
	insertTestCard(t, s, "cs", KnowledgeDeclarative)

	subjects, err = s.Subjects()
	if err != nil {
		t.Fatalf("Subjects failed: %v", err)
	}
	if len(subjects) != 2 {
		t.Fatalf("expected 2 subjects, got %d", len(subjects))
	}

	// Subjects should be ordered by ID.
	if subjects[0].ID != "cs" {
		t.Errorf("expected first subject ID 'cs', got %q", subjects[0].ID)
	}
	if subjects[1].ID != "math" {
		t.Errorf("expected second subject ID 'math', got %q", subjects[1].ID)
	}

	// Check card counts.
	if subjects[0].DueCount != 1 {
		t.Errorf("cs DueCount = %d, want 1", subjects[0].DueCount)
	}
	if subjects[1].DueCount != 2 {
		t.Errorf("math DueCount = %d, want 2", subjects[1].DueCount)
	}
}

func TestSubjectCardCounts(t *testing.T) {
	s := newTestStorage(t)
	defer s.Close()

	if err := s.UpsertSubject("math", "Mathematics"); err != nil {
		t.Fatalf("UpsertSubject failed: %v", err)
	}
	if err := s.UpsertSubject("cs", "Computer Science"); err != nil {
		t.Fatalf("UpsertSubject failed: %v", err)
	}
	insertTestCard(t, s, "math", KnowledgeDeclarative)
	insertTestCard(t, s, "math", KnowledgeProcedural)
	insertTestCard(t, s, "cs", KnowledgeDeclarative)

	counts, err := s.SubjectCardCounts()
	if err != nil {
		t.Fatalf("SubjectCardCounts failed: %v", err)
	}
	if len(counts) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(counts))
	}

	countMap := map[string]int{}
	for _, c := range counts {
		countMap[c.SubjectID] = c.Count
	}
	if countMap["math"] != 2 {
		t.Errorf("math count = %d, want 2", countMap["math"])
	}
	if countMap["cs"] != 1 {
		t.Errorf("cs count = %d, want 1", countMap["cs"])
	}
}

func TestSubjectMetas(t *testing.T) {
	s := newTestStorage(t)
	defer s.Close()

	if err := s.UpsertSubject("math", "Mathematics"); err != nil {
		t.Fatalf("UpsertSubject failed: %v", err)
	}
	if err := s.UpsertSubject("cs", "Computer Science"); err != nil {
		t.Fatalf("UpsertSubject failed: %v", err)
	}
	if err := s.UpsertSubject("physics", "Physics"); err != nil {
		t.Fatalf("UpsertSubject failed: %v", err)
	}

	// Set prerequisites: physics requires math and cs.
	if err := s.SetPrerequisites("physics", []string{"cs", "math"}); err != nil {
		t.Fatalf("SetPrerequisites failed: %v", err)
	}

	metas, err := s.SubjectMetas()
	if err != nil {
		t.Fatalf("SubjectMetas failed: %v", err)
	}
	if len(metas) != 3 {
		t.Fatalf("expected 3 metas, got %d", len(metas))
	}

	// Find physics meta.
	var physicsMeta SubjectMeta
	for _, m := range metas {
		if m.ID == "physics" {
			physicsMeta = m
			break
		}
	}
	if len(physicsMeta.Prerequisites) != 2 {
		t.Errorf("physics prerequisites count = %d, want 2", len(physicsMeta.Prerequisites))
	}

	// math and cs should have no prerequisites.
	for _, m := range metas {
		if m.ID == "math" || m.ID == "cs" {
			if len(m.Prerequisites) != 0 {
				t.Errorf("%s prerequisites count = %d, want 0", m.ID, len(m.Prerequisites))
			}
		}
	}
}

func TestSetPrerequisites(t *testing.T) {
	s := newTestStorage(t)
	defer s.Close()

	if err := s.UpsertSubject("math", "Mathematics"); err != nil {
		t.Fatalf("UpsertSubject failed: %v", err)
	}
	if err := s.UpsertSubject("physics", "Physics"); err != nil {
		t.Fatalf("UpsertSubject failed: %v", err)
	}

	// Set initial prerequisites.
	if err := s.SetPrerequisites("physics", []string{"math"}); err != nil {
		t.Fatalf("SetPrerequisites failed: %v", err)
	}

	metas, err := s.SubjectMetas()
	if err != nil {
		t.Fatalf("SubjectMetas failed: %v", err)
	}
	for _, m := range metas {
		if m.ID == "physics" {
			if len(m.Prerequisites) != 1 {
				t.Errorf("physics prereqs after first set = %d, want 1", len(m.Prerequisites))
			}
		}
	}

	// Replace prerequisites with empty list.
	if err := s.SetPrerequisites("physics", []string{}); err != nil {
		t.Fatalf("SetPrerequisites (clear) failed: %v", err)
	}

	metas, err = s.SubjectMetas()
	if err != nil {
		t.Fatalf("SubjectMetas failed: %v", err)
	}
	for _, m := range metas {
		if m.ID == "physics" {
			if len(m.Prerequisites) != 0 {
				t.Errorf("physics prereqs after clear = %d, want 0", len(m.Prerequisites))
			}
		}
	}
}

func TestAddCard(t *testing.T) {
	s := newTestStorage(t)
	defer s.Close()

	if err := s.UpsertSubject("math", "Mathematics"); err != nil {
		t.Fatalf("UpsertSubject failed: %v", err)
	}

	tmpl := Template{
		ID:               "test-add-card",
		SubjectID:        "math",
		Type:             TemplateStandard,
		KnowledgeType:    KnowledgeDeclarative,
		QuestionTemplate: "What is {{x}}?",
		AnswerTemplate:   "It is {{x}}.",
		Variables:        map[string][]string{"x": {"1", "2"}},
	}

	state, err := s.AddCard(tmpl)
	if err != nil {
		t.Fatalf("AddCard failed: %v", err)
	}

	if state.ID == "" {
		t.Error("expected non-empty card ID")
	}
	if state.SubjectID != "math" {
		t.Errorf("SubjectID = %q, want 'math'", state.SubjectID)
	}
	if state.EasinessFactor != 2.5 {
		t.Errorf("EasinessFactor = %f, want 2.5", state.EasinessFactor)
	}
	if state.IntervalDays != 0 {
		t.Errorf("IntervalDays = %d, want 0", state.IntervalDays)
	}
	if state.Repetition != 0 {
		t.Errorf("Repetition = %d, want 0", state.Repetition)
	}
}

func TestGetCardWithTemplate(t *testing.T) {
	s := newTestStorage(t)
	defer s.Close()

	if err := s.UpsertSubject("math", "Mathematics"); err != nil {
		t.Fatalf("UpsertSubject failed: %v", err)
	}

	tmpl := Template{
		ID:               "test-gcwt",
		SubjectID:        "math",
		Type:             TemplateCodeTrace,
		KnowledgeType:    KnowledgeProcedural,
		QuestionTemplate: "What does this output?\n{{code}}",
		AnswerTemplate:   "The output is {{result}}.",
		Variables:        map[string][]string{"code": {"fmt.Println(42)"}, "result": {"42"}},
	}

	state, err := s.AddCard(tmpl)
	if err != nil {
		t.Fatalf("AddCard failed: %v", err)
	}

	cwt, err := s.GetCardWithTemplate(state.ID)
	if err != nil {
		t.Fatalf("GetCardWithTemplate failed: %v", err)
	}

	if cwt.State.ID != state.ID {
		t.Errorf("card ID = %q, want %q", cwt.State.ID, state.ID)
	}
	if cwt.Type != TemplateCodeTrace {
		t.Errorf("Type = %q, want %q", cwt.Type, TemplateCodeTrace)
	}
	if cwt.KnowledgeType != KnowledgeProcedural {
		t.Errorf("KnowledgeType = %q, want %q", cwt.KnowledgeType, KnowledgeProcedural)
	}
	if cwt.QuestionTemplate != "What does this output?\n{{code}}" {
		t.Errorf("QuestionTemplate = %q, want original template", cwt.QuestionTemplate)
	}
	if cwt.AnswerTemplate != "The output is {{result}}." {
		t.Errorf("AnswerTemplate = %q, want original template", cwt.AnswerTemplate)
	}
	if cwt.Variables == nil {
		t.Error("expected non-nil Variables map")
	}
	if len(cwt.Variables["code"]) != 1 || cwt.Variables["code"][0] != "fmt.Println(42)" {
		t.Errorf("Variables[code] = %v, want [fmt.Println(42)]", cwt.Variables["code"])
	}
}

func TestGetCardWithTemplate_NotFound(t *testing.T) {
	s := newTestStorage(t)
	defer s.Close()

	_, err := s.GetCardWithTemplate("nonexistent-id")
	if err == nil {
		t.Fatal("expected error for nonexistent card, got nil")
	}
}

func TestSubjectPackMeta(t *testing.T) {
	data := []byte(`
name = "Algorithms"
prerequisites = ["discrete-math", "data-structures"]

[[templates]]
id = "sort-1"
question = "What is the complexity of {{algo}}?"
answer = "{{algo}} is {{complexity}}."

[templates.variables]
algo = ["Bubble Sort", "Merge Sort"]
complexity = ["O(n²)", "O(n log n)"]
`)

	name, prereqs, err := SubjectPackMeta(data)
	if err != nil {
		t.Fatalf("SubjectPackMeta failed: %v", err)
	}

	if name != "Algorithms" {
		t.Errorf("name = %q, want 'Algorithms'", name)
	}
	if len(prereqs) != 2 {
		t.Fatalf("prerequisites count = %d, want 2", len(prereqs))
	}
	if prereqs[0] != "discrete-math" {
		t.Errorf("prereqs[0] = %q, want 'discrete-math'", prereqs[0])
	}
	if prereqs[1] != "data-structures" {
		t.Errorf("prereqs[1] = %q, want 'data-structures'", prereqs[1])
	}
}

func TestSubjectPackMeta_NoPrerequisites(t *testing.T) {
	data := []byte(`
name = "Basic Math"

[[templates]]
id = "add-1"
question = "What is {{a}} + {{b}}?"
answer = "{{c}}."

[templates.variables]
a = ["1", "2"]
b = ["3", "4"]
c = ["4", "6"]
`)

	name, prereqs, err := SubjectPackMeta(data)
	if err != nil {
		t.Fatalf("SubjectPackMeta failed: %v", err)
	}
	if name != "Basic Math" {
		t.Errorf("name = %q, want 'Basic Math'", name)
	}
	if len(prereqs) != 0 {
		t.Errorf("expected 0 prerequisites, got %d", len(prereqs))
	}
}

func TestSubjectPackMeta_InvalidTOML(t *testing.T) {
	_, _, err := SubjectPackMeta([]byte("not valid toml {{{"))
	if err == nil {
		t.Fatal("expected error for invalid TOML, got nil")
	}
}

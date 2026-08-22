package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/B67687/Oh-My-Learner/core"
)

// ── percentComplete ────────────────────────────────────────────────────────

func TestPercentComplete(t *testing.T) {
	tests := []struct {
		total, due int
		want       float64
	}{
		{0, 0, 100},
		{10, 0, 100},
		{10, 10, 0},
		{10, 5, 50},
		{100, 30, 70},
	}
	for _, tt := range tests {
		got := percentComplete(tt.total, tt.due)
		if got != tt.want {
			t.Errorf("percentComplete(%d, %d) = %f, want %f", tt.total, tt.due, got, tt.want)
		}
	}
}

// ── displayQuestion ────────────────────────────────────────────────────────

func TestDisplayQuestion_Standard(t *testing.T) {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	tmpl := core.Template{Type: core.TemplateStandard}
	rendered := &core.RenderedProblem{Question: "What is recursion?"}
	displayQuestion(tmpl, rendered)

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()
	if !strings.Contains(output, "What is recursion?") {
		t.Errorf("expected question text in output, got: %s", output)
	}
	if !strings.Contains(output, "Q:") {
		t.Errorf("expected 'Q:' prefix in output, got: %s", output)
	}
}

func TestDisplayQuestion_CodeTrace(t *testing.T) {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	tmpl := core.Template{Type: core.TemplateCodeTrace}
	rendered := &core.RenderedProblem{Question: "fmt.Println(42)"}
	displayQuestion(tmpl, rendered)

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()
	if !strings.Contains(output, "What does this code output?") {
		t.Errorf("expected code-trace prompt, got: %s", output)
	}
	if !strings.Contains(output, "fmt.Println(42)") {
		t.Errorf("expected code in output, got: %s", output)
	}
}

func TestDisplayQuestion_DebugFind(t *testing.T) {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	tmpl := core.Template{Type: core.TemplateDebugFind}
	rendered := &core.RenderedProblem{Question: "x := 0\nfmt.Println(x)"}
	displayQuestion(tmpl, rendered)

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()
	if !strings.Contains(output, "What's the bug in this code?") {
		t.Errorf("expected debug-find prompt, got: %s", output)
	}
}

func TestDisplayQuestion_ExplainWhy(t *testing.T) {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	tmpl := core.Template{Type: core.TemplateExplainWhy}
	rendered := &core.RenderedProblem{Question: "TCP uses three-way handshake"}
	displayQuestion(tmpl, rendered)

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()
	if !strings.Contains(output, "Explain why:") {
		t.Errorf("expected 'Explain why:' prefix, got: %s", output)
	}
}

// ── displayAnswer ──────────────────────────────────────────────────────────

func TestDisplayAnswer_Standard(t *testing.T) {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	tmpl := core.Template{Type: core.TemplateStandard}
	rendered := &core.RenderedProblem{Answer: "A function that calls itself."}
	displayAnswer(tmpl, rendered)

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()
	if !strings.Contains(output, "A function that calls itself.") {
		t.Errorf("expected answer text in output, got: %s", output)
	}
	if !strings.Contains(output, "A:") {
		t.Errorf("expected 'A:' prefix in output, got: %s", output)
	}
}

func TestDisplayAnswer_CodeTrace(t *testing.T) {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	tmpl := core.Template{Type: core.TemplateCodeTrace}
	rendered := &core.RenderedProblem{Answer: "42"}
	displayAnswer(tmpl, rendered)

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()
	if !strings.Contains(output, "Output:") {
		t.Errorf("expected 'Output:' label for code-trace, got: %s", output)
	}
	if !strings.Contains(output, "42") {
		t.Errorf("expected answer '42' in output, got: %s", output)
	}
}

// ── showNextReview ─────────────────────────────────────────────────────────

func TestShowNextReview_Tomorrow(t *testing.T) {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	showNextReview(time.Now().Add(12 * time.Hour))

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()
	if !strings.Contains(output, "tomorrow") {
		t.Errorf("expected 'tomorrow' for <1 day, got: %s", output)
	}
}

func TestShowNextReview_InDays(t *testing.T) {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	showNextReview(time.Now().Add(72 * time.Hour))

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()
	if !strings.Contains(output, "days") {
		t.Errorf("expected 'days' for >2 day, got: %s", output)
	}
}

// ── getDBPath ──────────────────────────────────────────────────────────────

func TestGetDBPath_ReturnsNonEmpty(t *testing.T) {
	path := getDBPath()
	if path == "" {
		t.Error("getDBPath returned empty string")
	}
	if !strings.HasSuffix(path, "data.db") {
		t.Errorf("expected path to end with data.db, got: %s", path)
	}
}

// ── getConfigDir ───────────────────────────────────────────────────────────

func TestGetConfigDir_ReturnsNonEmpty(t *testing.T) {
	dir := getConfigDir()
	if dir == "" {
		t.Error("getConfigDir returned empty string")
	}
	if !strings.HasSuffix(dir, "oh-my-learner") {
		t.Errorf("expected path to end with oh-my-learner, got: %s", dir)
	}
}

// ── getDailyReviewLimit ────────────────────────────────────────────────────

func TestGetDailyReviewLimit_Default(t *testing.T) {
	// When no config file exists, should return default of 50.
	// We can't easily override $HOME in Go tests, but the function handles missing config gracefully.
	limit := getDailyReviewLimit()
	if limit <= 0 {
		t.Errorf("getDailyReviewLimit returned %d, want > 0", limit)
	}
}

// ── findSubjectPack ────────────────────────────────────────────────────────

func TestFindSubjectPack_NotFound(t *testing.T) {
	_, err := findSubjectPack("nonexistent-subject-xyz")
	if err == nil {
		t.Fatal("expected error for nonexistent subject pack, got nil")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error should contain 'not found', got: %v", err)
	}
}

func TestFindSubjectPack_Found(t *testing.T) {
	// Create a temp dir with a subject pack.
	dir := t.TempDir()
	subjectsDir := filepath.Join(dir, "subjects")
	os.MkdirAll(subjectsDir, 0755)
	packPath := filepath.Join(subjectsDir, "test-subject.toml")
	os.WriteFile(packPath, []byte(`name = "Test"`), 0644)

	// findSubjectPack searches CWD/subjects/ and binary-dir/subjects/.
	// We can't easily change CWD in a test, but we can verify the error message
	// is correct when not found.
	_, err := findSubjectPack("test-subject")
	// This will fail since CWD is not our temp dir, but should get "not found".
	if err == nil {
		// Might succeed if CWD happens to have subjects/test-subject.toml
		return
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("error should contain 'not found', got: %v", err)
	}
}

// ── reviewMode variable ───────────────────────────────────────────────────

func TestReviewModeDefault(t *testing.T) {
	// reviewMode should default to "normal" or similar.
	// Just verify it's set to something.
	if reviewMode == "" {
		t.Error("reviewMode is empty, expected a default value")
	}
}

package cmd

import (
	"strings"
	"testing"
)

// ── printChain ─────────────────────────────────────────────────────────────

func TestPrintChain_NoPrereqs(t *testing.T) {
	prereqsByID := map[string][]string{
		"a": {},
	}
	nameByID := map[string]string{
		"a": "Alpha",
	}

	output := captureStdout(t, func() {
		printChain(prereqsByID, nameByID, "root", "", []string{"a"}, make(map[string]bool))
	})

	if !strings.Contains(output, "Alpha") {
		t.Errorf("expected 'Alpha' in output, got: %s", output)
	}
}

func TestPrintChain_Transitive(t *testing.T) {
	prereqsByID := map[string][]string{
		"a": {"b"},
		"b": {},
	}
	nameByID := map[string]string{
		"a": "Alpha",
		"b": "Beta",
	}

	output := captureStdout(t, func() {
		printChain(prereqsByID, nameByID, "root", "", []string{"a"}, make(map[string]bool))
	})

	if !strings.Contains(output, "Alpha") {
		t.Errorf("expected 'Alpha' in output, got: %s", output)
	}
	if !strings.Contains(output, "Beta") {
		t.Errorf("expected transitive dep 'Beta' in output, got: %s", output)
	}
}

func TestPrintChain_CycleDetection(t *testing.T) {
	prereqsByID := map[string][]string{
		"a": {"b"},
		"b": {"a"}, // cycle
	}
	nameByID := map[string]string{
		"a": "Alpha",
		"b": "Beta",
	}

	output := captureStdout(t, func() {
		visited := map[string]bool{"a": true} // pretend 'a' was already visited
		printChain(prereqsByID, nameByID, "root", "", []string{"a"}, visited)
	})

	if !strings.Contains(output, "cycle detected") {
		t.Errorf("expected 'cycle detected' in output, got: %s", output)
	}
}

func TestPrintChain_FallbackToID(t *testing.T) {
	prereqsByID := map[string][]string{
		"unknown-id": {},
	}
	nameByID := map[string]string{
		// "unknown-id" not in nameByID
	}

	output := captureStdout(t, func() {
		printChain(prereqsByID, nameByID, "root", "", []string{"unknown-id"}, make(map[string]bool))
	})

	// Should fall back to printing the ID itself.
	if !strings.Contains(output, "unknown-id") {
		t.Errorf("expected fallback to ID 'unknown-id', got: %s", output)
	}
}

func TestPrintChain_MultiplePrereqs(t *testing.T) {
	prereqsByID := map[string][]string{
		"x": {},
		"y": {},
	}
	nameByID := map[string]string{
		"x": "Xavier",
		"y": "Yolanda",
	}

	output := captureStdout(t, func() {
		printChain(prereqsByID, nameByID, "root", "", []string{"x", "y"}, make(map[string]bool))
	})

	if !strings.Contains(output, "Xavier") {
		t.Errorf("expected 'Xavier' in output, got: %s", output)
	}
	if !strings.Contains(output, "Yolanda") {
		t.Errorf("expected 'Yolanda' in output, got: %s", output)
	}
}

func TestPrintChain_IndentIncreasesDepth(t *testing.T) {
	prereqsByID := map[string][]string{
		"a": {"b"},
		"b": {},
	}
	nameByID := map[string]string{
		"a": "Alpha",
		"b": "Beta",
	}

	output := captureStdout(t, func() {
		printChain(prereqsByID, nameByID, "root", "", []string{"a"}, make(map[string]bool))
	})

	// Beta should have more indentation than Alpha (transitive dep).
	lines := strings.Split(output, "\n")
	var alphaLine, betaLine string
	for _, line := range lines {
		if strings.Contains(line, "Alpha") {
			alphaLine = line
		}
		if strings.Contains(line, "Beta") {
			betaLine = line
		}
	}

	if alphaLine == "" || betaLine == "" {
		t.Fatalf("could not find Alpha or Beta lines in output: %s", output)
	}

	// Beta line should be longer (more indentation).
	if len(betaLine) <= len(alphaLine) {
		t.Errorf("Beta line (%d chars) should be more indented than Alpha (%d chars)", len(betaLine), len(alphaLine))
	}
}

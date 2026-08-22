package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ── installShellHook ───────────────────────────────────────────────────────

func TestInstallShellHook_Bash(t *testing.T) {
	hooksDir := t.TempDir()

	if err := installShellHook(hooksDir, "bash"); err != nil {
		t.Fatalf("installShellHook(bash) failed: %v", err)
	}

	hookPath := filepath.Join(hooksDir, "oh-my-learner-prompt.bash")
	data, err := os.ReadFile(hookPath)
	if err != nil {
		t.Fatalf("hook file not created: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, "__oh_my_learner_due") {
		t.Error("hook missing __oh_my_learner_due function")
	}
	if !strings.Contains(content, "BASH_VERSION") {
		t.Error("bash hook missing BASH_VERSION check")
	}
}

func TestInstallShellHook_Zsh(t *testing.T) {
	hooksDir := t.TempDir()

	if err := installShellHook(hooksDir, "zsh"); err != nil {
		t.Fatalf("installShellHook(zsh) failed: %v", err)
	}

	hookPath := filepath.Join(hooksDir, "oh-my-learner-prompt.zsh")
	data, err := os.ReadFile(hookPath)
	if err != nil {
		t.Fatalf("hook file not created: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, "ZSH_VERSION") {
		t.Error("zsh hook missing ZSH_VERSION check")
	}
	if !strings.Contains(content, "RPROMPT") {
		t.Error("zsh hook missing RPROMPT")
	}
}

// ── installTmuxHook ────────────────────────────────────────────────────────

func TestInstallTmuxHook(t *testing.T) {
	hooksDir := t.TempDir()

	if err := installTmuxHook(hooksDir); err != nil {
		t.Fatalf("installTmuxHook failed: %v", err)
	}

	hookPath := filepath.Join(hooksDir, "oh-my-learner-tmux.conf")
	data, err := os.ReadFile(hookPath)
	if err != nil {
		t.Fatalf("tmux hook file not created: %v", err)
	}

	content := string(data)
	if !strings.Contains(content, "status-right") {
		t.Error("tmux hook missing status-right")
	}
	if !strings.Contains(content, "learn status") {
		t.Error("tmux hook missing 'learn status' command")
	}
}

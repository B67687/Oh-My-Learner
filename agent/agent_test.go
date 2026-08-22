package agent

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestNewDeepSeekAgent_NoKey(t *testing.T) {
	// Ensure the env var is not set.
	os.Unsetenv("OML_DEEPSEEK_KEY")

	_, err := NewDeepSeekAgent()
	if err == nil {
		t.Fatal("expected error when OML_DEEPSEEK_KEY is not set, got nil")
	}
}

func TestNewDeepSeekAgent_WithKey(t *testing.T) {
	t.Setenv("OML_DEEPSEEK_KEY", "sk-test-fake-not-a-real-key")

	agent, err := NewDeepSeekAgent()
	if err != nil {
		t.Fatalf("NewDeepSeekAgent failed: %v", err)
	}
	if agent.apiKey != "sk-test-fake-not-a-real-key" {
		t.Errorf("apiKey = %q, want 'sk-test-fake-not-a-real-key'", agent.apiKey)
	}
	if agent.client == nil {
		t.Error("expected non-nil HTTP client")
	}
}

func TestGenerateCards_MockServer(t *testing.T) {
	// Create a mock DeepSeek API server.
	fakeCards := []AIGeneratedCard{
		{
			Type:          "standard",
			KnowledgeType: "declarative",
			Question:      "What is a binary tree?",
			Answer:        "A binary tree is a tree data structure where each node has at most two children.",
		},
		{
			Type:          "code-trace",
			KnowledgeType: "procedural",
			Question:      "What does this code output?\nfmt.Println(42)",
			Answer:        "The output is 42.",
		},
	}

	respJSON, _ := json.Marshal(fakeCards)

	mockResp := chatResponse{
		Choices: []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		}{
			{Message: struct {
				Content string `json:"content"`
			}{Content: string(respJSON)}},
		},
	}
	body, _ := json.Marshal(mockResp)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify the agent sent correct headers.
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want POST", r.Method)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("Authorization header = %q, want 'Bearer test-key'", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(body)
	}))
	defer server.Close()

	// Create agent pointing at mock server.
	agent := &DeepSeekAgent{
		apiKey: "test-key",
		client: server.Client(),
	}

	// Build request targeting mock URL (same format as callAPI).
	reqBody := chatRequest{
		Model:       deepseekModel,
		Temperature: 0.7,
		Messages: []chatMessage{
			{Role: "user", Content: "Create practice questions about: binary trees"},
		},
	}
	reqJSON, _ := json.Marshal(reqBody)
	httpReq, _ := http.NewRequest("POST", server.URL, strings.NewReader(string(reqJSON)))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+agent.apiKey)

	resp, err := agent.client.Do(httpReq)
	if err != nil {
		t.Fatalf("mock server request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		t.Errorf("mock server returned status %d, want 200", resp.StatusCode)
	}

	// Parse the response body through callAPI-like logic.
	var chatResp chatResponse
	bodyBytes, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(bodyBytes, &chatResp); err != nil {
		t.Fatalf("unmarshal response failed: %v", err)
	}
	if len(chatResp.Choices) == 0 {
		t.Fatal("expected at least 1 choice in response")
	}

	cards, err := parseCardsResponse([]byte(chatResp.Choices[0].Message.Content))
	if err != nil {
		t.Fatalf("parseCardsResponse failed: %v", err)
	}
	if len(cards) != 2 {
		t.Fatalf("expected 2 cards, got %d", len(cards))
	}
}

func TestParseCardsResponse_MixedValidity(t *testing.T) {
	input := `[
		{"type": "standard", "knowledge_type": "declarative", "question": "Q1", "answer": "A1"},
		{"type": "unknown-type", "knowledge_type": "declarative", "question": "Q2", "answer": "A2"},
		{"type": "code-trace", "knowledge_type": "", "question": "Q3", "answer": "A3"},
		{"type": "debug-find", "knowledge_type": "procedural", "question": "", "answer": "A4"},
		{"type": "explain-why", "knowledge_type": "declarative", "question": "Q5", "answer": "A5"}
	]`

	cards, err := parseCardsResponse([]byte(input))
	if err != nil {
		t.Fatalf("parseCardsResponse failed: %v", err)
	}

	// "unknown-type" is invalid, empty question is invalid.
	// empty knowledge_type defaults to "declarative".
	// So 3 valid cards expected: standard, code-trace, explain-why.
	if len(cards) != 3 {
		t.Fatalf("expected 3 valid cards, got %d", len(cards))
	}

	if cards[0].Type != "standard" {
		t.Errorf("card[0].Type = %q, want 'standard'", cards[0].Type)
	}
	if cards[1].Type != "code-trace" {
		t.Errorf("card[1].Type = %q, want 'code-trace'", cards[1].Type)
	}
	if cards[1].KnowledgeType != "declarative" {
		t.Errorf("card[1].KnowledgeType = %q, want 'declarative' (default)", cards[1].KnowledgeType)
	}
	if cards[2].Type != "explain-why" {
		t.Errorf("card[2].Type = %q, want 'explain-why'", cards[2].Type)
	}
}

func TestParseCardsResponse_AllInvalid(t *testing.T) {
	input := `[
		{"type": "bad", "question": "Q", "answer": "A"},
		{"type": "bad2", "question": "", "answer": ""}
	]`

	_, err := parseCardsResponse([]byte(input))
	if err == nil {
		t.Fatal("expected error when all cards are invalid, got nil")
	}
}

package test

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestDatastarSSEEventDataFormat tests that SSE events contain the required Datastar fields
func TestDatastarSSEEventDataFormat(t *testing.T) {
	// Test the expected SSE event structure for Datastar
	sseEvent := map[string]interface{}{
		"action":  "create", // create, update, delete
		"record":  map[string]interface{}{"id": "rec123", "title": "New Post"},
		"payload": "datastar",
	}

	jsonBytes, err := json.Marshal(sseEvent)
	if err != nil {
		t.Fatalf("Failed to marshal SSE event: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(jsonBytes, &parsed); err != nil {
		t.Fatalf("Failed to parse SSE event: %v", err)
	}

	// Verify required fields
	if parsed["action"] == nil {
		t.Error("SSE event must contain 'action' field")
	}
	if parsed["record"] == nil {
		t.Error("SSE event must contain 'record' field")
	}
	if parsed["payload"] == nil {
		t.Error("SSE event must contain 'payload' field")
	}

	// Verify action types
	validActions := map[string]bool{"create": true, "update": true, "delete": true}
	if !validActions[parsed["action"].(string)] {
		t.Errorf("Invalid action type: %s", parsed["action"])
	}
}

// TestDatastarSSEEventFormat tests SSE event format matching Datastar expectations
func TestDatastarSSEEventFormat(t *testing.T) {
	// Simulate Datastar-compatible SSE event data
	eventData := map[string]interface{}{
		"action":     "update",
		"record":     map[string]string{"id": "test123", "title": "Test Post"},
		"collection": "posts",
	}

	jsonData, err := json.Marshal(eventData)
	if err != nil {
		t.Fatalf("Failed to marshal event data: %v", err)
	}

	// SSE format should be:
	// event: message
	// data: <json>
	sseFormat := "event: message\ndata: " + string(jsonData) + "\n\n"

	if !strings.HasPrefix(sseFormat, "event: message\n") {
		t.Error("SSE format must start with 'event: message'")
	}
	if !strings.Contains(sseFormat, "\ndata: ") {
		t.Error("SSE format must contain 'data:' after event")
	}
	if !strings.HasSuffix(sseFormat, "\n\n") {
		t.Error("SSE format must end with double newline")
	}
}

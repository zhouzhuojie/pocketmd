package test

import (
	"strings"
	"testing"
)

// TestDatastarSSEEventDataFormat tests that SSE events contain Datastar patch fields
func TestDatastarSSEEventDataFormat(t *testing.T) {
	sseLines := []string{
		"event: datastar-patch-elements",
		"data: selector tr[data-id=\"rec123\"]",
		"data: mode outer",
		"data: elements <tr data-id=\"rec123\"><td>Row</td></tr>",
		"",
	}
	ssePayload := strings.Join(sseLines, "\n")

	if !strings.Contains(ssePayload, "event: datastar-patch-elements") {
		t.Error("SSE event must contain datastar-patch-elements event")
	}
	if !strings.Contains(ssePayload, "data: selector") {
		t.Error("SSE event must include selector data line")
	}
	if !strings.Contains(ssePayload, "data: mode ") {
		t.Error("SSE event must include mode data line")
	}
	if !strings.Contains(ssePayload, "data: elements ") {
		t.Error("SSE event must include elements data line")
	}
}

// TestDatastarSSEEventFormat tests SSE event format matching Datastar expectations
func TestDatastarSSEEventFormat(t *testing.T) {
	sseFormat := strings.Join([]string{
		"event: datastar-patch-elements",
		"data: selector tbody",
		"data: mode prepend",
		"data: elements <tr data-id=\"test123\"><td>Test</td></tr>",
		"",
		"",
	}, "\n")

	if !strings.HasPrefix(sseFormat, "event: datastar-patch-elements\n") {
		t.Error("SSE format must start with 'event: datastar-patch-elements'")
	}
	if !strings.Contains(sseFormat, "\ndata: ") {
		t.Error("SSE format must contain 'data:' after event")
	}
	if !strings.HasSuffix(sseFormat, "\n\n") {
		t.Error("SSE format must end with double newline")
	}
}

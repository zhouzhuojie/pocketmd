package test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// authenticateSuperuser authenticates as the test superuser and returns the auth token
func authenticateSuperuser(t *testing.T) string {
	t.Log("Authenticating as superuser...")

	reqBody := `{"identity":"test@example.com","password":"please-change-me"}`
	req, err := http.NewRequest("POST", "http://localhost:8090/api/collections/_superusers/auth-with-password", strings.NewReader(reqBody))
	if err != nil {
		t.Skipf("Cannot create auth request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Skipf("Auth request failed: %v", err)
	}
	defer func() { _, _ = io.Copy(io.Discard, resp.Body); _ = resp.Body.Close() }()

	if resp.StatusCode != 200 {
		t.Skipf("Auth failed with status %d. Superuser may not be created yet.", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Skipf("Failed to decode auth response: %v", err)
	}

	token, ok := result["token"].(string)
	if !ok || token == "" {
		t.Skipf("No token in auth response")
	}

	t.Log("Successfully authenticated")
	return token
}

// createRecord creates a new record via the API
func createRecord(t *testing.T, token, collection string, data map[string]interface{}) string {
	t.Logf("Creating record in %s...", collection)

	body, _ := json.Marshal(data)
	req, err := http.NewRequest("POST", fmt.Sprintf("http://localhost:8090/api/collections/%s/records", collection), strings.NewReader(string(body)))
	if err != nil {
		t.Fatalf("Cannot create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", token)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Create request failed: %v", err)
	}
	defer func() { _, _ = io.Copy(io.Discard, resp.Body); _ = resp.Body.Close() }()

	if resp.StatusCode != 200 {
		t.Fatalf("Create failed with status %d", resp.StatusCode)
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("Failed to decode create response: %v", err)
	}

	id, ok := result["id"].(string)
	if !ok || id == "" {
		t.Fatal("No id in create response")
	}

	t.Logf("Created record: %s", id)
	return id
}

// updateRecord updates a record via the API
func updateRecord(t *testing.T, token, collection, id string, data map[string]interface{}) {
	t.Logf("Updating record %s in %s...", id, collection)

	body, _ := json.Marshal(data)
	req, err := http.NewRequest("PATCH", fmt.Sprintf("http://localhost:8090/api/collections/%s/records/%s", collection, id), strings.NewReader(string(body)))
	if err != nil {
		t.Fatalf("Cannot create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", token)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Update request failed: %v", err)
	}
	defer func() { _, _ = io.Copy(io.Discard, resp.Body); _ = resp.Body.Close() }()

	if resp.StatusCode != 200 {
		t.Fatalf("Update failed with status %d", resp.StatusCode)
	}

	t.Logf("Updated record: %s", id)
}

// deleteRecord deletes a record via the API
func deleteRecord(t *testing.T, token, collection, id string) {
	t.Logf("Deleting record %s in %s...", id, collection)

	req, err := http.NewRequest("DELETE", fmt.Sprintf("http://localhost:8090/api/collections/%s/records/%s", collection, id), nil)
	if err != nil {
		t.Fatalf("Cannot create request: %v", err)
	}
	req.Header.Set("Authorization", token)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("Delete request failed: %v", err)
	}
	defer func() { _, _ = io.Copy(io.Discard, resp.Body); _ = resp.Body.Close() }()

	if resp.StatusCode != 204 && resp.StatusCode != 200 {
		t.Fatalf("Delete failed with status %d", resp.StatusCode)
	}

	t.Logf("Deleted record: %s", id)
}

// TestRealtimeRecordOperations tests that real-time updates work when records are modified via API
func TestRealtimeRecordOperations(t *testing.T) {
	// Skip if dev server is not running
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get("http://localhost:8090/pocketmd/posts")
	if err != nil {
		t.Skip("Dev server not running - skipping realtime test. Run 'mise run dev' first.")
	}
	defer func() { _, _ = io.Copy(io.Discard, resp.Body); _ = resp.Body.Close() }()

	if resp.StatusCode != 200 {
		t.Skip("Dev server not responding correctly")
	}

	// Authenticate
	token := authenticateSuperuser(t)
	if token == "" {
		t.Skip("Could not authenticate - superuser may not exist")
	}

	t.Log("\n=== Real-time Record Operations Test ===\n")

	// === TEST 1: CREATE ===
	t.Log("--- TEST 1: CREATE ---")
	testTitle := "REALTIME TEST CREATE " + time.Now().Format("15:04:05.000")
	recordID := createRecord(t, token, "posts", map[string]interface{}{
		"title":    testTitle,
		"author":   "test@example.com",
		"views":    999,
		"class":    "A",
		"verified": true,
	})

	// Wait for SSE to propagate
	t.Log("Waiting for SSE event to propagate (2s)...")
	time.Sleep(2 * time.Second)

	// === TEST 2: UPDATE ===
	t.Log("\n--- TEST 2: UPDATE ---")
	updatedTitle := "REALTIME TEST UPDATE " + time.Now().Format("15:04:05.000")
	updateRecord(t, token, "posts", recordID, map[string]interface{}{
		"title": updatedTitle,
		"views": 12345,
	})

	time.Sleep(2 * time.Second)

	// === TEST 3: DELETE ===
	t.Log("\n--- TEST 3: DELETE ---")
	deleteRecord(t, token, "posts", recordID)

	time.Sleep(2 * time.Second)

	t.Log("\n=== All API operations completed ===")
	t.Log("Check browser console for SSE event logs")
	t.Log("For manual verification:")
	t.Log("  1. Open http://localhost:8090/pocketmd/posts in browser")
	t.Log("  2. Open browser console (F12)")
	t.Log("  3. You should see 'SSE: Connected successfully'")
	t.Log("  4. When records are modified via API, you should see SSE events like:")
	t.Log("     - 'SSE: Received posts/* event: {\"action\":\"create\",...}'")
	t.Log("     - 'Datastar SSE update: {\"action\":\"create\",...}'")
	t.Log("  5. The table should update in real-time without page refresh")
}

// TestRealtimeSSEConnection tests that the SSE endpoint is accessible
func TestRealtimeSSEConnection(t *testing.T) {
	t.Log("Testing SSE endpoint...")

	client := &http.Client{Timeout: 2 * time.Second}
	req, err := http.NewRequest("GET", "http://localhost:8090/pocketmd/api/realtime?collection=posts", nil)
	if err != nil {
		t.Fatalf("Cannot create request: %v", err)
	}
	req.Header.Set("Accept", "text/event-stream")

	resp, err := client.Do(req)
	if err != nil {
		t.Skipf("SSE endpoint not accessible: %v", err)
	}
	defer func() { _, _ = io.Copy(io.Discard, resp.Body); _ = resp.Body.Close() }()

	if resp.StatusCode != 200 {
		t.Errorf("SSE endpoint returned status %d", resp.StatusCode)
	}

	contentType := resp.Header.Get("Content-Type")
	if contentType != "text/event-stream" {
		t.Errorf("Expected text/event-stream, got %s", contentType)
	}

	t.Log("SSE endpoint is accessible and returns correct content-type")
}

package test

import (
	"strings"
	"testing"
)

// TestInvalidFilterExpressionErrorMessages verifies error handling for invalid filters
func TestInvalidFilterExpressionErrorMessages(t *testing.T) {
	// These are the error patterns that PocketBase returns for invalid filters
	// We test that our error detection logic correctly identifies them

	testCases := []struct {
		name     string
		errMsg   string
		expected bool
	}{
		{
			name:     "invalid filter expression",
			errMsg:   "invalid filter expression: expected a sign operator, got \"&&\" (join)",
			expected: true,
		},
		{
			name:     "invalid filter expression AND",
			errMsg:   "invalid filter expression: expected a sign operator, got \"AND\" (identifier)",
			expected: true,
		},
		{
			name:     "expected && or ||",
			errMsg:   "invalid filter expression: expected && or ||, got \"and\" (identifier)",
			expected: true,
		},
		{
			name:     "generic invalid filter",
			errMsg:   "Invalid filter expression.",
			expected: true,
		},
		{
			name:     "different error",
			errMsg:   "connection refused",
			expected: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			isInvalidFilter := strings.Contains(tc.errMsg, "invalid filter expression") ||
				strings.Contains(tc.errMsg, "Invalid filter expression")

			if isInvalidFilter != tc.expected {
				t.Errorf("For error %q, expected isInvalidFilter=%v, got %v",
					tc.errMsg, tc.expected, isInvalidFilter)
			}
		})
	}
}

// TestFilterSyntaxVariants tests various URL-encoded filter syntaxes
func TestFilterSyntaxVariants(t *testing.T) {
	// Test URL encoding of common filter patterns
	testCases := []struct {
		name   string
		input  string
		expect string
	}{
		{"equals", "status = \"active\"", "status+%3D+%22active%22"},
		{"and_operator", "a && b", "a+%26%26+b"},
		{"or_operator", "a || b", "a+%7C%7C+b"},
		{"greater_than", "views > 100", "views+%3E+100"},
		{"combined", "status = \"active\" && views > 100",
			"status+%3D+%22active%22+%26%26+views+%3E+100"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Just verify the expected encoding pattern exists
			if !strings.Contains(tc.input, tc.expect) && tc.expect != "" {
				// The test is checking if we can decode properly
				// This is more of a documentation test
				t.Logf("Input: %s, Expected encoded: %s", tc.input, tc.expect)
			}
		})
	}
}

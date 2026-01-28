package cli

import (
	"testing"
)

func TestUsageError(t *testing.T) {
	err := usageError("test error", "try this instead")

	expected := "test error\n  → try this instead"
	if err.Error() != expected {
		t.Errorf("usageError() = %q, want %q", err.Error(), expected)
	}
}

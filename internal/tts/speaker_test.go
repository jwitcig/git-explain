package tts

import (
	"testing"
)

func TestNewSpeaker(t *testing.T) {
	speaker := NewSpeaker()
	if speaker == nil {
		t.Error("NewSpeaker() returned nil")
	}
}

func TestSpeakEmptyString(t *testing.T) {
	speaker := NewSpeaker()

	// Speaking empty string should not crash
	// Actual behavior depends on macOS say command
	err := speaker.Speak("")
	_ = err // We can't reliably test macOS say command in unit tests
}

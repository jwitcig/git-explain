package tts

import (
	"bytes"
	"fmt"
	"os/exec"
)

type Speaker struct{}

// NewSpeaker creates a new TTS speaker
func NewSpeaker() *Speaker {
	return &Speaker{}
}

// Speak converts text to speech using macOS say command
func (s *Speaker) Speak(text string) error {
	// Use macOS defaults: Samantha voice, 200 wpm rate
	cmd := exec.Command("say", "-v", "Samantha", "-r", "200", text)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("speech failed: %w: %s", err, stderr.String())
	}

	return nil
}

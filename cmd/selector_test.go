package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSelectorInit(t *testing.T) {
	s := &selector{
		prompt:    "Select an option:",
		options:   []string{"Option 1", "Option 2"},
		selected:  0,
		customIdx: -1,
	}

	cmd := s.Init()
	assert.Nil(t, cmd)
}

func TestSelectorView(t *testing.T) {
	s := &selector{
		prompt:    "Select an option:",
		options:   []string{"Option 1", "Option 2"},
		selected:  0,
		customIdx: -1,
	}

	view := s.View()
	assert.Contains(t, view, "Select an option:")
	assert.Contains(t, view, "Option 1")
	assert.Contains(t, view, "Option 2")
	assert.Contains(t, view, "Controls:")
}

func TestSelectTitleWithBubbleTeaEmptyList(t *testing.T) {
	_, err := selectTitleWithBubbletea([]string{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no commits found")
}

func TestSelectOptionEmptyList(t *testing.T) {
	_, err := selectOption("Select:", []string{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no options provided")
}

func TestSelectTitleWithCustomOption(t *testing.T) {
	// Test that selectTitleWithCustomOption creates options with "Custom" at the end
	titles := []string{"Commit 1", "Commit 2"}
	
	// We can't fully test interactive functionality, but we can verify error handling
	_, err := selectTitleWithCustomOption(titles)
	// Error is expected since bubbletea can't run in test environment
	assert.Error(t, err)
}

func TestTextInputInit(t *testing.T) {
	ti := &textInput{
		prompt: "Enter text:",
		text:   "",
		done:   false,
	}

	cmd := ti.Init()
	assert.Nil(t, cmd)
}

func TestTextInputView(t *testing.T) {
	ti := &textInput{
		prompt: "Enter text:",
		text:   "test",
		done:   false,
	}

	view := ti.View()
	assert.Contains(t, view, "Enter text:")
	assert.Contains(t, view, "> test")
	assert.Contains(t, view, "Press Enter to confirm")
}

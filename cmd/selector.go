package cmd

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// selector is a generic menu selector for any list of options
type selector struct {
	prompt    string
	options   []string
	selected  int
	customIdx int  // Index of "Custom" option if available, -1 if not
	cancelled bool // True if user pressed 'q' or Ctrl+C
}

func (s *selector) Init() tea.Cmd {
	return nil
}

func (s *selector) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			s.cancelled = true
			return s, tea.Quit
		case "up", "k":
			if s.selected > 0 {
				s.selected--
			}
		case "down", "j":
			if s.selected < len(s.options)-1 {
				s.selected++
			}
		case "enter":
			return s, tea.Quit
		}
	}
	return s, nil
}

func (s *selector) View() string {
	var b strings.Builder

	if s.prompt != "" {
		b.WriteString(s.prompt)
		b.WriteString("\n\n")
	}

	for i, option := range s.options {
		if i == s.selected {
			// Highlight selected item
			style := lipgloss.NewStyle().
				Foreground(lipgloss.Color("212")).
				Bold(true).
				Padding(0, 1)
			b.WriteString(style.Render("▶ " + option))
		} else {
			b.WriteString("  " + option)
		}
		b.WriteString("\n")
	}

	b.WriteString("\nControls: ↑/k up, ↓/j down, enter select, q quit\n")

	return b.String()
}

// selectOption displays an interactive menu and returns the selected option
func selectOption(prompt string, options []string) (string, error) {
	if len(options) == 0 {
		return "", fmt.Errorf("no options provided")
	}

	model := &selector{
		prompt:    prompt,
		options:   options,
		selected:  0,
		customIdx: -1,
		cancelled: false,
	}

	p := tea.NewProgram(model)
	_, err := p.Run()
	if err != nil {
		return "", fmt.Errorf("failed to run selector: %w", err)
	}

	if model.cancelled {
		return "", fmt.Errorf("selection cancelled by user")
	}

	return model.options[model.selected], nil
}

// selectTitleWithCustomOption displays a menu with commit titles and a "Custom" option
func selectTitleWithCustomOption(titles []string) (string, error) {
	if len(titles) == 0 {
		return "", fmt.Errorf("no commits found")
	}

	// Add "Custom" option at the end
	options := append(titles, "Custom")

	model := &selector{
		prompt:    "Select a PR title:",
		options:   options,
		selected:  0,
		customIdx: len(titles), // Index of "Custom" option
		cancelled: false,
	}

	p := tea.NewProgram(model)
	_, err := p.Run()
	if err != nil {
		return "", fmt.Errorf("failed to run selector: %w", err)
	}

	if model.cancelled {
		return "", fmt.Errorf("selection cancelled by user")
	}

	selected := model.options[model.selected]
	if selected == "Custom" {
		// User wants to enter custom title
		return "", nil // Special value to signal custom input needed
	}

	return selected, nil
}

// selectTitleWithBubbletea uses bubbletea to let the user interactively select a commit title
func selectTitleWithBubbletea(titles []string) (string, error) {
	if len(titles) == 0 {
		return "", fmt.Errorf("no commits found")
	}

	return selectOption("Select a commit title:", titles)
}

// textInput is a model for accepting text input
type textInput struct {
	prompt    string
	text      string
	done      bool
	cancelled bool
}

func (ti *textInput) Init() tea.Cmd {
	return nil
}

func (ti *textInput) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyEnter:
			ti.done = true
			return ti, tea.Quit
		case tea.KeyCtrlC:
			ti.cancelled = true
			return ti, tea.Quit
		case tea.KeyBackspace:
			if len(ti.text) > 0 {
				ti.text = ti.text[:len(ti.text)-1]
			}
		case tea.KeySpace:
			ti.text += " "
		default:
			if msg.Type == tea.KeyRunes {
				ti.text += string(msg.Runes)
			}
		}
	}
	return ti, nil
}

func (ti *textInput) View() string {
	var b strings.Builder
	b.WriteString(ti.prompt)
	b.WriteString("\n\n")
	b.WriteString("> " + ti.text)
	b.WriteString("\n\nPress Enter to confirm, Ctrl+C to cancel\n")
	return b.String()
}

// getCustomText prompts the user to enter a custom string
func getCustomText(prompt string) (string, error) {
	model := &textInput{
		prompt:    prompt,
		text:      "",
		done:      false,
		cancelled: false,
	}

	p := tea.NewProgram(model)
	_, err := p.Run()
	if err != nil {
		return "", fmt.Errorf("failed to get input: %w", err)
	}

	if model.cancelled {
		return "", fmt.Errorf("text input cancelled by user")
	}

	if !model.done || strings.TrimSpace(model.text) == "" {
		return "", fmt.Errorf("no title provided")
	}

	return strings.TrimSpace(model.text), nil
}

package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type confirmModel struct {
	input     textinput.Model
	header    string
	message   string
	prompt    string
	confirmed bool
	canceled  bool
}

func newConfirmModel(header, message, prompt string) confirmModel {
	ti := textinput.New()
	ti.Placeholder = "yes"
	ti.Prompt = ""
	ti.CharLimit = 16
	ti.Width = 20
	ti.Focus()

	return confirmModel{input: ti, header: header, message: message, prompt: prompt}
}

func (m confirmModel) Init() tea.Cmd { return textinput.Blink }

func (m confirmModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			m.canceled = true
			return m, tea.Quit
		case tea.KeyEnter:
			m.confirmed = m.input.Value() == "yes"
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m confirmModel) View() string {
	return fmt.Sprintf(
		"%s\n\n%s\n\n%s%s\n",
		PrdHeaderStyle.Render(m.header),
		ErrStyle.Render(m.message),
		InfoStyle.Render(m.prompt),
		m.input.View(),
	)
}

// Confirm renders a production-connection guardrail prompt and returns true
// only when the user types the literal string "yes". Ctrl+C/Esc, or any
// other input, is treated as a cancel.
func Confirm(header, message, prompt string) (bool, error) {
	m := newConfirmModel(header, message, prompt)
	result, err := tea.NewProgram(m).Run()
	if err != nil {
		return false, fmt.Errorf("running confirm prompt: %w", err)
	}

	final, ok := result.(confirmModel)
	if !ok || final.canceled {
		return false, nil
	}
	return final.confirmed, nil
}

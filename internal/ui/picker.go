package ui

import (
	"errors"
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

// ErrCanceled is returned when the user aborts an interactive prompt
// (Ctrl+C, Esc or q).
var ErrCanceled = errors.New("canceled")

type stringItem string

func (i stringItem) Title() string       { return string(i) }
func (i stringItem) Description() string { return "" }
func (i stringItem) FilterValue() string { return string(i) }

type pickerModel struct {
	list     list.Model
	choice   string
	canceled bool
}

func newPickerModel(title string, options []string) pickerModel {
	items := make([]list.Item, len(options))
	for i, o := range options {
		items[i] = stringItem(o)
	}

	delegate := list.NewDefaultDelegate()
	delegate.ShowDescription = false
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.
		Foreground(CyanColor).
		BorderForeground(CyanColor)
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedTitle

	height := len(options) + 6
	switch {
	case height > 18:
		height = 18
	case height < 8:
		height = 8
	}

	l := list.New(items, delegate, 64, height)
	l.Title = title
	l.Styles.Title = TitleBarStyle
	l.SetShowStatusBar(false)
	l.SetShowHelp(true)
	l.SetFilteringEnabled(true)
	l.DisableQuitKeybindings()

	return pickerModel{list: l}
}

func (m pickerModel) Init() tea.Cmd { return nil }

func (m pickerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetSize(msg.Width, msg.Height)
	case tea.KeyMsg:
		if m.list.FilterState() != list.Filtering {
			switch msg.String() {
			case "ctrl+c", "esc", "q":
				m.canceled = true
				return m, tea.Quit
			case "enter":
				if it, ok := m.list.SelectedItem().(stringItem); ok {
					m.choice = string(it)
				}
				return m, tea.Quit
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m pickerModel) View() string {
	return m.list.View() + "\n"
}

// Pick shows an interactive, filterable single-select list and returns the
// chosen option. If there is exactly one option, it is returned immediately
// without launching the UI, matching the original script's auto-selection
// behavior.
func Pick(title string, options []string) (string, error) {
	if len(options) == 0 {
		return "", fmt.Errorf("no options to choose from")
	}
	if len(options) == 1 {
		return options[0], nil
	}

	m := newPickerModel(title, options)
	result, err := tea.NewProgram(m).Run()
	if err != nil {
		return "", fmt.Errorf("running picker: %w", err)
	}

	final, ok := result.(pickerModel)
	if !ok || final.canceled || final.choice == "" {
		return "", ErrCanceled
	}
	return final.choice, nil
}

package ui

import "github.com/charmbracelet/lipgloss"

var (
	CyanColor   = lipgloss.Color("14")
	RedColor    = lipgloss.Color("9")
	YellowColor = lipgloss.Color("11")

	TitleBarStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("0")).
			Background(CyanColor).
			Padding(0, 1)

	NormalHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(CyanColor).
				BorderStyle(lipgloss.RoundedBorder()).
				BorderForeground(CyanColor).
				Padding(0, 1)

	PrdHeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("0")).
			Background(RedColor).
			BorderStyle(lipgloss.ThickBorder()).
			BorderForeground(RedColor).
			Padding(0, 1)

	LabelKeyStyle = lipgloss.NewStyle().Bold(true)

	WarnStyle = lipgloss.NewStyle().Foreground(YellowColor)
	ErrStyle  = lipgloss.NewStyle().Foreground(RedColor).Bold(true)
	InfoStyle = lipgloss.NewStyle().Foreground(CyanColor)
)

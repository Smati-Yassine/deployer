package tui

import "github.com/charmbracelet/lipgloss"

var (
	accent    = lipgloss.Color("#00D4AA")
	danger    = lipgloss.Color("#FF6B6B")
	warning   = lipgloss.Color("#FFE66D")
	success   = lipgloss.Color("#4ECDC4")
	textWhite = lipgloss.Color("#FFFFFF")
	textGray  = lipgloss.Color("#666666")
	border    = lipgloss.Color("#333355")

	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(border).
			Padding(1, 2)

	activePanelStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(accent).
				Padding(1, 2)

	titleStyle    = lipgloss.NewStyle().Foreground(accent).Bold(true)
	itemStyle     = lipgloss.NewStyle().Foreground(textWhite)
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#000")).Background(accent).Bold(true)
	labelStyle    = lipgloss.NewStyle().Foreground(textGray)
	valueStyle    = lipgloss.NewStyle().Foreground(textWhite)
	runningStyle  = lipgloss.NewStyle().Foreground(success)
	pendingStyle  = lipgloss.NewStyle().Foreground(warning)

	btnStyle       = lipgloss.NewStyle().Foreground(textGray).Padding(0, 2)
	btnActiveStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#000")).Background(accent).Padding(0, 2)
	btnDangerStyle = lipgloss.NewStyle().Foreground(textWhite).Background(danger).Padding(0, 2)

	inputStyle      = lipgloss.NewStyle().Foreground(textWhite)
	focusInputStyle = lipgloss.NewStyle().Foreground(accent)

	successStyle = lipgloss.NewStyle().Foreground(success)
	errorStyle   = lipgloss.NewStyle().Foreground(danger)
	helpStyle    = lipgloss.NewStyle().Foreground(textGray)
	keyStyle     = lipgloss.NewStyle().Foreground(accent)
)

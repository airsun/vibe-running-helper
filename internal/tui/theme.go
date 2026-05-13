package tui

import (
	"os"

	"charm.land/lipgloss/v2"
)

type tuiTheme struct {
	Base      lipgloss.Style
	Strong    lipgloss.Style
	Muted     lipgloss.Style
	Border    lipgloss.Style
	Panel     lipgloss.Style
	Header    lipgloss.Style
	ActiveRow lipgloss.Style
	Selected  lipgloss.Style
	Safe      lipgloss.Style
	Review    lipgloss.Style
	Blocked   lipgloss.Style
	Unknown   lipgloss.Style
	Key       lipgloss.Style
	Warning   lipgloss.Style
	Status    lipgloss.Style
	noColor   bool
}

func defaultTheme() tuiTheme {
	noColor := os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb"
	base := lipgloss.NewStyle()
	theme := tuiTheme{
		Base:      base,
		Strong:    base.Bold(true),
		Muted:     base,
		Border:    base,
		Panel:     base.Border(lipgloss.NormalBorder()).Padding(0, 1),
		Header:    base.Bold(true),
		ActiveRow: base.Reverse(true),
		Selected:  base.Bold(true),
		Safe:      base.Bold(true),
		Review:    base.Bold(true),
		Blocked:   base.Bold(true),
		Unknown:   base.Bold(true),
		Key:       base.Bold(true).Padding(0, 1),
		Warning:   base.Bold(true),
		Status:    base,
		noColor:   noColor,
	}
	if noColor {
		return theme
	}
	return tuiTheme{
		Base:      base.Foreground(lipgloss.Color("#d8ffe6")),
		Strong:    base.Foreground(lipgloss.Color("#6dffa7")).Bold(true),
		Muted:     base.Foreground(lipgloss.Color("#799879")),
		Border:    base.Foreground(lipgloss.Color("#2d6b3f")),
		Panel:     base.Border(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("#2d6b3f")).Padding(0, 1),
		Header:    base.Foreground(lipgloss.Color("#6dffa7")).Bold(true),
		ActiveRow: base.Foreground(lipgloss.Color("#04110b")).Background(lipgloss.Color("#cfffe0")).Bold(true),
		Selected:  base.Foreground(lipgloss.Color("#6dffa7")).Bold(true),
		Safe:      base.Foreground(lipgloss.Color("#19d53b")).Bold(true),
		Review:    base.Foreground(lipgloss.Color("#ffce2d")).Bold(true),
		Blocked:   base.Foreground(lipgloss.Color("#ff5b47")).Bold(true),
		Unknown:   base.Foreground(lipgloss.Color("#8cc6ff")).Bold(true),
		Key:       base.Foreground(lipgloss.Color("#04110b")).Background(lipgloss.Color("#d8ffe6")).Bold(true).Padding(0, 1),
		Warning:   base.Foreground(lipgloss.Color("#ffce2d")).Bold(true),
		Status:    base.Foreground(lipgloss.Color("#d8ffe6")),
		noColor:   noColor,
	}
}

func (theme tuiTheme) risk(risk riskLevel) lipgloss.Style {
	switch risk {
	case riskSafe:
		return theme.Safe
	case riskReview:
		return theme.Review
	case riskBlocked:
		return theme.Blocked
	default:
		return theme.Unknown
	}
}

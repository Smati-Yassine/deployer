package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	if m.mode == modeDelete {
		return m.deleteDialog()
	}
	if m.mode == modeQuit {
		return m.quitDialog()
	}

	// Calculate panel sizes to fill the screen
	// Leave 3 lines for message and help at bottom
	contentHeight := m.height - 3
	if contentHeight < 10 {
		contentHeight = 10
	}

	// Left panel is 30% of width, right panel is 70%
	leftWidth := m.width * 30 / 100
	if leftWidth < 25 {
		leftWidth = 25
	}
	rightWidth := m.width - leftWidth - 3 // 3 for spacing/borders
	if rightWidth < 30 {
		rightWidth = 30
	}

	left := m.listPanel(leftWidth, contentHeight)
	right := m.detailPanel(rightWidth, contentHeight)
	if m.mode == modeDeploy {
		right = m.deployPanel(rightWidth, contentHeight)
	}

	content := lipgloss.JoinHorizontal(lipgloss.Top, left, " ", right)

	// Message line
	msg := ""
	if m.loading && m.message == "" {
		msg = helpStyle.Render("  ⏳ Loading...")
	} else if m.message != "" {
		if m.isErr {
			msg = errorStyle.Render("  ✗ " + m.message)
		} else if m.loading {
			msg = helpStyle.Render("  ⏳ " + m.message)
		} else {
			msg = successStyle.Render("  ✓ " + m.message)
		}
	}

	// Help line
	help := helpStyle.Render("  ↑↓ select • n new • d delete • o open • r refresh • q quit")
	if m.mode == modeDeploy {
		help = helpStyle.Render("  ↑↓ navigate • Tab next • Enter submit • Esc cancel")
	}

	// Build full screen layout
	full := lipgloss.JoinVertical(lipgloss.Left, content, msg, help)

	// Place in full screen
	return lipgloss.Place(m.width, m.height, lipgloss.Left, lipgloss.Top, full)
}

func (m Model) listPanel(w, h int) string {
	var s strings.Builder
	s.WriteString(titleStyle.Render("DEPLOYMENTS"))
	s.WriteString("\n\n")

	if len(m.apps) == 0 {
		s.WriteString(labelStyle.Render("No deployments\nPress n to create"))
	} else {
		for i, a := range m.apps {
			icon := pendingStyle.Render("○")
			if a.Status == "Running" {
				icon = runningStyle.Render("●")
			}
			line := fmt.Sprintf("%s %s", icon, a.Name)
			if i == m.cursor {
				s.WriteString(selectedStyle.Render(line))
			} else {
				s.WriteString(itemStyle.Render(line))
			}
			s.WriteString("\n")
		}
	}

	style := panelStyle
	if m.mode == modeList {
		style = activePanelStyle
	}
	return style.Width(w).Height(h).Render(s.String())
}

func (m Model) detailPanel(w, h int) string {
	var s strings.Builder
	s.WriteString(titleStyle.Render("DETAILS"))
	s.WriteString("\n\n")

	if len(m.apps) == 0 || m.cursor >= len(m.apps) {
		s.WriteString(labelStyle.Render("Select a deployment"))
	} else {
		a := m.apps[m.cursor]
		s.WriteString(fmt.Sprintf("%s%s\n", labelStyle.Render("Name      "), valueStyle.Render(a.Name)))
		s.WriteString(fmt.Sprintf("%s%s\n", labelStyle.Render("Image     "), valueStyle.Render(a.Image)))
		s.WriteString(fmt.Sprintf("%s%s\n", labelStyle.Render("Replicas  "), valueStyle.Render(a.Replicas)))
		if a.Status == "Running" {
			s.WriteString(fmt.Sprintf("%s%s\n", labelStyle.Render("Status    "), runningStyle.Render("● Running")))
		} else {
			s.WriteString(fmt.Sprintf("%s%s\n", labelStyle.Render("Status    "), pendingStyle.Render("○ Pending")))
		}
		s.WriteString(fmt.Sprintf("%s%s\n", labelStyle.Render("NodePort  "), valueStyle.Render(a.NodePort)))
		s.WriteString(fmt.Sprintf("%s%s\n", labelStyle.Render("Host      "), valueStyle.Render(a.Host)))

		if a.URL != "" {
			s.WriteString(fmt.Sprintf("\n%s\n", keyStyle.Render("→ "+a.URL)))
			s.WriteString(fmt.Sprintf("\n%s%s", labelStyle.Render("Hosts: "), valueStyle.Render(m.traefikIP+" "+a.Host)))
		}
	}
	return panelStyle.Width(w).Height(h).Render(s.String())
}

func (m Model) deployPanel(w, h int) string {
	var s strings.Builder
	s.WriteString(titleStyle.Render("NEW DEPLOYMENT"))
	s.WriteString("\n\n")

	labels := []string{"Name", "Image", "Port", "NodePort", "Host", "Replicas"}
	for i, l := range labels {
		s.WriteString(labelStyle.Render(fmt.Sprintf("%-10s", l)))
		if i == m.focus {
			s.WriteString(focusInputStyle.Render(m.inputs[i].View()))
		} else {
			s.WriteString(inputStyle.Render(m.inputs[i].View()))
		}
		s.WriteString("\n")
	}
	s.WriteString("\n")
	s.WriteString(labelStyle.Render("Enter=submit (empty=default)  Esc=cancel"))
	return activePanelStyle.Width(w).Height(h).Render(s.String())
}

func (m Model) deleteDialog() string {
	var s strings.Builder
	s.WriteString(titleStyle.Render("DELETE"))
	s.WriteString("\n\n")
	if m.cursor < len(m.apps) {
		s.WriteString(fmt.Sprintf("Delete %s?\n\n", valueStyle.Render(m.apps[m.cursor].Name)))
	}

	cancel, del := btnStyle.Render("[ Cancel ]"), btnStyle.Render("[ Delete ]")
	if m.btnIdx == 0 {
		cancel = btnActiveStyle.Render("[ Cancel ]")
	} else {
		del = btnDangerStyle.Render("[ Delete ]")
	}
	s.WriteString(cancel + "  " + del + "\n\n")
	s.WriteString(labelStyle.Render("←/→ select • Enter confirm"))

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
		activePanelStyle.Render(s.String()))
}

func (m Model) quitDialog() string {
	var s strings.Builder
	s.WriteString(titleStyle.Render("QUIT"))
	s.WriteString("\n\nExit application?\n\n")

	stay, quit := btnStyle.Render("[ Stay ]"), btnStyle.Render("[ Quit ]")
	if m.btnIdx == 0 {
		stay = btnActiveStyle.Render("[ Stay ]")
	} else {
		quit = btnActiveStyle.Render("[ Quit ]")
	}
	s.WriteString(stay + "  " + quit + "\n\n")
	s.WriteString(labelStyle.Render("←/→ select • Enter confirm"))

	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center,
		activePanelStyle.Render(s.String()))
}

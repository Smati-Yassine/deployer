package tui

import (
	"os/exec"
	"runtime"
	"strconv"

	"deployer/internal/k8s"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type loaded struct {
	apps      []k8s.AppInfo
	err       error
	traefikIP string
}
type deployed struct{ err error }
type deleted struct{ err error }

func (m Model) load() tea.Cmd {
	ctx := m.ctx
	return func() tea.Msg {
		apps, err := m.client.List(ctx)
		ip := m.client.GetTraefikIP(ctx)
		return loaded{apps: apps, err: err, traefikIP: ip}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height

	case tickMsg:
		// Auto-refresh only in list mode - stop tick completely in other modes
		if m.mode == modeList {
			return m, tea.Batch(m.load(), m.tick())
		}
		// Don't restart tick in deploy/delete/quit modes to prevent lag
		return m, nil

	case tea.KeyMsg:
		m.message = ""

		if m.mode == modeDelete || m.mode == modeQuit {
			switch msg.String() {
			case "left", "right", "tab", "h", "l":
				m.btnIdx = 1 - m.btnIdx
			case "enter":
				if m.btnIdx == 1 {
					if m.mode == modeDelete {
						m.mode = modeList
						m.loading = true
						m.message, m.isErr = "Deleting...", false
						return m, tea.Batch(m.doDelete(), m.tick())
					}
					m.Cleanup()
					return m, tea.Quit
				}
				m.mode = modeList
				return m, m.tick()
			case "esc":
				m.mode = modeList
				return m, m.tick()
			}
			return m, nil
		}

		switch msg.String() {
		case "ctrl+c":
			m.Cleanup()
			return m, tea.Quit
		case "q":
			if m.mode == modeList {
				m.mode, m.btnIdx = modeQuit, 0
			} else {
				m.mode = modeList
				return m, m.tick()
			}
		case "esc":
			if m.mode != modeList {
				m.mode = modeList
				return m, m.tick()
			}
		case "up", "k":
			if m.mode == modeList && len(m.apps) > 0 {
				m.cursor--
				if m.cursor < 0 {
					m.cursor = len(m.apps) - 1
				}
			} else if m.mode == modeDeploy {
				m.focusPrev()
			}
		case "down", "j":
			if m.mode == modeList && len(m.apps) > 0 {
				m.cursor++
				if m.cursor >= len(m.apps) {
					m.cursor = 0
				}
			} else if m.mode == modeDeploy {
				m.focusNext()
			}
		case "tab":
			if m.mode == modeDeploy {
				m.focusNext()
			}
		case "shift+tab":
			if m.mode == modeDeploy {
				m.focusPrev()
			}
		case "n":
			if m.mode == modeList {
				m.mode, m.focus = modeDeploy, 0
				m.inputs = newInputs()
				m.inputs[0].Focus()
				return m, textinput.Blink
			}
		case "d":
			if m.mode == modeList && len(m.apps) > 0 {
				m.mode, m.btnIdx = modeDelete, 0
			}
		case "r":
			if m.mode == modeList {
				return m, m.load()
			}
		case "o":
			if m.mode == modeList && len(m.apps) > 0 && m.cursor < len(m.apps) {
				if url := m.apps[m.cursor].URL; url != "" {
					openBrowser(url)
					m.message, m.isErr = "Opening "+url, false
				}
			}
		case "enter":
			if m.mode == modeDeploy && !m.loading {
				if m.focus < len(m.inputs)-1 {
					m.focusNext()
				} else {
					m.loading = true
					m.message, m.isErr = "Deploying...", false
					return m, m.doDeploy()
				}
			}
		}

	case loaded:
		m.loading = false
		if msg.err != nil {
			m.message, m.isErr = msg.err.Error(), true
		} else {
			m.apps = msg.apps
			m.traefikIP = msg.traefikIP
			if m.cursor >= len(m.apps) && len(m.apps) > 0 {
				m.cursor = len(m.apps) - 1
			}
		}

	case deployed:
		m.loading = false
		if msg.err != nil {
			m.message, m.isErr = msg.err.Error(), true
			// Stay in deploy mode so user can fix the issue
		} else {
			m.message, m.isErr, m.mode = "Deployed!", false, modeList
			return m, tea.Batch(m.load(), m.tick())
		}

	case deleted:
		m.loading = false
		if msg.err != nil {
			m.message, m.isErr = "Failed: "+msg.err.Error(), true
		} else {
			m.message, m.isErr = "Deleted!", false
		}
		return m, tea.Batch(m.load(), m.tick())
	}

	if m.mode == modeDeploy && len(m.inputs) > 0 {
		var cmd tea.Cmd
		m.inputs[m.focus], cmd = m.inputs[m.focus].Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *Model) focusNext() {
	m.inputs[m.focus].Blur()
	m.focus = (m.focus + 1) % len(m.inputs)
	m.inputs[m.focus].Focus()
}

func (m *Model) focusPrev() {
	m.inputs[m.focus].Blur()
	m.focus--
	if m.focus < 0 {
		m.focus = len(m.inputs) - 1
	}
	m.inputs[m.focus].Focus()
}

// Default values for deploy form (host is dynamic: name.localhost)
var defaults = []string{"my-app", "nginx:latest", "80", "30080", "", "1"}

func newInputs() []textinput.Model {
	in := make([]textinput.Model, 6)
	placeholders := []string{"my-app", "nginx:latest", "80", "30080", "name.localhost", "1"}
	for i := range in {
		in[i] = textinput.New()
		in[i].Placeholder = placeholders[i]
		in[i].Width = 20
	}
	in[2].Width = 8
	in[3].Width = 8
	in[5].Width = 5
	return in
}

func getVal(in textinput.Model, idx int) string {
	v := in.Value()
	if v == "" {
		return defaults[idx]
	}
	return v
}

func (m Model) doDeploy() tea.Cmd {
	ctx := m.ctx
	return func() tea.Msg {
		name := getVal(m.inputs[0], 0)
		port, _ := strconv.Atoi(getVal(m.inputs[2], 2))
		np, _ := strconv.Atoi(getVal(m.inputs[3], 3))
		rep, _ := strconv.Atoi(getVal(m.inputs[5], 5))

		host := m.inputs[4].Value()
		if host == "" {
			host = name + ".localhost"
		}

		err := m.client.Deploy(ctx, k8s.App{
			Name:     name,
			Image:    getVal(m.inputs[1], 1),
			Port:     int32(port),
			NodePort: int32(np),
			Host:     host,
			Replicas: int32(rep),
		})
		return deployed{err}
	}
}

func (m Model) doDelete() tea.Cmd {
	ctx := m.ctx
	name := m.apps[m.cursor].Name
	return func() tea.Msg { return deleted{m.client.Delete(ctx, name)} }
}


func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	cmd.Start()
}

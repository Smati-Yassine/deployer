package tui

import (
	"context"
	"time"

	"deployer/internal/k8s"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type mode int

const (
	modeList mode = iota
	modeDeploy
	modeDelete
	modeQuit
)

type Model struct {
	client    *k8s.Client
	width     int
	height    int
	mode      mode
	apps      []k8s.AppInfo
	cursor    int
	inputs    []textinput.Model
	focus     int
	btnIdx    int
	message   string
	isErr     bool
	traefikIP string
	loading   bool
	ctx       context.Context
	cancel    context.CancelFunc
}

func New(client *k8s.Client) Model {
	ctx, cancel := context.WithCancel(context.Background())
	return Model{
		client:  client,
		mode:    modeList,
		loading: true,
		ctx:     ctx,
		cancel:  cancel,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(tea.EnterAltScreen, m.load(), m.tick())
}

type tickMsg time.Time

func (m Model) tick() tea.Cmd {
	return tea.Tick(3*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// Cleanup cancels pending operations
func (m Model) Cleanup() {
	if m.cancel != nil {
		m.cancel()
	}
}

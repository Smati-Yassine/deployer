package main

import (
	"bufio"
	"fmt"
	"os"

	"deployer/internal/k8s"
	"deployer/internal/tui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	client, err := k8s.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect to Kubernetes: %v\n", err)
		waitForEnter()
		os.Exit(1)
	}

	p := tea.NewProgram(tui.New(client), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		waitForEnter()
		os.Exit(1)
	}
}

func waitForEnter() {
	fmt.Println("\nPress Enter to exit...")
	bufio.NewReader(os.Stdin).ReadBytes('\n')
}

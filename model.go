package main

import tea "github.com/charmbracelet/bubbletea"

type model struct {
	input   string
	history []string
}

func initialModel() model {
	return model{
		history: []string{
			"Initializing VaniaOS v1.0...",
			"Login successful.",
			"Type `help` to see available commands.",
		},
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

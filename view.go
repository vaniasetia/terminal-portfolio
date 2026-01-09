package main

import "strings"

func (m model) View() string {
	return strings.Join(m.history, "\n") + "\n\n> " + m.input
}

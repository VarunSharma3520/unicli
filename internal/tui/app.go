package tui

import (
	tea "charm.land/bubbletea/v2"
)

func Run() error {
	_, err := NewProgram().Run()
	return err
}

func NewProgram() *tea.Program {
	return tea.NewProgram(NewModel())
}

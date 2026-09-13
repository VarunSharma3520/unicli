package views

import (
	"time"

	"github.com/VarunSharma3520/unicli/internal/state"
)

type MsgPickCLI struct{}
type MsgLoadCLI struct {
	Name string
}
type MsgConfigure struct{}
type MsgPreview struct {
	Command string
	Argv    []string
}
type MsgExecute struct {
	Command string
	Argv    []string
}
type MsgHome struct{}
type MsgBack struct{}
type MsgSettings struct{}
type MsgResult struct {
	RunID    int
	Output   string
	ExitCode int
	Duration time.Duration
}

type MsgCancel struct{}

type MsgSettingsChanged struct {
	Settings state.Settings
}

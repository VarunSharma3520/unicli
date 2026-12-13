package tui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"github.com/VarunSharma3520/unicli/internal/clipboard"
	"github.com/VarunSharma3520/unicli/internal/ir"
	"github.com/VarunSharma3520/unicli/internal/registry"
	"github.com/VarunSharma3520/unicli/internal/runtime"
	"github.com/VarunSharma3520/unicli/internal/state"
	"github.com/VarunSharma3520/unicli/internal/tui/views"
	"path/filepath"
	"strings"
	"time"
)

type Screen int

const (
	HomeScreen Screen = iota
	SelectScreen
	SettingsScreen
	CommandScreen
	ConfigureScreen
	PreviewScreen
	ResultScreen
)

type Model struct {
	screen    Screen
	width     int
	height    int
	runID     int
	cancel    context.CancelFunc
	home      views.HomeModel
	picker    views.SelectModel
	regDir    string
	lastCLI   string
	helpOpen  bool
	help      views.HelpModel
	settings  views.SettingsModel
	prefs     state.Settings
	command   views.CommandModel
	configure views.ConfigureModel
	preview   views.PreviewModel
	result    views.ResultModel
	IR        *ir.IR
}

func newHomeModel(cliName string) views.HomeModel {
	h := views.NewHomeModel()
	h.CLIName = cliName
	return h
}

func cliNames(pkgs []registry.Package) []string {
	var names []string
	for _, p := range pkgs {
		if p.Available {
			names = append(names, p.Name)
		}
	}
	return names
}

func (m Model) availableNames() []string {
	if m.regDir == "" {
		return nil
	}
	pkgs, _ := registry.LoadIndex(m.regDir)
	return cliNames(pkgs)
}

func NewModel() Model {
	regDir := registry.RegistryDir()
	var pkgs []registry.Package
	if regDir != "" {
		pkgs, _ = registry.LoadIndex(regDir)
	}
	var loaded *ir.IR
	lastCLI := ""
	prefs := state.DefaultSettings()
	startup := "last"
	if st, err := state.Load(); err == nil {
		prefs = st.Settings
		startup = st.Startup()
		if startup == "" {
			startup = "last"
		}
		want := ""
		if startup == "last" {
			want = st.LastCLI
		} else if startup != "ask" {
			want = startup
		}
		if want != "" {
			for _, p := range pkgs {
				if !p.Available || p.Name != want {
					continue
				}
				if l, err := ir.LoadFromDir(filepath.Join(regDir, p.Name)); err == nil {
					loaded = l
					lastCLI = p.Name
					break
				}
			}
		}
	}
	if loaded == nil && startup != "ask" {
		for _, p := range pkgs {
			if !p.Available {
				continue
			}
			if l, err := ir.LoadFromDir(filepath.Join(regDir, p.Name)); err == nil {
				loaded = l
				break
			}
		}
	}
	if loaded == nil {
		loaded = &ir.IR{Name: "git", Description: "Git CLI", Root: &ir.Command{Name: "git"}}
	}
	home := newHomeModel(loaded.Name).SetLastCLI(lastCLI)
	settings := views.NewSettingsModel().SetSettings(prefs).SetChoices(cliNames(pkgs))
	clipboard.AutoCopy = prefs.CopyOnSelect
	command := views.NewCommandModel(loaded)
	command.Confirm = prefs.ConfirmExecute
	screen := HomeScreen
	if startup == "ask" {
		screen = SelectScreen
	}
	return Model{
		screen:    screen,
		home:      home,
		settings:  settings,
		command:   command,
		configure: views.NewConfigureModel(loaded),
		preview:   views.NewPreviewModel("", nil),
		result:    views.NewResultModel("", nil),
		IR:        loaded,
		lastCLI:   lastCLI,
		prefs:     prefs,
		picker:    views.NewSelectModel(pkgs),
		regDir:    regDir,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) inputMode() bool {
	switch m.screen {
	case CommandScreen:
		return m.command.Search.Active || m.command.OptList.Editing
	case ConfigureScreen:
		return m.configure.Editing
	case PreviewScreen:
		return m.preview.Editing
	}
	return false
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := msg.(tea.KeyMsg); ok {
		if m.helpOpen {
			if key.String() == "?" || (key.String() == "esc" && !m.help.Filtering) {
				m.helpOpen = false
				return m, nil
			}
			var hcmd tea.Cmd
			m.help, hcmd = m.help.Update(msg)
			return m, hcmd
		}
		if key.String() == "?" && !m.inputMode() {
			m.help = views.NewHelpModel()
			m.help.Width, m.help.Height = m.width, m.height
			m.helpOpen = true
			return m, nil
		}
		switch key.String() {
		case "q", "ctrl+c":
			if key.String() == "ctrl+c" || !m.inputMode() {
				return m, tea.Quit
			}
		case "h":
			if !m.inputMode() {
				switch m.screen {
				case CommandScreen:
					m.screen = SelectScreen
				case ConfigureScreen, SettingsScreen:
					m.screen = HomeScreen
				case PreviewScreen, ResultScreen:
					m.screen = CommandScreen
				}
				return m, nil
			}
		}
	}

	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		m.width, m.height = ws.Width, ws.Height
		m.result.Width = ws.Width
		m.result.Height = ws.Height
		m.picker.Width, m.picker.Height = ws.Width, ws.Height
		m.help.Width, m.help.Height = ws.Width, ws.Height
	}

	switch msg := msg.(type) {
	case views.MsgPickCLI:
		if m.regDir != "" {
			if pkgs, err := registry.LoadIndex(m.regDir); err == nil {
				m.picker = views.NewSelectModel(pkgs)
			}
		}
		m.picker.Width, m.picker.Height = m.width, m.height
		m.screen = SelectScreen
		return m, nil
	case views.MsgLoadCLI:
		loaded, err := ir.LoadFromDir(filepath.Join(m.regDir, msg.Name))
		if err != nil {
			m.picker.Err = "could not load " + msg.Name + ": " + err.Error()
			m.screen = SelectScreen
			return m, nil
		}
		m.IR = loaded
		m.command = views.NewCommandModel(loaded)
		m.command.Confirm = m.prefs.ConfirmExecute
		// The terminal size is usually received while the CLI picker is active.
		// Carry it into the newly created command model so its first render uses
		// the correct responsive layout without waiting for another resize.
		m.command.Width, m.command.Height = m.width, m.height
		m.settings = m.settings.SetChoices(m.availableNames())
		m.configure = views.NewConfigureModel(loaded)
		m.home.CLIName = loaded.Name
		m.lastCLI = loaded.Name
		m.home = m.home.SetLastCLI(loaded.Name)
		_ = state.SaveLastCLI(loaded.Name)
		m.screen = CommandScreen
		return m, nil
	case views.MsgConfigure:
		m.screen = ConfigureScreen
		return m, nil
	case views.MsgHome:
		m.screen = HomeScreen
		return m, nil
	case views.MsgBack:
		m.screen = CommandScreen
		return m, nil
	case views.MsgSettingsChanged:
		m.prefs = msg.Settings
		m.command.Confirm = m.prefs.ConfirmExecute
		clipboard.AutoCopy = m.prefs.CopyOnSelect
		_ = state.SaveSettings(msg.Settings)
		return m, nil
	case views.MsgSettings:
		m.screen = SettingsScreen
		return m, nil
	case views.MsgPreview:
		m.screen = PreviewScreen
		m.preview = views.NewPreviewModel(msg.Command, msg.Argv)
		return m, nil
	case views.MsgExecute:
		m.screen = ResultScreen
		m.runID++
		runID := m.runID
		if m.cancel != nil {
			m.cancel()
		}
		ctx, cancel := context.WithCancel(context.Background())
		m.cancel = cancel
		cliName, argv, cmdStr, env := m.IR.Name, msg.Argv, msg.Command, m.configure.EnvValues
		m.result = views.NewResultModel(cmdStr, argv)
		m.result.Tail = m.prefs.TailOutput
		start := time.Now()
		m.result.Width = m.width
		m.result.Height = m.height
		return m, func() tea.Msg {
			var res runtime.Result
			if argv != nil {
				res = runtime.ExecuteCtx(ctx, cliName, argv, env)
			} else {
				res = runtime.ExecuteRawCtx(ctx, cmdStr, env)
			}
			return views.MsgResult{RunID: runID, Output: res.Output, ExitCode: res.ExitCode, Duration: time.Since(start)}
		}
	case views.MsgCancel:
		if m.cancel != nil {
			m.cancel()
			m.cancel = nil
		}
		return m, nil
	case views.MsgResult:
		if msg.RunID != m.runID {
			return m, nil
		}
		m.cancel = nil
		m.screen = ResultScreen
		m.result.Output = msg.Output
		m.result.ExitCode = msg.ExitCode
		m.result.Duration = msg.Duration
		m.result.Completed = true
		return m, nil
	}

	if m.helpOpen {
		var hcmd tea.Cmd
		m.help, hcmd = m.help.Update(msg)
		return m, hcmd
	}

	var cmd tea.Cmd
	switch m.screen {
	case HomeScreen:
		m.home, cmd = m.home.Update(msg)
	case SelectScreen:
		m.picker, cmd = m.picker.Update(msg)
	case SettingsScreen:
		m.settings, cmd = m.settings.Update(msg)
	case CommandScreen:
		m.command, cmd = m.command.Update(msg)
	case ConfigureScreen:
		m.configure, cmd = m.configure.Update(msg)
	case PreviewScreen:
		m.preview, cmd = m.preview.Update(msg)
	case ResultScreen:
		m.result, cmd = m.result.Update(msg)
	}
	return m, cmd
}

func (m Model) View() tea.View {
	var content string
	switch m.screen {
	case HomeScreen:
		content = m.home.View().Content
	case SelectScreen:
		content = m.picker.View().Content
	case SettingsScreen:
		content = m.settings.View().Content
	case CommandScreen:
		content = m.command.View().Content
	case ConfigureScreen:
		content = m.configure.View().Content
	case PreviewScreen:
		content = m.preview.View().Content
	case ResultScreen:
		content = m.result.View().Content
	}
	if m.helpOpen {
		content = m.help.View().Content
	}
	h := m.height
	if h <= 0 {
		h = 24
	}
	lines := strings.Split(content, "\n")
	if len(lines) < h {
		pad := strings.Repeat("\n", h-len(lines))
		if lines[len(lines)-1] == "" {
			content += pad
		} else {
			content = strings.Join(lines[:len(lines)-1], "\n") + pad + "\n" + lines[len(lines)-1]
		}
	}
	v := tea.NewView(content)
	v.AltScreen = true
	if m.prefs.Mouse {
		v.MouseMode = tea.MouseModeCellMotion
	}
	return v
}

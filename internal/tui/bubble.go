package tui

import (
	"os"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"vibe-running-helper/internal/config"
	"vibe-running-helper/internal/inventory"
	"vibe-running-helper/internal/model"
)

type tuiModel struct {
	app         fullscreenApp
	size        terminalDimensions
	filterInput textinput.Model
}

func runFullScreen(cfg config.Config) error {
	snap, err := inventory.Snapshot(cfg)
	if err != nil {
		return err
	}
	size, err := terminalSize(os.Stdout)
	if err != nil {
		size = terminalDimensions{width: 120, height: 36}
	}
	model := newTUIModel(cfg, snap, size)
	program := tea.NewProgram(model,
		tea.WithInput(os.Stdin),
		tea.WithOutput(os.Stdout),
		tea.WithWindowSize(size.width, size.height),
	)
	_, err = program.Run()
	return err
}

func newTUIModel(cfg config.Config, snap model.InventorySnapshot, size terminalDimensions) tuiModel {
	input := textinput.New()
	input.Prompt = "/"
	input.Placeholder = "filter services"
	input.SetWidth(max(12, size.width/2))
	app := fullscreenApp{
		cfg:         cfg,
		snap:        snap,
		state:       viewState{selected: map[string]bool{}},
		mode:        modeList,
		lastRefresh: snap.ScannedAt,
	}
	return tuiModel{app: app, size: size, filterInput: input}
}

func (model tuiModel) Init() tea.Cmd {
	return tea.RequestWindowSize
}

func (model tuiModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		model.size = terminalDimensions{width: msg.Width, height: msg.Height}
		model.filterInput.SetWidth(max(12, msg.Width/2))
		model.ensureVisible()
		return model, nil
	case tea.KeyPressMsg:
		if model.app.mode == modeFilter {
			return model.handleFilterUpdate(msg)
		}
		services := filterServices(model.app.snap.Services, model.app.state.filter)
		key := keyEventFromTea(msg)
		quit, err := model.app.handleKey(key, services)
		if err != nil {
			model.app.state.message = err.Error()
		}
		if model.app.mode == modeFilter {
			model.filterInput.SetValue(model.app.filterDraft)
			model.filterInput.CursorEnd()
			return model, model.filterInput.Focus()
		}
		model.ensureVisible()
		if quit {
			return model, tea.Quit
		}
		return model, nil
	default:
		return model, nil
	}
}

func (model tuiModel) View() tea.View {
	services := filterServices(model.app.snap.Services, model.app.state.filter)
	model.app.state.clamp(len(services))
	view := tea.NewView(renderStyledFullScreen(model.app, services, model.size))
	view.AltScreen = true
	return view
}

func (model tuiModel) handleFilterUpdate(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch keyEventFromTea(msg).name {
	case "esc":
		model.app.state.filter = model.app.filterDraft
		model.app.mode = modeList
		model.filterInput.Blur()
		model.ensureVisible()
		return model, nil
	case "enter":
		model.app.state.filter = model.filterInput.Value()
		model.app.filterDraft = model.app.state.filter
		model.app.mode = modeList
		model.filterInput.Blur()
		model.ensureVisible()
		return model, nil
	}

	before := model.filterInput.Value()
	input, cmd := model.filterInput.Update(msg)
	model.filterInput = input
	after := model.filterInput.Value()
	if after != before {
		model.app.filterDraft = after
		model.app.state.filter = after
		model.app.state.cursor = 0
		model.app.state.top = 0
		model.ensureVisible()
	}
	return model, cmd
}

func (model *tuiModel) ensureVisible() {
	services := filterServices(model.app.snap.Services, model.app.state.filter)
	model.app.state.ensureVisible(len(services), listViewportHeight(model.size))
}

func keyEventFromTea(msg tea.KeyPressMsg) keyEvent {
	key := msg.Key()
	switch key.Code {
	case tea.KeyUp:
		return keyEvent{name: "up"}
	case tea.KeyDown:
		return keyEvent{name: "down"}
	case tea.KeyPgUp:
		return keyEvent{name: "pageup"}
	case tea.KeyPgDown:
		return keyEvent{name: "pagedown"}
	case tea.KeyHome:
		return keyEvent{name: "g"}
	case tea.KeyEnd:
		return keyEvent{name: "G"}
	case tea.KeyEnter, tea.KeyKpEnter:
		return keyEvent{name: "enter"}
	case tea.KeyEsc:
		return keyEvent{name: "esc"}
	case tea.KeyBackspace:
		return keyEvent{name: "backspace"}
	case tea.KeySpace:
		return keyEvent{name: "space", ch: ' '}
	}
	switch msg.Keystroke() {
	case "ctrl+c":
		return keyEvent{name: "ctrl-c"}
	}
	if key.Text != "" {
		runes := []rune(key.Text)
		if len(runes) > 0 {
			return keyEvent{name: string(runes[0]), ch: runes[0]}
		}
	}
	return keyEvent{name: msg.String()}
}

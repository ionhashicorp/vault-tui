package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
)

type Model struct {
	terminalWidth  int
	terminalHeight int
}

func NewModel() Model {
	m := Model{}

	return m
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.terminalWidth = msg.Width
		m.terminalHeight = msg.Height

	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m Model) View() tea.View {
	contentTemplate := `
Hello vault-tui!

Terminal width:  %d
Terminal height: %d

Press q or Ctrl+C to quit.
`

	content := fmt.Sprintf(
		contentTemplate,
		m.terminalWidth,
		m.terminalHeight,
	)
	view := tea.NewView(content)
	view.AltScreen = true

	return view
}

func main() {
	model := NewModel()
	program := tea.NewProgram(model)

	_, err := program.Run()
	if err != nil {
		fmt.Printf("could not start program: %v\n", err)
		os.Exit(1)
	}
}

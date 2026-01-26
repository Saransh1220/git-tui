package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/saransh1220/git-tui/internal/git"
)

type Model struct {
	Branch   string
	Files    []git.FileStatus
	Selected int
}

func New(branch string, files []git.FileStatus) Model {
	return Model{
		Branch:   branch,
		Files:    files,
		Selected: 0,
	}

}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {

		case "q", "ctrl+c":
			return m, tea.Quit

		case "j", "down":
			if m.Selected < len(m.Files)-1 {
				m.Selected++
			}
		case "k", "up":
			if m.Selected > 0 {
				m.Selected--
			}
		}

	}
	return m, nil
}

func (m Model) View() string {
	s := fmt.Sprintf("On Branch: %s\n\n", m.Branch)

	for i, f := range m.Files {
		curser := " "
		if i == m.Selected {
			curser = "-> "
		}
		s += fmt.Sprintf("%s%s [%c%c]\n",
			curser,
			f.Path,
			f.IndexStat,
			f.WorkStat)
	}
	s += "\n(j/k to move, q to quit)"
	return s
}

package main

import (
	"log"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/saransh1220/git-tui/internal/git"
	"github.com/saransh1220/git-tui/internal/tui"
)

func main() {
	file, err := git.GetStatus()
	if err != nil {
		log.Fatal(err)
	}

	branch, err := git.GetBranchName()
	if err != nil {
		log.Fatal(err)
	}

	model := tui.New(branch, file)

	p := tea.NewProgram(model)
	if err := p.Start(); err != nil {
		log.Fatal(err)
	}
}

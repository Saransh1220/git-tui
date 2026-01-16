package main

import (
	"fmt"

	"github.com/saransh1220/git-tui/internal/git"
)

func main() {
	statuses, err := git.GetStatus()
	if err != nil {
		panic(err)
	}
	branch, err := git.GetBranchName()
	if err != nil {
		panic(err)
	}
	fmt.Println("On Branch :", branch)

	for _, s := range statuses {

		// Untracked
		if s.IndexStat == '?' && s.WorkStat == '?' {
			fmt.Println("Untracked:", s.Path)
			continue
		}

		// Staged changes
		if s.IndexStat != ' ' {
			fmt.Printf("Staged: %c  %s\n", s.IndexStat, s.Path)
		}

		// Unstaged changes
		if s.WorkStat != ' ' {
			fmt.Printf("Unstaged: %c  %s\n", s.WorkStat, s.Path)
		}
	}

}

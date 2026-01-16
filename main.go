package main

import (
	"fmt"
)

func main() {
	statuses, err := GetStatus()
	if err != nil {
		panic(err)
	}
	branch, err := getBranchName()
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

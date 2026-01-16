package main

import (
	"os/exec"
	"strings"
)

type FileStatus struct {
	Path      string
	IndexStat byte
	WorkStat  byte
}

func getBranchName() (string, error) {
	branchStat := exec.Command("git", "branch", "--show-current")
	out, err := branchStat.Output()
	if err != nil {
		return "", err
	}
	res := string(out)
	return strings.TrimSpace(res), nil
}

func GetStatus() ([]FileStatus, error) {

	cmd := exec.Command("git", "status", "--porcelain")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(output), "\n")

	var result []FileStatus

	for _, line := range lines {
		if len(line) < 2 {
			continue
		}

		indexStat := line[0]
		workStat := line[1]
		path := strings.TrimSpace(line[2:])

		result = append(result, FileStatus{
			Path:      path,
			IndexStat: indexStat,
			WorkStat:  workStat,
		})
	}

	return result, nil
}

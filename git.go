package main

import (
	"os/exec"
	"strings"
)

type FileStatus struct {
	Name   string
	Status string
}

var result []FileStatus

func GetStatus() ([]FileStatus, error) {
	// 1. Run: git status --porcelain
	cmd := exec.Command("git", "status", "--porcelain")
	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	// 2. Read output
	// 3. Split by lines
	lines := string(output)
	splitlines := strings.Split(lines, "\n")
	for _, line := range splitlines {
		if line == "" {
			continue
		}
		status := line[0:2]
		file := line[3:]
		result = append(result, FileStatus{
			Name:   file,
			Status: status,
		})
	}
	// 4. Parse each line
	// 5. Return slice of FileStatus
	return result, nil
}

package main

import (
	"fmt"
	"os/exec"
)

// archiveProcessExport packs a pulled process JSON file into a tar.gz named
// after the process title so it can be attached to support tickets.
func archiveProcessExport(processTitle, filePath string) (string, error) {
	archive := fmt.Sprintf("/tmp/%s.tar.gz", processTitle)
	cmd := exec.Command("sh", "-c", "tar -czf '"+archive+"' '"+filePath+"'")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("archive failed: %s: %w", string(out), err)
	}
	return archive, nil
}

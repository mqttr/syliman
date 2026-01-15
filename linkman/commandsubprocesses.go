package linkman

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"

	"github.com/mattn/go-shellwords"
)

func runCommandWithContext(command string, context string, dryRun bool) (string, error) {
	if command == "" {
		return "", nil
	}

	envs, parsedCommand, err := shellwords.ParseWithEnvs(command)
	if err != nil {
		return "", err
	}

	originalDir, err := changeContextWithOriginalDirectory(context)
	if err != nil {
		return "", fmt.Errorf("Subprocess call Error failed to change to new context: %w", err)
	}

	if dryRun {
		log.Printf("Dry Run Command: '%s'\n", command)
		_, err = changeContextWithOriginalDirectory(originalDir)
		if err != nil {
			return "", fmt.Errorf("Subprocess call Error failed to return to original: %w", err)
		}
		return "", nil
	}

	log.Printf("Command: '%s'\n", command)
	cmd := exec.Command(parsedCommand[0], parsedCommand[1:]...)
	cmd.Env = append(cmd.Env, envs...)

	output, err := cmd.Output()
	if err != nil {
		return "", nil
	}

	_, err = changeContextWithOriginalDirectory(originalDir)
	if err != nil {
		return "", fmt.Errorf("Subprocess call Error failed to return to original: %w", err)
	}
	return string(output), nil
}

func changeContextWithOriginalDirectory(context string) (string, error) {
	if context == "" {
		return "", nil
	}

	originalDir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("Failed to get current working directory: %w", err)
	}
	
	if fileStats, err := os.Stat(context); err != nil || !fileStats.IsDir() {
		if !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("Context ('%s') is not a directory: %w", context, err)
		}
		if err = os.MkdirAll(context, 0755); err != nil {
			return "", fmt.Errorf("Failed to make context ('%s') directory: %w", context, err)
		}
	}

	if err = os.Chdir(context); err != nil {
		return "", fmt.Errorf("Failed to move to context ('%s'): %w", context, err)
	}
	return originalDir, nil
}


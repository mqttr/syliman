package linkman

import (
	"errors"
	"log"
	"fmt"
	"os"
	"os/exec"

	"github.com/mattn/go-shellwords"

	"syliman/config"
)

func DoConfiguredLink(conf *config.SylimanConfig, dryRun bool) error {
	output, err := runCommandFromConfig(conf.Global.Commands.Before)
	if output != "" {
		log.Println(output)
	}
	if err != nil {
		log.Fatalln(err)
	}
	
	output, err = runCommandFromConfig(conf.Global.Commands.After)
	if output != "" {
		log.Println(output)
	}
	if err != nil {
		log.Fatalln(err)
	}


	return errors.New("Not implemented")
}

func runCommandFromConfig(command *config.SylimanCommand) (string, error) {
	if command.Command == "" {
		return "", nil
	}

	originalDir := ""
	if command.Context != "" {
		var err error
		originalDir, err = os.Getwd()
		if err != nil {
			return "", fmt.Errorf("Error when running '%s': Failed to get current working directory: %w", command.Command, err)
		}
		
		if fileStats, err := os.Stat(command.Context); err != nil || !fileStats.IsDir() {
			if !errors.Is(err, os.ErrNotExist) {
				return "", fmt.Errorf("Error when running '%s': Context ('%s') is not a directory: %w", command.Command, command.Context, err)
			}
			if err = os.MkdirAll(command.Context, 0755); err != nil {
				return "", fmt.Errorf("Error when running '%s': Failed to make context ('%s') directory: %w", command.Command, command.Context, err)
			}
		}

		if err := os.Chdir(command.Context); err != nil {
			return "", fmt.Errorf("Error when running '%s': Failed to move to context ('%s'): %w", command.Command, command.Context, err)
		}
	}

	log.Println("Running Command: '"+ command.Command +"'", )
	envs, parsedCommand, err := shellwords.ParseWithEnvs(command.Command)
	if err != nil {
		return "", err
	}

	cmd := exec.Command(parsedCommand[0], parsedCommand[1:]...)
	cmd.Env = append(cmd.Env, envs...)

	output, err := cmd.Output()
	if err != nil {
		return "", nil
	}

	if originalDir == "" {
		return string(output), nil
	}

	if err := os.Chdir(originalDir); err != nil {
		return string(output), fmt.Errorf("Error when running '%s': Failed to return to original directory (%s): %w", command.Command, originalDir, err)
	}
	return string(output), nil
}


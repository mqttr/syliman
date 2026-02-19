package linkman

import (
	"errors"
	"log"
	"os"
	"path"
	"path/filepath"
	"time"

	"syliman/config"
)

func DoConfiguredLink(conf *config.SylimanConfig, dryRun bool) error {
	err := runCommandFromConfig(conf.Global.Commands.Before, dryRun); if err != nil {
		return err
	}

	// TODO Identify order
	links := make([]string, len(conf.Links))
	i := 0
	for k := range conf.Links {
		links[i] = k
		i+=1
	}

	operationSteps := Steps()
	undoOperations := false
	failedUndos := make([]error, 0)
	for _, label := range links {
		link := conf.Links[label]
		// TODO Run before command

		// TODO Do linking
		stepOperationsCount := 0
		if info, err := os.Lstat(link.To); err == nil {
			oldFile := path.Join(filepath.Dir(link.To), info.Name() + ".old." + time.Now().UTC().String())
			if err := operationSteps.Move(link.To, oldFile); err != nil {
				log.Printf("Failed to move %s: %s", link.To, err.Error())
				if link.Required || conf.Global.CatastrophicFails {
					undoOperations = true
					break
				}
			}
			log.Printf("replaced %s was moved to %s", link.To, oldFile)
			stepOperationsCount+=1
		}

		if err := operationSteps.Link(link.To, link.From); err != nil {
			stepOperationsCount+=1
			if link.Required || conf.Global.CatastrophicFails {
				undoOperations = true
				break
			}
			if errs := operationSteps.UndoCount(stepOperationsCount); len(errs) != 0 {
				failedUndos = append(failedUndos, errs...)
			}
		}
		// TODO Run after command
		
	}

	if undoOperations {
		failedUndos = append(failedUndos, operationSteps.UndoAll()...)
	}

	if len(failedUndos) != 0 {
		for _, e := range failedUndos {
			log.Printf("Error while attempted to undo operation: %s\n", e)
		}
		return errors.New("Error during undo operation")
	}

	if err := runCommandFromConfig(conf.Global.Commands.After, dryRun); err != nil {
		return err
	}

	return errors.New("Not finished")
}

func runCommandFromConfig(command *config.SylimanCommand, dryRun bool) error {
	output, err := runCommandWithContext(command.Command, command.Context, dryRun)
	if output != "" {
		log.Println(output)
	}
	return err
}


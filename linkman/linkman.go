package linkman

import (
	"errors"
	"log"

	"syliman/config"
)

func DoConfiguredLink(conf *config.SylimanConfig, dryRun bool) error {
	err := runCommandFromConfig(conf.Global.Commands.Before, dryRun)
	if err != nil {
		log.Fatalln(err)
	}
	
	// TODO Identify order

	// TODO collision handling
	// Detect
	// Resolve

	// TODO Run before command
	// TODO Do linking
	// TODO Run after command
	// TODO Revert on catastrophic failure

	err = runCommandFromConfig(conf.Global.Commands.After, dryRun)
	if err != nil {
		log.Fatalln(err)
	}

	return errors.New("Not implemented")
}

func runCommandFromConfig(command *config.SylimanCommand, dryRun bool) error {
	output, err := runCommandWithContext(command.Command, command.Context, dryRun)
	if output != "" {
		log.Println(output)
	}
	return err
}


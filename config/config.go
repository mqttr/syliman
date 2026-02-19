package config

import (
	"fmt"
	"os"
	"path"
	"regexp"
	"strings"

	"github.com/creasty/defaults"
	"github.com/goccy/go-yaml"
)

type SylimanConfig struct {
	Global *SylimanGlobal
	Links map[string]*SylimanLink
}

type SylimanGlobal struct {
	Context string `default:"."`
	Commands *SylimanCommands
	CatastrophicFails bool `yaml:"catastrophic_fails"`
}

type SylimanLink struct {
	From string
	To string
	Required bool
	Relink bool
	DependsOn string `yaml:"depends_on"`
}

type SylimanCommands struct {
	Before *SylimanCommand
	After *SylimanCommand
}

type SylimanCommand struct {
	Command string
	Context string
}

func Load(configPath string) (*SylimanConfig, error) {
	yamlFile, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var config SylimanConfig
	if err = defaults.Set(&config); err != nil {
		return nil, err
	}

	if err = yaml.Unmarshal([]byte(replaceEnvironmentVars(string(yamlFile))), &config); err != nil {
		return nil, err
	}

	for label := range config.Links {
		if config.Links[label].From == "" {
			return nil, fmt.Errorf("Bad Config: 'From' is required in %s", label)
		}
		if config.Links[label].To == "" {
			return nil, fmt.Errorf("Bad Config: 'To' is required in %s", label)
		}
		config.Links[label].To = makeLinksAbsolute(config.Global.Context, config.Links[label].To)
		config.Links[label].From = makeLinksAbsolute(config.Global.Context, config.Links[label].From)
	}

	return &config, nil
}

func replaceEnvironmentVars(input string) string {
	environRegEx := regexp.MustCompile(`\$\{.*?\}`)
	matches := environRegEx.FindAllString(input, -1)
	if len(matches) == 0 {
		return input
	}
	newInput := input
	for _, match := range matches {
		variableName := strings.Trim(match, "${}")
		replacement := os.Getenv(variableName)
		newInput = strings.ReplaceAll(newInput, match, replacement)
	}
	return newInput
}

func makeLinksAbsolute(globalContext string, linkTarget string) string {
	if path.IsAbs(linkTarget) {
		return linkTarget
	}
	return path.Join(globalContext, linkTarget)
}


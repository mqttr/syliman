package config

import (
	"os"

	"github.com/goccy/go-yaml"
	"github.com/creasty/defaults"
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
	Collision *SylimanCollision
	DependsOn string `yaml:"depends_on"`
	commands *SylimanCommands
}

type SylimanCommands struct {
	Before *SylimanCommand
	After *SylimanCommand
}

type SylimanCommand struct {
	Command string
	Context string
}

type SylimanCollision struct {
	Relink bool
	Command string
	Rename string
	Replace bool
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

	if err = yaml.Unmarshal(yamlFile, &config); err != nil {
		return nil, err
	}

	return &config, nil
}


package config

import (
	"errors"
	"os"

	"gopkg.in/yaml.v3"
)

const FileName = ".adocslides.yaml"

type Config struct {
	SourceDir string `yaml:"source"`
	OutputDir string `yaml:"output"`
	Theme	  string `yaml:theme`
	RevealVersion string `yaml:"reveal_version"`
}

func Default() Config {
	return Config {
		SourceDir: "slides",
		OutputDir: "dist",
		Theme: "black",
		RevealVersion: "5.1.0",
	}
}

func Load(path string) (Config,error) {
	cfg := Default();

	data, error := os.ReadFile(path)

	if errors.Is(error, os.ErrNotExist) {
		return cfg, nil
	} 

	if error != nil {
		return cfg, error
	}

	error = yaml.Unmarshal(data, cfg)
	return cfg, error	
}
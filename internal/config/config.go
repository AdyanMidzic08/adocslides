package config

import (
	"errors"
	"os"

	"gopkg.in/yaml.v3"
)

const FileName = ".adocslides.yaml"

type Config struct {
	SourceDir     string `yaml:"source"`
	NotesDir      string `yaml:"notes"`
	OutputDir     string `yaml:"output"`
	Theme         string `yaml:"theme"`
	RevealVersion string `yaml:"reveal_version"`
}

func Default() Config {
	return Config{
		SourceDir:     "slides",
		NotesDir:      "notes",
		OutputDir:     "dist",
		Theme:         "black",
		RevealVersion: "5.1.0",
	}
}

func Load(path string) (Config,error) {
	cfg := Default();

	data, err := os.ReadFile(path)

	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	} 

	if err != nil {
		return cfg, err
	}

	err = yaml.Unmarshal(data, &cfg)
	return cfg, err	
}
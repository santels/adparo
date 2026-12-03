package utils

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

func LoadYAML(path string, out any) error {
	return LoadYAMLWith(os.Open, path, out)
}

func LoadYAMLWith(open func(string) (*os.File, error), path string, out any) error {
	file, err := open(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	defer func() { _ = file.Close() }()

	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)

	if err := decoder.Decode(out); err != nil {
		return fmt.Errorf("parse %s: %w", file.Name(), err)
	}

	return nil
}

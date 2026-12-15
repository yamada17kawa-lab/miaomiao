package parser

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func DataToConfig(data []byte) (*Config, error) {
	var config Config
	err := yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return &config, nil
}

package parser

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Port               int               `yaml:"port"`
	SocksPort          int               `yaml:"socks-port"`
	AllowLan           bool              `yaml:"allow-lan"`
	Mode               string            `yaml:"mode"`
	LogLevel           string            `yaml:"log-level"`
	ExternalController string            `yaml:"external-controller"`
	UnifiedDelay       bool              `yaml:"unified-delay"`
	Hosts              map[string]string `yaml:"hosts"`
	DNS                Dns               `yaml:"dns"`
	Proxies            []Node            `yaml:"proxies"`
	ProxyGroups        []Group           `yaml:"proxy-groups"`
	Rules              []Rule            `yaml:"rules"`
	Raw                map[string]any    `yaml:"-"`
}

type Dns struct {
	Enable            bool              `yaml:"enable"`
	UseHosts          bool              `yaml:"use-hosts"`
	DefaultNameserver []string          `yaml:"default-nameserver"`
	Nameserver        []string          `yaml:"nameserver"`
	NameserverPolicy  map[string]string `yaml:"nameserver-policy"`
}

func (c *Config) UnmarshalYAML(value *yaml.Node) error {
	type plain Config
	if err := value.Decode((*plain)(c)); err != nil {
		return fmt.Errorf("decode config: %w", err)
	}

	m := make(map[string]any)
	if err := value.Decode(&m); err != nil {
		return fmt.Errorf("decode raw config: %w", err)
	}

	c.Raw = m
	return nil
}

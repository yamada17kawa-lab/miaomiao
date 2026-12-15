package parser

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

type Rule struct {
	Type    string `yaml:"type"`    // 如 DOMAIN-SUFFIX, GEOIP
	Payload string `yaml:"payload"` // 域名或 IP
	Target  string `yaml:"target"`  // 走哪个策略组
}

func (r *Rule) UnmarshalYAML(value *yaml.Node) error {

	var s string
	if err := value.Decode(&s); err != nil {
		return err
	}

	split := strings.Split(s, ",")
	if len(split) < 2 {
		return fmt.Errorf("invalid rule: %q", s)
	}
	r.Type = strings.TrimSpace(split[0])
	if len(split) == 2 {
		r.Target = strings.TrimSpace(split[1])
	} else {

		r.Payload = strings.TrimSpace(split[1])
		r.Target = strings.TrimSpace(split[2])
	}

	return nil
}

func (r Rule) MarshalYAML() (interface{}, error) {
	var part []string
	if r.Payload != "" {
		part = []string{r.Type, r.Payload, r.Target}
	} else {
		part = []string{r.Type, r.Target}
	}
	return strings.Join(part, ","), nil
}

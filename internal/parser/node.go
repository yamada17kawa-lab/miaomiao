package parser

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

type Node struct {
	Name   string `yaml:"name"`
	Server string `yaml:"server"`
	Port   int    `yaml:"port"`
	Type   string `yaml:"type"`
	Cipher string `yaml:"cipher"`

	// ss 专用
	Password string `yaml:"password,omitempty"`

	// vmess 专用
	Uuid    string `yaml:"uuid,omitempty"`
	AlterId int    `yaml:"alterId,omitempty"`

	// 通用安全配置
	Tls            bool `yaml:"tls,omitempty"`
	SkipCertVerify bool `yaml:"skip-cert-verify,omitempty"`

	// 底层网络
	Udp bool `yaml:"udp"`

	// 原始节点数据
	Raw map[string]any `yaml:"-"`
}

func (n *Node) UnmarshalYAML(value *yaml.Node) error {
	type node Node
	if err := value.Decode((*node)(n)); err != nil {
		return fmt.Errorf("unable to decode node %d : %w", value.Line, err)
	}

	m := make(map[string]any)
	if err := value.Decode(&m); err != nil {
		return fmt.Errorf("line %d: %w", value.Line, err)
	}
	n.Raw = m
	return nil
}

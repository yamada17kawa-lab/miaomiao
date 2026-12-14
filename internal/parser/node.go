package parser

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
}

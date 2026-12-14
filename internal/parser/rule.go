package parser

type Rule struct {
	Type    string `yaml:"type"`    // 如 DOMAIN-SUFFIX, GEOIP
	Payload string `yaml:"payload"` // 域名或 IP
	Target  string `yaml:"target"`  // 走哪个策略组
}

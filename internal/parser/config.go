package parser

type Config struct {
	Port               int               `yaml:"port"`
	SocksPort          int               `yaml:"socks-port"`
	AllowLan           bool              `yaml:"allow-lan"`
	Mode               string            `yaml:"mode"`
	LogLevel           string            `yaml:"log-level"`
	ExternalController string            `yaml:"external-controller"`
	UnifiedDelay       bool              `yaml:"unified-delay"`
	Hosts              map[string]string `yaml:"hosts"`
	Dns                Dns               `yaml:"dns"`
	Node               []Node            `yaml:"proxies"`
	ProxyGroup         []Group           `yaml:"proxy-group"`
	//Rules              []Rule            `yaml:"rules"`
}

type Dns struct {
	Enable            bool              `yaml:"enable"`
	UseHosts          bool              `yaml:"use-hosts"`
	DefaultNameserver []string          `yaml:"default-nameserver"`
	Nameserver        []string          `yaml:"nameserver"`
	NameserverPolicy  map[string]string `yaml:"nameserver-policy"`
}

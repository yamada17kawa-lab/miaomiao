package main

import (
	"fmt"
	"naraigo/internal/parser"
	"os"

	"gopkg.in/yaml.v3"
)

func main() {
	file, err := os.ReadFile("file/yaml/iKuuu_V2.yaml")
	if err != nil {
		panic(err)
	}

	var cfg parser.Config

	err = yaml.Unmarshal(file, &cfg)
	if err != nil {
		panic(err)
	}

	// 4. 打印测试
	fmt.Printf("本地 HTTP 端口: %d\n", cfg.Port)
	fmt.Printf("模式: %s\n", cfg.Mode)
	fmt.Printf("是否开启 DNS: %v\n", cfg.Dns.Enable)

	// 取 hosts
	fmt.Printf("Facebook 劫持 IP: %s\n", cfg.Hosts["time.facebook.com"])

	// 取 DNS 专线
	fmt.Printf("机场专属 DNS 规则: %s\n", cfg.Dns.NameserverPolicy["+.v51124-4.qpon"])

}

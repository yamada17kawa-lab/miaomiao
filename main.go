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
	fmt.Printf("配置结构: %v\n", cfg)

}

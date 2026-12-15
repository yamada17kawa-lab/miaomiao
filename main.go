package main

import (
	"fmt"
	"naraigo/internal/parser"
	"os"
)

func main() {
	file, err := os.ReadFile("file/yaml/iKuuu_V2.yaml")
	if err != nil {
		panic(err)
	}

	cfg, err := parser.DataToConfig(file)
	if err != nil {
		panic(err)
	}

	//raw := cfg.Raw
	//for k, v := range raw {
	//	fmt.Printf("%s --> %v\n", k, v)
	//}

	proxies := cfg.Proxies
	node1 := proxies[0]
	fmt.Println(node1.Raw)

}

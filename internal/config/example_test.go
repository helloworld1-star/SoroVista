package config_test

import (
	"fmt"

	"github.com/sorotrail/sorovista/internal/config"
)

func ExampleParseNetwork() {
	env := func(key string) string {
		switch key {
		case "NETWORK":
			return "testnet"
		default:
			return ""
		}
	}

	net, err := config.ParseNetwork(env)
	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println(net.Name)
	fmt.Println(net.RPCURL)
	// Output:
	// testnet
	// https://soroban-testnet.stellar.org
}

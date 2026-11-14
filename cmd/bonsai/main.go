// Command bonsai is the CLI entrypoint for the Bonsai agent workflow toolkit.
package main

import (
	"flag"
	"fmt"
)

// version is overridden at build time via:
//
//	go build -ldflags "-X main.version=x.y.z"
var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("bonsai " + version)
		return
	}

	fmt.Println("bonsai — agent-native workflow toolkit (early scaffold)")
}

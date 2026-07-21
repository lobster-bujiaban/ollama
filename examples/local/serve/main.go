package main

import (
	"log"

	"github.com/ollama/ollama/cmd"
)

func main() {
	if err := cmd.RunServer(nil, nil); err != nil {
		log.Fatal(err)
	}
}

package main

import (
	"log"

	"github.com/zeithrold/magnifier/internal/engine"
	"github.com/zeithrold/magnifier/internal/rest"
)

const defaultAddress = "127.0.0.1:9200"

func main() {
	eng := engine.New()
	server := rest.NewServer(eng)
	if err := server.Start(defaultAddress); err != nil {
		log.Fatal(err)
	}
}

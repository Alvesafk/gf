package main

import (
	"log"
	"os"

	"github.com/Alvesafk/gf/internal/config"
)

func main() {
	config, err := config.Build(os.Args)
	if err != nil {
		log.Fatal(err.Error())
	}

	if err = run(config); err != nil {
		log.Fatal(err.Error())
	}
}

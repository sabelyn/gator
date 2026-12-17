package main

import (
	"fmt"
	"log"
	"os"

	"github.com/sabelyn/gator/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}

	cfg.SetUser("Sabel")
	cfg, err = config.Read()
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}

	fmt.Println(cfg)
}

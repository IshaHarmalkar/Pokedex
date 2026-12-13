package main

import (
	"fmt"
	"log"
	"pokedex/config"
	"pokedex/internal/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.Connect(cfg)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	fmt.Println("Successfully connected to MYSQL")
}
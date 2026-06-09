package main

import "jonathangunawan30/rately/config"

func main() {
	viperConfig := config.NewConfig()
	log := config.NewLogger(viperConfig)
	db := config.NewDatabase(viperConfig, log)
	config.Bootstrap(viperConfig, log, db)
}

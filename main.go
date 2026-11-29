package main

import (
	"echo/app"

	_ "embed"

	"charm.land/log/v2"
)

//go:embed banner.txt
var banner string

func main() {
	log.SetLevel(log.DebugLevel)

	a := app.NewApp()

	a.LaunchWorkers()

	a.Start()
}

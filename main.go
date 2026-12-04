package main

import (
	"echo/app"

	_ "embed"

	"charm.land/log/v2"
)

//go:embed banner.txt
var banner string

// test push
// test push2
// push from Dev branch
func main() {
	log.SetLevel(log.DebugLevel)

	a := app.NewApp()

	a.LaunchWorkers()

	a.Start()
}

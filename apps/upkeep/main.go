package main

import (
	"rent/kit/run"
	"rent/svc/upkeep"
)

func main() {
	run.Main("upkeep", upkeep.Boot)
}

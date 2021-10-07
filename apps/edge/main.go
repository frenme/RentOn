package main

import (
	"rent/kit/run"
	"rent/svc/edge"
)

func main() {
	run.Main("edge", edge.Boot)
}

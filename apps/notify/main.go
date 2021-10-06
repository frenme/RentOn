package main

import (
	"rent/kit/run"
	"rent/svc/notify"
)

func main() {
	run.Main("notify", notify.Boot)
}

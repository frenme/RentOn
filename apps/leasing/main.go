package main

import (
	"rent/kit/run"
	"rent/svc/leasing"
)

func main() {
	run.Main("leasing", leasing.Boot)
}

package main

import (
	"rent/kit/run"
	"rent/svc/directory"
)

func main() {
	run.Main("directory", directory.Boot)
}

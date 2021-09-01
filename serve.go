package main

import (
	"flag"
	"log"

	"rent/flats"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	flag.Parse()
	app := flats.New("data/flats.json", "ui")
	log.Fatal(app.Listen(*addr))
}

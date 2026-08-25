package main

import (
	"flag"
	"log"

	"cspplant/internal/console"
	"cspplant/internal/plant"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	data := flag.String("data", "./data", "persistence data directory")
	flag.Parse()

	p := plant.New(*data)
	srv := console.New(p)
	log.Printf("cspplant listening on %s", *addr)
	if err := srv.Run(*addr); err != nil {
		log.Fatal(err)
	}
}

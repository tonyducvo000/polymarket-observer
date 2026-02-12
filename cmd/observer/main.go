package main

import (
	"log"
	"time"
)

func main() {
	log.Println("Observer started (Phase 0)")
	for {
		time.Sleep(30 * time.Second)
		log.Println("Observer heartbeat")
	}
}


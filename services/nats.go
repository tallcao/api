package services

import (
	"log"

	"github.com/nats-io/nats.go"
)

var NC *nats.Conn

func InitNats(url string) {
	if url == "" {
		url = nats.DefaultURL
	}

	nc, err := nats.Connect(url)
	if err != nil {
		log.Fatal("nats connect error:", err)
	}
	NC = nc
}

package websocket

import (
	"api/services"
	"context"

	"github.com/nats-io/nats.go"
)

type Hub struct {
	Clients    map[*Client]bool
	Broadcast  chan []byte
	Register   chan *Client
	Unregister chan *Client

	// RedisChan string
	Ctx context.Context
}

func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[*Client]bool),
		Broadcast:  make(chan []byte),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		// RedisChan:  redisChan,
		Ctx: context.Background(),
	}
}

func (h *Hub) Run() {
	// 启动 Redis 订阅协程
	// go func() {
	// 	pubsub := services.Redis.Subscribe(h.Ctx, h.RedisChan)
	// 	ch := pubsub.Channel()
	// 	for msg := range ch {
	// 		h.Broadcast <- []byte(msg.Payload)
	// 	}
	// }()

	// nats
	go func() {
		services.NC.Subscribe("shadow.update.reported", func(msg *nats.Msg) {
			h.Broadcast <- msg.Data
		})

	}()

	for {
		select {
		case client := <-h.Register:
			h.Clients[client] = true
		case client := <-h.Unregister:
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				close(client.Send)
			}
		case message := <-h.Broadcast:
			// // 发布到 Redis
			// err := services.Redis.Publish(h.Ctx, h.RedisChan, message).Err()
			// if err != nil {
			// 	log.Println("Redis publish error:", err)
			// }
			// 广播给所有本地客户端
			for client := range h.Clients {
				select {
				case client.Send <- message:
				default:
					close(client.Send)
					delete(h.Clients, client)
				}
			}
		}
	}
}

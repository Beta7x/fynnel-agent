package ws

import "log"

type EventRouter struct {
	handlers  map[string]func(*ClientSession, Message)
	Register  chan *ClientSession
	Uregister chan *ClientSession
	Clients   map[string]*ClientSession
}

func NewEventRouter() *EventRouter {
	return &EventRouter{
		handlers:  make(map[string]func(*ClientSession, Message)),
		Register:  make(chan *ClientSession),
		Uregister: make(chan *ClientSession),
		Clients:   make(map[string]*ClientSession),
	}
}

func (r *EventRouter) RegisterHandler(event string, handler func(*ClientSession, Message)) {
	r.handlers[event] = handler
}

func (r *EventRouter) Run() {
	for {
		select {
		case client := <-r.Register:
			r.Clients[client.ID] = client
			log.Printf("[router] Client connected: %s (total: %d)\n", client.ID, len(r.Clients))

		case client := <-r.Uregister:
			if _, ok := r.Clients[client.ID]; ok {
				delete(r.Clients, client.ID)
				close(client.Send)
				log.Printf("[router] Client disconnected: %s (remaining: %d)\n", client.ID, len(r.Clients))
			}
		}
	}
}

func (r *EventRouter) Handle(c *ClientSession, msg Message) {
	if handler, ok := r.handlers[msg.Type]; ok {
		handler(c, msg)
	} else {
		log.Printf("[%s] Unknown event type: %s", c.ID, msg.Type)
	}
}

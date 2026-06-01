package websocket

type Client struct {
	ID     string
	Send   chan []byte
	hub    *Hub
	done   chan struct{}
}

func NewClient(id string, hub *Hub) *Client {
	return &Client{
		ID:   id,
		Send: make(chan []byte, 256),
		hub:  hub,
		done: make(chan struct{}),
	}
}

func (c *Client) Close() {
	close(c.done)
	c.hub.Unregister(c.ID)
}

package gameservice

import (
	"sync"

	"github.com/gorilla/websocket"
)

type Input struct {
	PlayerID  string
	Direction string
}

type PlayerConn struct {
	ID   string
	send chan []byte

	mu   sync.Mutex
	conn *websocket.Conn
}

func (p *PlayerConn) attachConnection(c *websocket.Conn) {
	p.mu.Lock()
	old := p.conn
	p.conn = c
	p.mu.Unlock()

	if old != nil {
		old.Close()
	}
}

func (p *PlayerConn) detachConnection(c *websocket.Conn) {
	p.mu.Lock()
	if p.conn == c {
		p.conn = nil
	}
	p.mu.Unlock()
}

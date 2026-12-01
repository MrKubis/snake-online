package gameservice

import (
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type Match struct {
	Id        string
	Players   []string
	StartedAt time.Time

	connections map[string]*PlayerConn
	inputs      chan Input
}

func (m *Match) broadcast(message []byte) {
	for _, conn := range m.connections {
		select {
		case conn.send <- message:
		default:
		}
	}
}

func (m *Match) playerConnection(id string) *PlayerConn { return m.connections[id] }

func parseMatch(message redis.XMessage) (*Match, error) {
	get := func(k string) (string, error) {
		v, ok := message.Values[k].(string)
		if !ok || v == "" {
			return "", fmt.Errorf("Missing field %q", k)
		}
		return v, nil
	}

	id, err := get("match_id")
	if err != nil {
		return nil, err
	}
	p1, err := get("p1")
	if err != nil {
		return nil, err
	}
	p2, err := get("p2")
	if err != nil {
		return nil, err
	}
	return &Match{
		Id:        id,
		Players:   []string{p1, p2},
		StartedAt: time.Now(),
	}, nil
}

func (m *Match) applyInput(input Input) {

}

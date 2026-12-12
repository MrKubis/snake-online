package gameservice

import (
	"fmt"
	"time"

	snakegame "github.com/MrKubis/snake-online/internal/game"
	"github.com/redis/go-redis/v9"
)

type Match struct {
	Id        string
	Players   []string
	StartedAt time.Time

	ready chan string // playerIds channel telling who is ready

	connections map[string]*PlayerConn
	inputs      chan Input

	Game *snakegame.Game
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
	return newMatch(id, p1, p2), nil
}

func newMatch(id string, p1 string, p2 string) *Match {
	m := &Match{
		Id:          id,
		Players:     []string{p1, p2},
		StartedAt:   time.Now(),
		connections: make(map[string]*PlayerConn),
		inputs:      make(chan Input, 64),
		ready:       make(chan string, 2),
	}

	for _, p := range m.Players {
		m.connections[p] = &PlayerConn{
			ID:   p,
			send: make(chan []byte, 16),
		}
	}
	return m
}

func (m *Match) Start() {
	m.Game = snakegame.NewGame(30, 30, len(m.Players))
}
func (m *Match) ApplyInput(input Input) {
}

func (m *Match) Update() {
	m.Game.Update()
}

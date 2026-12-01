package gameservice

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(*http.Request) bool { return true },
}

func (gs *GameService) handleMatchWS(w http.ResponseWriter, r *http.Request) {
	match := gs.getMatch(chi.URLParam(r, "match_id"))
	if match == nil {
		http.Error(w, "match not found", http.StatusNotFound)
		return
	}
	p := match.playerConnection(r.URL.Query().Get("player_id"))
	if p == nil {
		http.Error(w, "player not found for a match", http.StatusForbidden)
		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}

	p.attachConnection(conn)
	defer func() { p.detachConnection(conn); conn.Close() }()

	quit := make(chan struct{})
	done := make(chan struct{})

	// writing messages here
	go func() {
		defer close(done)
		for {
			select {
			case msg := <-p.send:
				conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
				if conn.WriteMessage(websocket.TextMessage, msg) != nil {
					return
				}
			case <-r.Context().Done():
				return
			case <-quit:
				return
			}
		}
	}()

	// reading messages here
	conn.SetReadLimit(512)
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			break
		}
		var input InputMessage
		if err := json.Unmarshal(data, &input); err != nil {
			continue
		}

		select {
		case match.inputs <- Input{PlayerID: p.ID, Direction: input.Direction}:
		default:
		}
	}

	close(quit)
	conn.Close()
	<-done
}

func (gs *GameService) Routes() http.Handler {
	r := chi.NewRouter()
	r.Get("/internal/matches/{match_id}/ws", gs.handleMatchWS)
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	return r
}

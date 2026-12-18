package gameservice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

type GameService struct {
	rdb      *redis.Client
	cfg      Config
	consumer string

	slots chan struct{}
	wg    sync.WaitGroup

	mu      sync.RWMutex
	matches map[string]*Match
}

func NewGameService(cfg Config) (*GameService, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("Failed to connect to redis. Ping (%s): %w", cfg.RedisAddr, err)
	}

	slog.Info("Connected to redis", "addr", cfg.RedisAddr)

	return &GameService{
		rdb:      rdb,
		cfg:      cfg,
		consumer: cfg.PodAddr,
		slots:    make(chan struct{}, cfg.MaxMatches),
		matches:  make(map[string]*Match),
	}, nil
}

func (gs *GameService) Start(ctx context.Context) {
	// start consuming matches
	err := gs.ensureGroup(ctx)
	if err != nil {
		slog.Error("Failed to create consumer group", "error", err)
		return
	}
	slog.Info("Game service started")

	for ctx.Err() == nil {
		free := gs.freeSlots()
		if free == 0 {
			select {
			case <-ctx.Done():
			case <-time.After(500 * time.Millisecond):
			}
			continue
		}
		gs.readNew(ctx, free)
	}
	slog.Info("Shutting down, waiting for matches")
	gs.wg.Wait()
}

func (gs *GameService) ensureGroup(ctx context.Context) error {
	err := gs.rdb.XGroupCreateMkStream(ctx, streamMatches, groupGameService, "0").Err()
	if err != nil && !strings.HasPrefix(err.Error(), "BUSYGROUP") {
		return err
	}
	return nil
}

func (gs *GameService) freeSlots() int {
	return cap(gs.slots) - len(gs.slots)
}

func (gs *GameService) readNew(ctx context.Context, count int) {
	streams, err := gs.rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    groupGameService,
		Consumer: gs.consumer,
		Streams:  []string{streamMatches, ">"},
		Count:    int64(count),
		Block:    time.Second,
	}).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) || ctx.Err() != nil {
			return
		}
		slog.Error("XREADGROUP failed", "error", err)
		// sleep here maybe???
		return
	}

	for _, s := range streams {
		for _, message := range s.Messages {
			gs.handleEntry(ctx, message)
		}
	}
}

func (gs *GameService) handleEntry(ctx context.Context, message redis.XMessage) {
	match, err := parseMatch(message)
	if err != nil {
		slog.Error("Invalid record match, dropping record", "id", message.ID)
		gs.ack(ctx, message.ID)
		return
	}
	select {
	case gs.slots <- struct{}{}:
	default:
		return
	}
	slotHeld := true
	defer func() {
		if slotHeld {
			<-gs.slots
		}
	}()
	claimed, err := gs.claimMatch(ctx, match.Id)
	if err != nil {
		slog.Error("SETNX pod key failed", "match_id", match.Id, "error", err)
		return
	}

	if !claimed {
		if gs.hasMatch(match.Id) {
			if err := gs.notifyPlayers(ctx, match); err != nil {
				slog.Error("re-notify failed", "match_id", match.Id, "error", err)
				return
			}
		} else {
			slog.Info("match is occupied by other pod, skipping", "match_id", match.Id)
		}
		gs.ack(ctx, message.ID)
		return
	}

	gs.addMatch(match)
	slotHeld = false

	gs.wg.Go(func() {
		defer func() { <-gs.slots }()
		defer gs.removeMatch(match)

		gs.runMatch(ctx, match)
		// RUN MATCH HERE
	})

	if err := gs.notifyPlayers(ctx, match); err != nil {
		slog.Error("match_found publish failed", "match_id", match.Id, "error", err)
		return
	}
	gs.ack(ctx, message.ID)
}

func (gs *GameService) ack(ctx context.Context, id string) {
	if err := gs.rdb.XAck(ctx, streamMatches, groupGameService, id).Err(); err != nil {
		slog.Error("XACK failed", "id", id, "error", err)
	}
}

func (gs *GameService) claimMatch(ctx context.Context, id string) (bool, error) {
	return gs.rdb.SetNX(ctx,
		matchPodKey(id),
		gs.cfg.PodAddr,
		gs.cfg.PodKeyTTL).Result()
}

func (gs *GameService) hasMatch(matchId string) bool {
	gs.mu.RLock()
	_, ok := gs.matches[matchId]
	gs.mu.RUnlock()

	return ok
}

func (gs *GameService) addMatch(m *Match) {
	gs.mu.Lock()
	gs.matches[m.Id] = m
	gs.mu.Unlock()
}

func (gs *GameService) removeMatch(m *Match) {
	gs.mu.Lock()
	delete(gs.matches, m.Id)
	gs.mu.Unlock()
}

func (gs *GameService) getMatch(id string) *Match {
	gs.mu.RLock()
	defer gs.mu.RUnlock()
	return gs.matches[id]
}

func (gs *GameService) runMatch(ctx context.Context, m *Match) {
	slog.Info("Match started", "match_id", m.Id)
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	m.Start()

	for {
		select {
		case <-ctx.Done():
			slog.Info("Match interrupted", "match_id", m.Id)
			return
		case input := <-m.inputs:
			m.ApplyInput(input)
		case <-ticker.C:
			m.Update()
			// update game here

			// perform game logic
			// notify players
			m.broadcast(m.Game.ToMessage())
			m.broadcast([]byte("sup"))
		}
	}
}

func (gs *GameService) notifyPlayers(ctx context.Context, match *Match) error {
	payload, _ := json.Marshal(map[string]any{
		"type":    "match_found",
		"payload": map[string]string{"match_id": match.Id},
	})

	for _, p := range match.Players {
		if err := gs.rdb.Publish(ctx, "player:"+p, payload).Err(); err != nil {
			return err
		}
	}
	return nil
}

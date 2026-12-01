package gameservice

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	ServerAddr string
	RedisAddr  string
	PodAddr    string
	PodKeyTTL  time.Duration
	MaxMatches int
}

func ConfigFromEnv() Config {
	return Config{
		RedisAddr:  getenv("REDDIS_ADDR", "localhost:6379"),
		ServerAddr: getenv("SERVER_ADDR", ":3100"),
		PodAddr:    getenv("POD_ADDR", "localhost:3100"),
		PodKeyTTL:  getenvDuration("POD_KEY_TTL", 10*time.Second),
		MaxMatches: getenvInt("MAX_MATCHES", 10),
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return def
}

func getenvDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			return d
		}
	}
	return def
}

package platform

import "os"

type Config struct {
	Address     string
	DatabaseURL string
	SessionTTL  string
}

func LoadConfig() Config {
	addr := os.Getenv("HOMEGRID_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	db := os.Getenv("HOMEGRID_DATABASE_URL")
	if db == "" {
		db = "postgres://localhost/homegrid"
	}
	ttl := os.Getenv("HOMEGRID_SESSION_TTL")
	if ttl == "" {
		ttl = "24h"
	}
	return Config{Address: addr, DatabaseURL: db, SessionTTL: ttl}
}

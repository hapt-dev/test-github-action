package config

import (
	"os"
	"strconv"
	"time"
)

// DB holds the DB configuration
type DB struct {
	DBUri           string
	Debug           bool
	MaxOpenConn     int
	MaxIdleConn     int
	MaxConnLifetime time.Duration
	MaxConnIdletime time.Duration
	RedisUri        string
	RedisTokenUri   string
}

var db = &DB{}

// DBCfg returns the default DB configuration
func DBCfg() *DB {
	return db
}

// LoadDBCfg loads DB configuration
func LoadDBCfg() {
	db.RedisUri = os.Getenv("REDIS_URL_CACHE")
	db.RedisTokenUri = os.Getenv("REDIS_URL_TOKEN")
	db.DBUri = os.Getenv("DB_URI")
	if db.DBUri == "" {
		db.DBUri = "postgres://postgres:123456@localhost:5432/home?sslmode=disable"
	}
	db.Debug, _ = strconv.ParseBool(os.Getenv("DB_DEBUG"))
	db.MaxOpenConn, _ = strconv.Atoi(os.Getenv("DB_MAX_OPEN_CONNECTIONS"))
	db.MaxIdleConn, _ = strconv.Atoi(os.Getenv("DB_MAX_IDLE_CONNECTIONS"))
	lifeTime, _ := strconv.Atoi(os.Getenv("DB_MAX_LIFETIME_CONNECTIONS"))
	idleTime, _ := strconv.Atoi(os.Getenv("DB_MAX_IDLETIME_CONNECTIONS"))
	db.MaxConnLifetime = time.Duration(lifeTime) * time.Minute
	db.MaxConnIdletime = time.Duration(idleTime) * time.Minute
}

package config

import (
	"os"
)

// Config holds application configuration.
type Config struct {
	ServerPort string
	MySQLDSN   string
}

// Load reads config from environment.
// Precedence: MYSQL_DSN > Railway vars (MYSQLHOST, MYSQLPORT, MYSQLUSER, MYSQLPASSWORD, MYSQLDATABASE).
func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3002"
	}
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		dsn = "root:root@tcp(127.0.0.1:3306)/wallet_db?parseTime=true&loc=UTC"
	}

	return &Config{
		ServerPort: port,
		MySQLDSN:   dsn,
	}
}

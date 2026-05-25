package config

import "os"

type Config struct {
	MySQLDSN string
	Port     string
}

func Load() *Config {
	dsn := os.Getenv("BEE_MYSQL_DSN")
	if dsn == "" {
		dsn = "root:root@tcp(127.0.0.1:3306)/bee_hive?charset=utf8mb4&parseTime=True&loc=Local"
	}
	port := os.Getenv("BEE_PORT")
	if port == "" {
		port = "8080"
	}
	return &Config{
		MySQLDSN: dsn,
		Port:     port,
	}
}

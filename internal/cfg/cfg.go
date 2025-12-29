package cfg

import "os"

type Config struct {
	ServerPort    string
	RedisAddr     string
	RedisPassword string
	RedisDB       int
	WindowSize    int
	AnomalyZScore float64
}

func InitCfg() Config {
	return Config{
		ServerPort:    getEnv("SERVER_PORT", "8080"),
		RedisAddr:     getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisDB:       0,
		WindowSize:    50,
		AnomalyZScore: 2.0,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

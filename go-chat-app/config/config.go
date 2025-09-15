package config

import "os"

type Config struct {
	DB   DBConfig
	AMQP AMQPConfig
	JWT  JWTConfig
}

type DBConfig struct {
	DSN string
}

type AMQPConfig struct {
	DSN string
}

type JWTConfig struct {
	Secret string
}

func LoadConfig() Config {
	return Config{
		DB: DBConfig{
			DSN: getEnv("DATABASE_URL", "postgresql://user:password@localhost:5432/go_chat_api?sslmode=disable"),
		},
		AMQP: AMQPConfig{
			DSN: getEnv("AMQP_URL", "amqp://guest:guest@localhost:5672/"),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", "mi-clave-secreta-para-jwt"),
		},
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func (c *DBConfig) GetDSN() string {
	return c.DSN
}
func (c *AMQPConfig) GetDSN() string {
	return c.DSN
}

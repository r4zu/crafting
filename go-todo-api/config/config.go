package config

import "fmt"

type DBConfig struct {
	User     string
	Password string
	DBName   string
	Host     string
	Port     string
	SSLMode  string
}

func DefaultDBConfig() DBConfig {
	return DBConfig{
		User:     "User",
		Password: "password",
		DBName:   "go_todo_api",
		Host:     "localhost",
		Port:     "5432",
		SSLMode:  "disable",
	}
}

func (c *DBConfig) DSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode)
}

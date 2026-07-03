package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	App 	AppConfig
	HTTP    HTTPConfig 
	DB 		DBConfig
} 

type AppConfig struct {
	Env string
}

type HTTPConfig struct {
	Port 			string
}

type DBConfig struct {
	Host 		string
	Port 		string
	User 		string
	Password 	string
	Name 		string
}

func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		fmt.Println(err)
	}

	cfg := &Config{
		App: AppConfig{
			Env: getEnv("APP_ENV","development"),
		},
		HTTP: HTTPConfig{
			Port: getEnv("PORT","8080"),
		},
		DB:  DBConfig{
            Host:     mustEnv("DB_HOST"),
            Port:     mustEnv("DB_PORT"),
            User:     mustEnv("DB_USER"),
            Password: mustEnv("DB_PASSWORD"),
			Name: 	  mustEnv("DB_NAME"),	
        },
	}
	return cfg
}

func getEnv(key,fallback string) string {
	if value , ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func mustEnv(key string) string {
	value,ok := os.LookupEnv(key);
	if !ok {
		log.Fatalf("%s is required",key)
	} 
	return value
}
package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	WTSecert        string
	TokenExpiration time.Duration
	Port            string
}

func Load() *Config {

	err := godotenv.Load()

	var token_expiration time.Duration

	if err != nil {
		log.Println("erro , .env is not loading ")
	}

	wt_secert := os.Getenv("WT_SECRET")
	token_exp := os.Getenv("TOKEN_EXPIRATION")
	port := os.Getenv("SERVER_PORT")

	if token_exp == "" {
		log.Println(" Token Expiration is missing")
		token_expiration = 15
	} else {

		duration, err := time.ParseDuration(token_exp)

		if err != nil {
			token_expiration = 15
		} else {
			token_expiration = duration
		}

	}

	return &Config{
		WTSecert:        wt_secert,
		TokenExpiration: token_expiration,
		Port:            port,
	}

}

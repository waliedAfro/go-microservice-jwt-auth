package main

import (
	"fmt"
	"go-jwt-auth/internal/config"
	"go-jwt-auth/internal/router"
	"log"
	"net/http"
)

func main() {

	cfg := config.Load()

	r := router.New()

	log.Printf("Server running on :%s", cfg.Port)

	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", cfg.Port), r))
}

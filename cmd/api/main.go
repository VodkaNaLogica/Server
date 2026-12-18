package main

import (
	server "Server"
	"Server/internal/config"
	"Server/internal/router"
	"Server/pkg/database"
	"context"
	"log"
	"net"
	"net/http"
	"time"
)

func IPdeSaida() (net.IP, error) {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	return conn.LocalAddr().(*net.UDPAddr).IP, nil
}

func main() {
	server.SetEnvs() // Temporario

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("ERRO: ", err)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	mux := http.NewServeMux()

	router.Register(mux)

	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: mux,
	}

	ip, err := IPdeSaida()
	if err != nil {
		log.Println(err)
	}

	log.Printf("SERVER iniciado em %s%s", ip, server.Addr)

	if err := server.ListenAndServe(); err != nil {
		log.Fatal("ERRO:", err)
	}
}

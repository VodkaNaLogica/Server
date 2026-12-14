package main

import (
	server "Server"
	"Server/internal/config"
	"Server/internal/router"
	"log"
	"net"
	"net/http"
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

	mux := http.NewServeMux()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("ERRO: ", err)
	}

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

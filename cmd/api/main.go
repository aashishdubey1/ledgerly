package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/aashishdubey1/ledgerly/internal/config"
	"github.com/aashishdubey1/ledgerly/internal/db"
)

func main(){
	cfg := config.Load()


	pool,err := db.NewDbPool(cfg.DB)
	if err != nil {
		log.Fatalf("[FATAL] Database connection failed %v",err)
	}
	defer pool.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("/",func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("hola amigo"))
	})

	server := &http.Server{
		Addr: fmt.Sprintf(":%s",cfg.HTTP.Port),
		Handler: mux,
		ReadTimeout: 5 * time.Second ,
		WriteTimeout: 10 * time.Second,
		IdleTimeout: 120 * time.Second,	
	}

	log.Printf("[INFO] Server is running on port %s...", cfg.HTTP.Port)
	err = server.ListenAndServe()
	if err != nil {
		log.Fatalf("[FATAL] Error while starting the server: %v", err)
	}
}
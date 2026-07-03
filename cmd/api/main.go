package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/aashishdubey1/ledgerly/internal/config"
)

func main(){
	cfg := config.Load()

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

	fmt.Println("server is running")
	err := server.ListenAndServe()
	if err != nil {
		log.Fatal("error while starting the server",err)
	}
}
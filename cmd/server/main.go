package main

import (
	"log"
	"net/http"
	"os"

	"media-transcoding/internal/api"
	"media-transcoding/internal/service"
	"media-transcoding/internal/store"
)

func main() {
	addr := os.Getenv("MEDIA_ADDR")
	if addr == "" {
		addr = ":8090"
	}
	handler := api.Handler{Service: service.New(store.NewMemory())}
	log.Printf("media transcoding service listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, handler.Routes()))
}

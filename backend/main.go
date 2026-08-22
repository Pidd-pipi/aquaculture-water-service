package main

import (
	"embed"
	"example.com/aquaculture-water-service/api"
	"example.com/aquaculture-water-service/config"
	"example.com/aquaculture-water-service/store"
	"io/fs"
	"log"
	"strconv"
)

//go:embed web/*
var webFiles embed.FS

func main() {
	webFS, err := fs.Sub(webFiles, "web")
	if err != nil {
		log.Fatal(err)
	}
	port := config.Port()
	log.Printf("aquaculture water service listening on :%d", port)
	log.Fatal(serveAddress(":"+strconv.Itoa(port), api.NewRouter(store.New(), webFS)))
}

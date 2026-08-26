package main

import (
	"github.com/wyw14/cry-139/internal/api"
	"github.com/wyw14/cry-139/internal/service"
	"log"
	"net/http"
	"os"
)

func main() {
	address := os.Getenv("FLOATLINE_ADDR")
	if address == "" {
		address = "127.0.0.1:21239"
	}
	dataDir := os.Getenv("FLOATLINE_DATA_DIR")
	if dataDir == "" {
		dataDir = "data"
	}
	runtime, err := service.NewPersistent(dataDir)
	if err != nil {
		log.Fatal(err)
	}
	if err := runtime.Start(); err != nil {
		log.Fatal(err)
	}
	log.Fatal(http.ListenAndServe(address, api.NewRouter(runtime)))
}

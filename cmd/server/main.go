package main

import (
	"log"

	"github.com/aleury/proglog/internal/server"
)

func main() {
	srv := server.New(":8080")
	log.Fatal(srv.ListenAndServe())
}

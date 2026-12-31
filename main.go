package main

import (
	"log"
	"net/http"

	"github.com/Ankumeah/tinyReg/apis"
	"github.com/Ankumeah/tinyReg/env"
	"github.com/Ankumeah/tinyReg/middlewares"
)

func main() {
	LoadEnv()
	LoadStorage()
	LoadDB()

	mux := http.NewServeMux()
	apis.Handle(mux)

	log.Println("Serving on " + env.Env.Host)
	if err := http.ListenAndServe(
		env.Env.Host,
		middlewares.Log(mux),
	); err != nil {
		log.Fatalf("Error while serving: %v\n", err)
	}
}

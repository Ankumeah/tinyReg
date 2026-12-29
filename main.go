package main

import (
	"log"
	"net/http"

	"github.com/Ankumeah/tinyReg/apis"
	"github.com/Ankumeah/tinyReg/app"
)

func main() {
	LoadEnv()

	mux := http.NewServeMux()
	apis.Handle(mux)

	log.Println("Serving on " + app.App.Env.Host)
	if err := http.ListenAndServe(app.App.Env.Host, mux); err != nil {
		log.Fatalf("Error while serving: %v\n", err)
	}
}

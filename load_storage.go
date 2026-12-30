package main

import (
	"log"

	"github.com/Ankumeah/tinyReg/app"
	"github.com/Ankumeah/tinyReg/env"
	"github.com/Ankumeah/tinyReg/storage"
)

func LoadStorage() {
	stFunc, ok := storage.Storages[env.Env.StorageType]
	if !ok {
		log.Fatalf("Unknown storage type: %s\n", env.Env.StorageType)
	}

	st, err := stFunc()
	if err != nil {
		log.Fatalf("Error getting storage: %v\n", err)
	}

	app.App.Storage = st
}

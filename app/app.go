package app

import (
	"github.com/Ankumeah/tinyReg/db"
	"github.com/Ankumeah/tinyReg/storage"
)

var App = struct {
	Storage storage.Storage
	DB      db.DB
}{}

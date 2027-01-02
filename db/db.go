package db

import (
	"context"

	"github.com/Ankumeah/tinyReg/modals"
)

type DB interface {
	Init() error // No fancy migrations here
	UpdateManifest(ctx context.Context, image modals.Image, manifest modals.Manifest) error
	GetManifest(ctx context.Context, image modals.Image) (modals.Manifest, error)
	GetTags(ctx context.Context, image modals.Image) ([]string, error)
}

var DBs = map[string]func() (DB, error){}

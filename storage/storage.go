package storage

import (
	"io"

	"github.com/Ankumeah/tinyReg/modals"
)

type Storage interface {
	CheckBlob(hash string) (int64, error)
	GetBlob(hash string) (io.ReadCloser, error)
	WriteBlob(hash string, r io.Reader) error

	CheckManifest(image modals.Image) (int64, error)
	GetManifest(image modals.Image) (io.ReadCloser, error)
	WriteMainfest(image modals.Image, r io.ReadCloser) (string, *string, error)
}

var Storages = map[string]func() (Storage, error){}

package db

import (
	"context"
	"database/sql"
	"errors"

	_ "modernc.org/sqlite"

	"github.com/Ankumeah/tinyReg/env"
	"github.com/Ankumeah/tinyReg/errs"
	"github.com/Ankumeah/tinyReg/modals"
)

type Sqlite struct {
	db *sql.DB
}

func init() {
	DBs["sqlite"] = func() (DB, error) {
		db, err := sql.Open("sqlite", env.Env.DBPath)

		return &Sqlite{
			db: db,
		}, err
	}
}

func (d *Sqlite) Init() error {
	_, err := d.db.Exec(`
    CREATE TABLE IF NOT EXISTS manifests(
      image TEXT PRIMARY KEY,
      hash TEXT,
      type TEXT
    );
  `)

	return err
}

func (d *Sqlite) UpdateManifest(ctx context.Context, image modals.Image, manifest modals.Manifest) error {
	_, err := d.db.ExecContext(
		ctx,
		`
      INSERT INTO manifests(image, hash, type)
      VALUES(?, ?, ?)
      ON CONFLICT (image) DO UPDATE
      SET
        hash = excluded.hash,
        type = excluded.type;
    `,
		image.String()+image.Ref,
		manifest.Hash,
		manifest.Typ,
	)

	return err
}

func (d *Sqlite) GetManifest(ctx context.Context, image modals.Image) (modals.Manifest, error) {
	manifest := modals.Manifest{}

	err := d.db.QueryRowContext(
		ctx,
		`
      SELECT hash, type FROM manifests
      WHERE image = ?;
    `,
		image.String()+image.Ref,
	).Scan(&manifest.Hash, &manifest.Typ)
	if errors.Is(err, sql.ErrNoRows) {
		err = errs.InvalidManifest
	}

	return manifest, err
}

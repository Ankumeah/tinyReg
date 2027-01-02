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
      image TEXT NOT NULL,
      ref   TEXT NOT NULL,
      hash    TEXT NOT NULL,
      type    TEXT NOT NULL,
      tagged  INTEGER NOT NULL CHECK (tagged IN (0, 1)),

      PRIMARY KEY (image, ref)
    );
  `)

	return err
}

func (d *Sqlite) UpdateManifest(ctx context.Context, image modals.Image, manifest modals.Manifest) error {
	_, err := d.db.ExecContext(
		ctx,
		`
      INSERT INTO manifests(image, ref, hash, type, tagged)
      VALUES(?, ?, ?, ?, ?)
      ON CONFLICT (image, ref) DO UPDATE
      SET
        hash = excluded.hash,
        type = excluded.type,
        tagged = excluded.tagged;
    `,
		image.String(),
		image.Ref,
		manifest.Hash,
		manifest.Typ,
		image.Tagged,
	)

	return err
}

func (d *Sqlite) GetManifest(ctx context.Context, image modals.Image) (modals.Manifest, error) {
	manifest := modals.Manifest{}

	err := d.db.QueryRowContext(
		ctx,
		`
      SELECT hash, type FROM manifests
      WHERE
        image = ? AND
        ref = ?;
    `,
		image.String(), image.Ref,
	).Scan(&manifest.Hash, &manifest.Typ)
	if errors.Is(err, sql.ErrNoRows) {
		err = errs.InvalidManifest
	}

	return manifest, err
}

func (d *Sqlite) GetTags(ctx context.Context, image modals.Image) ([]string, error) {
	rows, err := d.db.QueryContext(
		ctx,
		`
      SELECT ref
      FROM manifests
      WHERE
        image   = ?     AND
        tagged  = TRUE
      ORDER BY ref COLLATE NOCASE;
    `,
		image.String(),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := []string{}
	for rows.Next() {
		tag := ""
		if err := rows.Scan(&tag); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}

	if len(tags) < 1 {
		return nil, errs.InvalidRepo
	}

	return tags, nil
}

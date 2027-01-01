package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"uuid"

	"github.com/Ankumeah/tinyReg/env"
	"github.com/Ankumeah/tinyReg/errs"
	"github.com/Ankumeah/tinyReg/modals"
)

const localBlobDir = "blobs"
const localManifestDir = "manifests"

type Local struct {
	BasePath string
}

func init() {
	Storages["local"] = func() (Storage, error) {
		for _, dir := range []string{localBlobDir, localManifestDir} {
			if err := os.MkdirAll(
				filepath.Join(env.Env.StoragePath, dir),
				0o755,
			); err != nil {
				return nil, err
			}
		}

		return Local{
			BasePath: env.Env.StoragePath,
		}, nil
	}
}

func (s Local) CheckBlob(hash string) (int64, error) {
	info, err := os.Stat(filepath.Join(s.BasePath, localBlobDir, hash))
	if errors.Is(err, os.ErrNotExist) {
		return 0, errs.InvalidBlob
	} else if err != nil {
		return 0, err
	}

	return info.Size(), nil
}

func (s Local) GetBlob(hash string) (io.ReadCloser, error) {
	path := filepath.Join(s.BasePath, localBlobDir, hash)

	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, errs.InvalidBlob
	}

	return file, err
}

func (s Local) WriteBlob(hash string, r io.Reader) error {
	path := filepath.Join(s.BasePath, localBlobDir, hash)
	tmpPath := path + "." + uuid.New().String()

	file, err := os.OpenFile(
		tmpPath,
		os.O_CREATE|os.O_EXCL|os.O_WRONLY,
		0644,
	)
	if err != nil {
		return err
	}
	defer func() {
		file.Close()
		os.RemoveAll(tmpPath)
	}()

	hasher := sha256.New()

	if _, err := io.Copy(io.MultiWriter(file, hasher), r); err != nil {
		return err
	}

	if hash != hex.EncodeToString(hasher.Sum(nil)) {
		return errs.MismatchedDigest
	}

	return os.Rename(tmpPath, path)
}

func (s Local) getManifestPath(image modals.Image) string {
	return filepath.Join(s.BasePath, localManifestDir, image.String()+"-"+image.Ref)
}

func (s Local) CheckManifest(image modals.Image) (int64, error) {
	info, err := os.Stat(s.getManifestPath(image))
	if errors.Is(err, os.ErrNotExist) {
		return 0, errs.InvalidManifest
	}

	return info.Size(), err
}

func (s Local) GetManifest(image modals.Image) (io.ReadCloser, error) {
	file, err := os.Open(s.getManifestPath(image))
	if errors.Is(err, os.ErrNotExist) {
		return nil, errs.InvalidManifest
	}

	return file, err
}

func (s Local) WriteMainfest(image modals.Image, r io.ReadCloser) (string, *string, error) {
	path := s.getManifestPath(image)
	tmpPath := path + "." + uuid.New().String()

	if err := os.MkdirAll(
		filepath.Dir(path),
		0755,
	); err != nil {
		return "", nil, err
	}

	file, err := os.OpenFile(
		tmpPath,
		os.O_CREATE|os.O_EXCL|os.O_WRONLY,
		0644,
	)
	if err != nil {
		return "", nil, err
	}
	defer func() {
		file.Close()
		os.RemoveAll(tmpPath)
	}()

	hasher := sha256.New()
	mulWriter := io.MultiWriter(file, hasher)
	tee := io.TeeReader(r, mulWriter)

	mainfest := struct {
		MediaType *string `json:"mediaType"`
		Config    struct {
			Digest string `json:"digest"`
		} `json:"config"`
		Layers []struct {
			Digest string `json:"digest"`
		} `json:"layers"`
	}{}

	if err := json.NewDecoder(tee).Decode(&mainfest); err != nil {
		return "", nil, errs.InvalidJSON
	}

	// WARNING
	// If we ever add a delete blob feature
	// then we need to add a lock to prevent races
	for _, layer := range mainfest.Layers {
		digest, ok := strings.CutPrefix(layer.Digest, "sha256:")
		if !ok {
			return "", nil, errs.InvalidDigest
		}

		if _, err := os.Stat(
			filepath.Join(
				env.Env.StoragePath,
				localBlobDir,
				digest,
			),
		); errors.Is(err, os.ErrNotExist) {
			return "", nil, errs.InvalidDigest
		} else if err != nil {
			return "", nil, err
		}
	}

	if _, err := io.Copy(io.Discard, tee); err != nil {
		return "", nil, err
	}

	hash := hex.EncodeToString(hasher.Sum(nil))

	return hash, mainfest.MediaType, os.Rename(tmpPath, path)
}

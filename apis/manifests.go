package apis

import (
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/Ankumeah/tinyReg/app"
	"github.com/Ankumeah/tinyReg/modals"
	"github.com/Ankumeah/tinyReg/storage"
)

func manifests(root Route) {
	root.Handle(
		"HEAD /{owner}/{image}/manifests/{ref}",
		func(w http.ResponseWriter, r *http.Request) {
			image, ok := modals.NewImage(
				r.PathValue("owner"),
				r.PathValue("image"),
				r.PathValue("ref"),
			)
			if !ok {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("Invalid image"))
				return
			}

			size, hash, err := app.App.Storage.CheckManifest(image)
			if errors.Is(err, storage.InvalidManifest) {
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte(err.Error()))
				return
			} else if err != nil {
				log.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			// TODO: Read content type from  DB
			w.Header().Set("Content-Type", "application/vnd.oci.image.manifest.v1+json")
			w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
			w.Header().Set("Docker-Content-Digest", "sha256:"+hash)
		},
	)

	root.Handle(
		"GET /{owner}/{image}/manifests/{ref}",
		func(w http.ResponseWriter, r *http.Request) {
			image, ok := modals.NewImage(
				r.PathValue("owner"),
				r.PathValue("image"),
				r.PathValue("ref"),
			)
			if !ok {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("Invalid image"))
				return
			}

			manifest, hash, err := app.App.Storage.GetManifest(image)
			if errors.Is(err, storage.InvalidManifest) {
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte(err.Error()))
				return
			} else if err != nil {
				log.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			defer manifest.Close()

			_, err = io.Copy(w, manifest)
			if err != nil {
				log.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			w.Header().Set("Docker-Content-Digest", "sha256:"+hash)
			w.Header().Set("Content-Type", "application/vnd.oci.image.manifest.v1+json")
		},
	)

	root.Handle(
		"PUT /{owner}/{image}/manifests/{ref}",
		func(w http.ResponseWriter, r *http.Request) {
			if r.Body == nil {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("Expected body"))
				return
			}
			defer r.Body.Close()

			image, ok := modals.NewImage(
				r.PathValue("owner"),
				r.PathValue("image"),
				r.PathValue("ref"),
			)
			if !ok {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("Invalid image"))
				return
			}

			hash, err := app.App.Storage.WriteMainfest(image, r.Body)
			if errors.Is(err, storage.InvalidJSON) || errors.Is(err, storage.InvalidDigest) {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(err.Error()))
				return
			} else if err != nil {
				log.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			w.Header().Set("Location", "/v2/"+image.String()+"/manifests/"+r.PathValue("ref"))
			w.Header().Set("Docker-Content-Digest", "sha256:"+hash)
			w.WriteHeader(http.StatusCreated)
		},
	)
}

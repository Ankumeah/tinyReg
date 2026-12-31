package apis

import (
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/Ankumeah/tinyReg/app"
	"github.com/Ankumeah/tinyReg/errs"
	"github.com/Ankumeah/tinyReg/modals"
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

			size, err := app.App.Storage.CheckManifest(image)
			if errors.Is(err, errs.InvalidManifest) {
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte(err.Error()))
				return
			} else if err != nil {
				log.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			manifest, err := app.App.DB.GetManifest(r.Context(), image)
			if errors.Is(err, errs.InvalidManifest) {
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte(err.Error()))
				return
			} else if err != nil {
				log.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", manifest.Typ)
			w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
			w.Header().Set("Docker-Content-Digest", "sha256:"+manifest.Hash)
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

			mFile, err := app.App.Storage.GetManifest(image)
			if errors.Is(err, errs.InvalidManifest) {
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte(err.Error()))
				return
			} else if err != nil {
				log.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			defer mFile.Close()

			manifest, err := app.App.DB.GetManifest(r.Context(), image)
			if errors.Is(err, errs.InvalidManifest) {
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte(err.Error()))
				return
			} else if err != nil {
				log.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			_, err = io.Copy(w, mFile)
			if err != nil {
				log.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			w.Header().Set("Docker-Content-Digest", "sha256:"+manifest.Hash)
			w.Header().Set("Content-Type", manifest.Typ)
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

			hash, typ, err := app.App.Storage.WriteMainfest(image, r.Body)
			if errors.Is(err, errs.InvalidJSON) || errors.Is(err, errs.InvalidDigest) {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(err.Error()))
				return
			} else if err != nil {
				log.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			if typ == nil {
				typ = new(string)
				*typ = r.Header.Get("Content-Type")
			}

			if err := app.App.DB.UpdateManifest(
				r.Context(),
				image,
				modals.Manifest{
					Hash: hash,
					Typ:  *typ,
				},
			); err != nil {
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

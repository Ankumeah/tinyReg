package apis

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"uuid"

	"github.com/Ankumeah/tinyReg/app"
	"github.com/Ankumeah/tinyReg/modals"
	"github.com/Ankumeah/tinyReg/storage"
)

var activeUploads = map[string]modals.Image{}
var uploadsMapMU = sync.RWMutex{}

func uploadImage(root Route) {
	root.Handle(
		"HEAD /{owner}/{image}/blobs/{ref}",
		func(w http.ResponseWriter, r *http.Request) {
			size, err := app.App.Storage.CheckBlob(r.PathValue("ref"))
			if err != nil {
				log.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			if size < 0 {
				w.WriteHeader(http.StatusNotFound)
				return
			}

			w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
			w.WriteHeader(http.StatusOK)
			return
		},
	)

	root.Handle(
		"POST /{owner}/{image}/blobs/uploads/",
		func(w http.ResponseWriter, r *http.Request) {
			image, ok := modals.NewImage(
				r.PathValue("owner"),
				r.PathValue("image"),
				"",
			)
			if !ok {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("Invalid image name"))
				return
			}

			session := uuid.New().String()

			func() {
				uploadsMapMU.Lock()
				defer uploadsMapMU.Unlock()

				activeUploads[session] = image
			}()

			w.Header().Set("Location", "/v2/"+image.String()+"/blobs/uploads/"+session)
			w.WriteHeader(http.StatusAccepted)
		},
	)

	root.Handle(
		"PUT /{owner}/{image}/blobs/uploads/{session}",
		func(w http.ResponseWriter, r *http.Request) {
			var image modals.Image
			var ok bool

			func() {
				uploadsMapMU.RLock()
				defer uploadsMapMU.RUnlock()

				image, ok = activeUploads[r.PathValue("session")]
			}()
			if !ok {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("Invalid session"))
				return
			}

			if image.String() != r.PathValue("owner")+"/"+r.PathValue("image") {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("Incorrect image"))
				return
			}

			hash, ok := strings.CutPrefix(r.URL.Query().Get("digest"), "sha256:")
			if !ok {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("Expected sha256 digest"))
				return
			}

			if r.Body == nil {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("Expected body"))
				return
			}
			defer r.Body.Close()

			err := app.App.Storage.WriteBlob(hash, r.Body)
			if errors.Is(err, storage.MismatchedDigest) {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte(err.Error()))
				return
			} else if err != nil {
				log.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			w.Header().Set("Location", "/v2/"+image.String()+"/blobs/sha256:"+hash)
			w.Header().Set("Docker-Content-Digest", "sha256:"+hash)
			w.WriteHeader(http.StatusCreated)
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

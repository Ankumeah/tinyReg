package apis

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Ankumeah/tinyReg/app"
	"github.com/Ankumeah/tinyReg/errs"
	"github.com/Ankumeah/tinyReg/modals"
)

func tags(root Route) {
	root.Handle(
		"GET /{owner}/{image}/tags/list",
		func(w http.ResponseWriter, r *http.Request) {
			image, ok := modals.NewImage(
				r.PathValue("owner"),
				r.PathValue("image"),
				"",
			)
			if !ok {
				w.WriteHeader(http.StatusBadRequest)
				w.Write([]byte("Invalid image"))
				return
			}

			tags, err := app.App.DB.GetTags(r.Context(), image)
			if errors.Is(err, errs.InvalidRepo) {
				w.WriteHeader(http.StatusNotFound)
				w.Write([]byte(err.Error()))
				return
			}

			// Ignore error here as this encode only fails
			// when we cant write to `w` in which case there
			// isent really anythnig we can do
			_ = json.NewEncoder(w).Encode(
				struct {
					Name string   `json:"name"`
					Tags []string `json:"tags"`
				}{
					Name: image.String(),
					Tags: tags,
				},
			)
		},
	)
}

package apis

import (
	"net/http"
)

func ping(root Route) {
	root.Handle(
		"GET /",
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Docker-Distribution-API-Version", "registry/2.0")
			w.WriteHeader(http.StatusOK)
		},
	)
}

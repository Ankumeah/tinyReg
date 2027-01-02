package apis

import (
	"net/http"
)

func Handle(mux *http.ServeMux) {
	apiRoute := NewRoute(mux, "/v2")

	ping(apiRoute)
	blobs(apiRoute)
	manifests(apiRoute)
	tags(apiRoute)
}

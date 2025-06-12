package v1

import (
	"net/http"

	config "github.com/yusing/go-proxy/internal/config/types"
	"github.com/yusing/go-proxy/internal/homepage"
	"github.com/yusing/go-proxy/internal/net/gphttp"
)

// ListMetadataHandler handles requests for combined app metadata including both
// icon information and rich app metadata from selfhst/apps.
//
// Query parameters:
//   - reference: The app reference to get metadata for (required)
//
// Response:
//   - 200: JSON object containing combined metadata
//   - 400: Missing or invalid reference
//   - 404: No metadata found for the reference
func ListMetadataHandler(cfg config.ConfigInstance, w http.ResponseWriter, r *http.Request) {
	ref := r.FormValue("reference")
	if ref == "" {
		gphttp.BadRequest(w, "missing reference")
		return
	}

	info, ok := homepage.GetAppInfo(ref)
	if !ok {
		gphttp.NotFound(w, "metadata not found")
		return
	}

	gphttp.RespondJSON(w, r, info)
} 
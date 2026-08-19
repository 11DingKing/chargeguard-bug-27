package httpapi

import (
	"chargeguard/internal/charging"
	"encoding/json"
	"net/http"
)

var hazardQuery = charging.NewHazardQuery()

func TaskHTTPHandler(w http.ResponseWriter, r *http.Request) {
	f := charging.HazardFilter{Tenant: r.URL.Query().Get("tenant"), Kind: r.URL.Query().Get("kind"), Status: r.URL.Query().Get("status")}
	_ = json.NewEncoder(w).Encode(map[string]any{"items": hazardQuery.List(f), "total": hazardQuery.Count(f)})
}

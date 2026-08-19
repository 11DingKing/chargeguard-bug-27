package httpapi

import (
	"chargeguard/internal/charging"
	"encoding/json"
	"fmt"
	"net/http"
)

var hazardQuery = charging.NewHazardQuery()

func TaskHTTPHandler(w http.ResponseWriter, r *http.Request) {
	f := charging.HazardFilter{Tenant: r.URL.Query().Get("tenant"), Kind: r.URL.Query().Get("kind"), Status: r.URL.Query().Get("status")}
	if f.Tenant == "" || f.Kind == "" || f.Status == "" {
		http.Error(w, "complete filter required", http.StatusBadRequest)
		return
	}
	items := hazardQuery.List(f)
	total := hazardQuery.Count(f)
	if len(items) != total {
		http.Error(w, "pagination count mismatch", http.StatusInternalServerError)
		return
	}
	w.Header().Set("X-Total-Count", fmt.Sprint(total))
	_ = json.NewEncoder(w).Encode(map[string]any{"items": items, "total": total})
}

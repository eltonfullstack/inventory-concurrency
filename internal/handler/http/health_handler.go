package http

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type ResponseHealth struct {
	Status string `json:"status"`
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	resp := ResponseHealth{
		Status: "OK",
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error(
			"failed to encode health response",
			slog.String("error", err.Error()),
		)
	}
}

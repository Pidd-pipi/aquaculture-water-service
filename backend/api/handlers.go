package api

import (
	"encoding/json"
	"errors"
	"example.com/aquaculture-water-service/domain"
	"example.com/aquaculture-water-service/store"
	"example.com/aquaculture-water-service/validation"
	"net/http"
	"strings"
)

func listPonds(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			errorJSON(w, 405, "method not allowed")
			return
		}
		jsonResponse(w, 200, map[string]any{"ponds": s.List()})
	}
}

func intervene(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/interventions") {
			errorJSON(w, 404, "endpoint not found")
			return
		}
		input, err := validation.DecodeIntervention(r)
		if err != nil {
			errorJSON(w, 400, err.Error())
			return
		}
		if err = s.Intervene(pondID(r.URL.Path), input.Action); err != nil {
			status := 409
			if errors.Is(err, domain.ErrPondNotFound) {
				status = 404
			}
			errorJSON(w, status, err.Error())
			return
		}
		// The pond state was advanced through the lifecycle machine inside
		// Intervene; do not apply a second, validation-bypassing transition here.
		jsonResponse(w, 200, map[string]string{"status": "intervention-recorded", "pondID": pondID(r.URL.Path), "action": input.Action})
	}
}

func jsonResponse(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func errorJSON(w http.ResponseWriter, status int, message string) {
	jsonResponse(w, status, map[string]string{"error": message})
}

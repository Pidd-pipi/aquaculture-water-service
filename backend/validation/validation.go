package validation

import (
	"encoding/json"
	"errors"
	"example.com/aquaculture-water-service/domain"
	"io"
	"net/http"
	"strings"
)

func DecodeIntervention(r *http.Request) (domain.InterventionRequest, error) {
	var input domain.InterventionRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 2048)).Decode(&input); err != nil {
		return input, errors.New("body must be valid JSON")
	}
	if strings.TrimSpace(input.Action) == "" {
		return input, errors.New("action is required")
	}
	return input, nil
}

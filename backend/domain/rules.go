package domain

import "errors"

var ErrPondNotFound = errors.New("pond not found")

func ApplyIntervention(pond *Pond, action string) error {
	if pond.WaterState == "stable" {
		return errors.New("stable pond does not need intervention")
	}
	if action != "aerate" && action != "exchange" && action != "isolate" {
		return errors.New("unsupported intervention")
	}
	pond.Intervention = action
	return nil
}

package domain

import "errors"

var (
	ErrPondNotFound   = errors.New("pond not found")
	ErrPondInterventionStable = errors.New("stable pond does not need intervention")
)

// ApplyIntervention validates an intervention against the pond's current state
// and advances the pond through the lifecycle machine. It records the action
// and the resulting state only when the transition is legal; otherwise it
// leaves the pond untouched and returns ErrPondIllegalTransition.
func ApplyIntervention(pond *Pond, action string) error {
	if pond.WaterState == "stable" {
		return ErrPondInterventionStable
	}
	target, ok := LifecycleTarget(PondState(pond.WaterState), action)
	if !ok {
		return ErrPondIllegalTransition
	}
	lifecycle := NewPondLifecycle()
	if err := lifecycle.Apply(pond, target); err != nil {
		return err
	}
	pond.Intervention = action
	return nil
}

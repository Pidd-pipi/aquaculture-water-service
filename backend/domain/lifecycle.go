package domain

import (
	"errors"
	"fmt"
)

var ErrPondIllegalTransition = errors.New("illegal pond transition")

// PondState 描述池塘水质生命周期状态。
type PondState string

const (
	PondStateMonitoring PondState = "monitoring"
	PondStateAttention  PondState = "attention"
	PondStateRecovery   PondState = "recovery"
	PondStateStable     PondState = "stable"
)

var pondTransitionTable = map[PondState]map[PondState]bool{
	PondStateMonitoring: {PondStateAttention: true, PondStateStable: true},
	PondStateAttention:  {PondStateRecovery: true},
	PondStateRecovery:   {PondStateStable: true, PondStateAttention: true},
	// stable is terminal: once water quality is stable it must not regress.
	PondStateStable: {},
}

// PondLifecycle 负责池塘水质状态迁移校验。
type PondLifecycle struct{}

func NewPondLifecycle() *PondLifecycle { return &PondLifecycle{} }

func (l *PondLifecycle) CanTransition(from, to PondState) bool {
	return from == to || pondTransitionTable[from][to]
}

func (l *PondLifecycle) Apply(pond *Pond, to PondState) error {
	if pond == nil {
		return errors.New("pond is required")
	}
	from := PondState(pond.WaterState)
	if !l.CanTransition(from, to) {
		return fmt.Errorf("%w: %s to %s", ErrPondIllegalTransition, from, to)
	}
	pond.WaterState = string(to)
	return nil
}

// LifecycleTarget resolves the target state an intervention action drives a pond
// toward, given its current state. ok reports whether the action is permitted
// from the current state; when ok is false the caller must reject the request
// rather than transition the pond.
func LifecycleTarget(current PondState, action string) (target PondState, ok bool) {
	switch action {
	case "aerate":
		return PondStateRecovery, current == PondStateAttention
	case "exchange":
		return PondStateStable, current == PondStateRecovery
	case "isolate":
		return PondStateAttention, current == PondStateRecovery
	default:
		return PondStateStable, false
	}
}

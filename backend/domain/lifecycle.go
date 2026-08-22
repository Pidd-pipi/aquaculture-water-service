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
	PondStateAttention:  {},
	PondStateRecovery:   {PondStateStable: true, PondStateAttention: true},
	PondStateStable:     {PondStateAttention: true},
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

// LifecycleTarget 根据干预动作给出期望到达的池塘状态。
func LifecycleTarget(action string) PondState {
	switch action {
	case "exchange":
		return PondStateAttention
	case "isolate":
		return PondStateStable
	default:
		return PondStateStable
	}
}

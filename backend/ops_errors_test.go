package main

import (
	"errors"
	"net/http"
	"testing"
)

func TestOpsErrorChainPreserved(t *testing.T) {
	err := wrapOps("create", "store.put", ErrOpsNotFound)
	if !errors.Is(err, ErrOpsNotFound) {
		t.Fatalf("errors.Is(err, ErrOpsNotFound) = false, chain broken: %v", err)
	}
	var typed *OpsError
	if !errors.As(err, &typed) {
		t.Fatalf("errors.As failed: %v", err)
	}
	if typed.Code != "create" {
		t.Fatalf("typed.Code = %q, want create", typed.Code)
	}
	if typed.Operation != "store.put" {
		t.Fatalf("typed.Operation = %q, want store.put", typed.Operation)
	}
}

func TestOpsCodeClassifiesSentinels(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{ErrOpsNotFound, "not_found"},
		{ErrOpsConflict, "conflict"},
		{ErrOpsInvalid, "invalid"},
		{ErrOpsTransition, "transition"},
		{ErrOpsPolicy, "policy"},
		{errors.New("unknown"), "internal"},
	}
	for _, c := range cases {
		if got := opsCode(c.err); got != c.want {
			t.Errorf("opsCode(%v) = %q, want %q", c.err, got, c.want)
		}
	}
}

func TestOpsIsNotFoundHelper(t *testing.T) {
	if !opsIsNotFound(ErrOpsNotFound) {
		t.Fatal("opsIsNotFound(ErrOpsNotFound) = false")
	}
	if opsIsNotFound(ErrOpsConflict) {
		t.Fatal("opsIsNotFound(ErrOpsConflict) = true")
	}
	if !opsIsNotFound(wrapOps("get", "store.get", ErrOpsNotFound)) {
		t.Fatal("opsIsNotFound(wrapped not found) = false")
	}
}

func TestOpsErrorStatusMapping(t *testing.T) {
	cases := []struct {
		err  error
		want int
	}{
		{ErrOpsNotFound, http.StatusNotFound},
		{ErrOpsConflict, http.StatusConflict},
		{ErrOpsInvalid, http.StatusBadRequest},
		{ErrOpsTransition, http.StatusConflict},
		{ErrOpsPolicy, http.StatusForbidden},
		{errors.New("boom"), http.StatusInternalServerError},
	}
	for _, c := range cases {
		if got := opsErrorStatus(c.err); got != c.want {
			t.Errorf("opsErrorStatus(%v) = %d, want %d", c.err, got, c.want)
		}
	}
}

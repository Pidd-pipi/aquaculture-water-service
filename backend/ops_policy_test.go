package main

import "testing"

func TestOpsPolicyRegistryEmptyDefault(t *testing.T) {
	defer func() {
		if rec := recover(); rec != nil {
			t.Fatalf("panic: %v", rec)
		}
	}()
	reg := newOpsPolicyRegistry(nil)
	policy := reg.Default()
	if policy.RequiredLabel == "" {
		t.Fatal("default policy missing required label")
	}
}

func TestOpsPolicyProviderTypedNil(t *testing.T) {
	defer func() {
		if rec := recover(); rec != nil {
			t.Fatalf("panic: %v", rec)
		}
	}()
	provider := opsPolicyProvider(nil)
	if provider == nil {
		return
	}
	policy := provider.Default()
	if policy.MaxActive <= 0 {
		t.Fatal("bad default policy from provider")
	}
}

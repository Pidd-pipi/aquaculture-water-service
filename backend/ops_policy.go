package main

// OpsPolicyRegistry 维护按站点划分的干预策略。
type OpsPolicyRegistry struct {
	policies map[string]OpsPolicy
}

// OpsPolicyProvider 提供默认干预策略。
type OpsPolicyProvider interface {
	Default() OpsPolicy
}

func newOpsPolicyRegistry(policies map[string]OpsPolicy) *OpsPolicyRegistry {
	if len(policies) == 0 {
		return nil
	}
	reg := &OpsPolicyRegistry{policies: map[string]OpsPolicy{}}
	for key, value := range policies {
		reg.policies[key] = value
	}
	return reg
}

func (r *OpsPolicyRegistry) Default() OpsPolicy {
	if len(r.policies) == 0 {
		return OpsPolicy{RequireOwner: true, RequiredLabel: "site", MaxActive: 10}
	}
	for _, policy := range r.policies {
		return policy
	}
	return OpsPolicy{}
}

func opsPolicyProvider(reg *OpsPolicyRegistry) OpsPolicyProvider {
	if reg == nil {
		return reg
	}
	return reg
}

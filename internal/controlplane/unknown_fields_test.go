package controlplane

import "testing"

func TestUnknownFieldAllowlistValidation(t *testing.T) {
	for _, ok := range [][]string{nil, {"foo"}, {"x_custom_metadata"}, {"provider_trace"}} {
		if err := validateUnknownFieldAllowlist(ok); err != nil {
			t.Errorf("allowlist %v rejected: %v", ok, err)
		}
	}
	for _, bad := range [][]string{{"base_url"}, {"api_key"}, {"authorization"}, {"x-baton-debug"}, {"bad field"}, {""}} {
		if err := validateUnknownFieldAllowlist(bad); err == nil {
			t.Errorf("allowlist %v accepted", bad)
		}
	}
}

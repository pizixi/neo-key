package service

import "testing"

func TestPublicSiteConfigKeysUnique(t *testing.T) {
	seen := make(map[string]struct{}, len(publicSiteKeys))
	for _, key := range publicSiteKeys {
		if _, exists := seen[key]; exists {
			t.Fatalf("duplicate public site key: %s", key)
		}
		seen[key] = struct{}{}
	}
}

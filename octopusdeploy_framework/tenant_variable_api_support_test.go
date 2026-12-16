package octopusdeploy_framework

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSupportsTenantVariablesV2(t *testing.T) {
	toggleOn := map[string]bool{tenantVariableScopingFeatureToggle: true}
	toggleOff := map[string]bool{tenantVariableScopingFeatureToggle: false}
	toggleMissing := map[string]bool{"SomeOtherFeatureToggle": true}

	tests := []struct {
		name     string
		version  string
		toggles  map[string]bool
		expected bool
	}{
		{"toggle enabled before removal", "2026.4.1000", toggleOn, true},
		{"toggle disabled before removal", "2026.4.1000", toggleOff, false},
		{"server predates the toggle", "2022.3.10000", toggleMissing, false},
		{"server predates the feature toggles endpoint", "2022.3.10000", nil, false},
		{"toggle removed", "2027.1.322", toggleMissing, true},
		{"toggle removed, later version", "2027.1.1782", toggleMissing, true},
		{"toggle removed, feature toggles failed to load", "2027.1.1782", nil, true},
		{"last build before removal without toggle", "2027.1.321", toggleMissing, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &Config{OctopusVersion: tt.version, FeatureToggles: tt.toggles}
			assert.Equal(t, tt.expected, supportsTenantVariablesV2(config))
		})
	}
}

func TestSupportsTenantVariablesV2WithoutConfig(t *testing.T) {
	assert.False(t, supportsTenantVariablesV2(nil))
}

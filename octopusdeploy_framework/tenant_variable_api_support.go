package octopusdeploy_framework

const (
	tenantVariableScopingFeatureToggle = "CommonVariableScopingFeatureToggle"

	// tenantVariableScopingToggleRemovedVersion is the first Octopus Server version where
	// CommonVariableScopingFeatureToggle was removed and the V2 tenant variable API is always on.
	// From this version the server no longer reports the toggle.
	tenantVariableScopingToggleRemovedVersion = "2027.1.322"
)

// supportsTenantVariablesV2 reports whether the connected Octopus Server supports the V2 tenant variable API
// (separate common and project variable endpoints with scoping).
//
//   - The server reports the toggle: use its value, so servers that still have it disabled stay on V1.
//   - The server doesn't report the toggle: either it predates the toggle (V1 only) or it removed the toggle
//     (V2 always on). The server version tells them apart.
func supportsTenantVariablesV2(config *Config) bool {
	if config == nil {
		return false
	}

	if config.FeatureToggles != nil {
		if enabled, ok := config.FeatureToggles[tenantVariableScopingFeatureToggle]; ok {
			return enabled
		}
	}

	return config.IsVersionSameOrGreaterThan(tenantVariableScopingToggleRemovedVersion)
}

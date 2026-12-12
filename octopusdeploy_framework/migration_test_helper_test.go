package octopusdeploy_framework

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// useRegistryProviders uses an empty Terraform CLI config for the test, so dev_overrides cannot replace the released
// provider in a migration test's first step with a local build.
func useRegistryProviders(t *testing.T) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "terraform.tfrc")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatalf("unable to write empty Terraform CLI configuration: %s", err)
	}
	t.Setenv("TF_CLI_CONFIG_FILE", path)
}

// releasedProvider pins a published release, normally the last one in which the resource was SDK based.
func releasedProvider(version string) map[string]resource.ExternalProvider {
	return map[string]resource.ExternalProvider{
		"octopusdeploy": {
			VersionConstraint: version,
			Source:            "OctopusDeploy/octopusdeploy",
		},
	}
}

package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

func TestGcpAccountResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	prefix := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	testAccountMigration(t, "octopusdeploy_gcp_account", func(name string) string {
		return accountMigrationScopeConfig(space.ID, prefix) + fmt.Sprintf(`
resource "octopusdeploy_gcp_account" "account" {
  name                              = "%s"
  description                       = "GCP account migration test"
  space_id                          = "%s"
  json_key                          = "{\"type\":\"service_account\"}"
  environments                      = [octopusdeploy_environment.env1.id, octopusdeploy_environment.env2.id]
  tenanted_deployment_participation = "TenantedOrUntenanted"
  tenants                           = [octopusdeploy_tenant.tenant.id]
  tenant_tags                       = ["${octopusdeploy_tag_set.tag_set.name}/${octopusdeploy_tag.tag.name}"]
}`, name, space.ID)
	})
}

func TestGcpAccountResource_UpgradeFromSDK_ToPluginFramework_Minimal(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	testAccountMigration(t, "octopusdeploy_gcp_account", func(name string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_gcp_account" "account" {
  name     = "%s"
  json_key = "{\"type\":\"service_account\"}"
}`, name)
	})
}

func TestGcpAccountResource_UpgradeFromSDK_ToPluginFramework_ZeroValues(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	testAccountMigration(t, "octopusdeploy_gcp_account", func(name string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_gcp_account" "account" {
  name         = "%s"
  json_key     = "{\"type\":\"service_account\"}"
  description  = ""
  environments = []
  tenants      = []
  tenant_tags  = []
}`, name)
	})
}

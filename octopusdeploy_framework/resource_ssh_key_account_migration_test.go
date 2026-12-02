package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

func TestSSHKeyAccountResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	prefix := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	testAccountMigration(t, "octopusdeploy_ssh_key_account", func(name string) string {
		return accountMigrationScopeConfig(space.ID, prefix) + fmt.Sprintf(`
resource "octopusdeploy_ssh_key_account" "account" {
  name                              = "%s"
  description                       = "SSH key account migration test"
  space_id                          = "%s"
  username                          = "migration-user"
  private_key_file                  = "private-key"
  private_key_passphrase            = "passphrase"
  environments                      = [octopusdeploy_environment.env1.id, octopusdeploy_environment.env2.id]
  tenanted_deployment_participation = "TenantedOrUntenanted"
  tenants                           = [octopusdeploy_tenant.tenant.id]
  tenant_tags                       = ["${octopusdeploy_tag_set.tag_set.name}/${octopusdeploy_tag.tag.name}"]
}`, name, space.ID)
	})
}

func TestSSHKeyAccountResource_UpgradeFromSDK_ToPluginFramework_Minimal(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	testAccountMigration(t, "octopusdeploy_ssh_key_account", func(name string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_ssh_key_account" "account" {
  name             = "%s"
  username         = "migration-user"
  private_key_file = "private-key"
}`, name)
	})
}

func TestSSHKeyAccountResource_UpgradeFromSDK_ToPluginFramework_ZeroValues(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	testAccountMigration(t, "octopusdeploy_ssh_key_account", func(name string) string {
		return providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_ssh_key_account" "account" {
  name                   = "%s"
  username               = "migration-user"
  private_key_file       = "private-key"
  private_key_passphrase = ""
  description            = ""
  environments           = []
  tenants                = []
  tenant_tags            = []
}`, name)
	})
}

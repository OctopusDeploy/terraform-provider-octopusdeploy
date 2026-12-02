package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestSSHKeyAccountResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := sshKeyAccountMigrationConfig(space.ID, name)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccountsDestroyed("octopusdeploy_ssh_key_account"),
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func TestSSHKeyAccountResource_UpgradeFromSDK_ToPluginFramework_Minimal(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_ssh_key_account" "account" {
  name             = "%s"
  username         = "migration-user"
  private_key_file = "private-key"
}`, name)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccountsDestroyed("octopusdeploy_ssh_key_account"),
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func sshKeyAccountMigrationConfig(spaceID string, name string) string {
	return accountMigrationScopeConfig(spaceID, name) + fmt.Sprintf(`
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
}`, name, spaceID)
}

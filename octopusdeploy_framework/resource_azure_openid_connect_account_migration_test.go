package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// Release 1.22.1 never sent azure_environment or audience to the API, so azure_environment is left out and audience
// is the server's default; anything else gives that release a diff on every plan.
func TestAzureOpenIDConnectAccountResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := accountMigrationScopeConfig(space.ID, name) + fmt.Sprintf(`
resource "octopusdeploy_azure_openid_connect" "account" {
  name                              = "%s"
  description                       = "Azure OpenID Connect account migration test"
  space_id                          = "%s"
  application_id                    = "%s"
  tenant_id                         = "%s"
  subscription_id                   = "%s"
  audience                          = "api://AzureADTokenExchange"
  authentication_endpoint           = "https://login.microsoftonline.com/"
  resource_manager_endpoint         = "https://management.azure.com/"
  execution_subject_keys            = ["space", "project"]
  health_subject_keys               = ["target"]
  account_test_subject_keys         = ["type"]
  environments                      = [octopusdeploy_environment.env1.id, octopusdeploy_environment.env2.id]
  tenanted_deployment_participation = "TenantedOrUntenanted"
  tenants                           = [octopusdeploy_tenant.tenant.id]
  tenant_tags                       = ["${octopusdeploy_tag_set.tag_set.name}/${octopusdeploy_tag.tag.name}"]
}`, name, space.ID, uuid.New(), uuid.New(), uuid.New())

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccountsDestroyed("octopusdeploy_azure_openid_connect"),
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

// audience is set to the server's default: the server returns it when none is sent, so leaving it out gives a diff
// on every plan.
func TestAzureOpenIDConnectAccountResource_UpgradeFromSDK_ToPluginFramework_Minimal(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_azure_openid_connect" "account" {
  name            = "%s"
  application_id  = "%s"
  tenant_id       = "%s"
  subscription_id = "%s"
  audience        = "api://AzureADTokenExchange"
}`, name, uuid.New(), uuid.New(), uuid.New())

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccountsDestroyed("octopusdeploy_azure_openid_connect"),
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

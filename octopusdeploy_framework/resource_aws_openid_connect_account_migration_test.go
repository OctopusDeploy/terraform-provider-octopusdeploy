package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// Release 1.22.1 panics on create and read of this resource because it set the API's string session_duration on an
// int attribute (fixed on this branch), so it cannot apply the first step.
const awsOpenIDConnectAccountMigrationSkipReason = "release 1.22.1 panics on create and read of octopusdeploy_aws_openid_connect_account (session_duration string set on an int attribute)"

func TestAwsOpenIDConnectAccountResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	t.Skip(awsOpenIDConnectAccountMigrationSkipReason)
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := accountMigrationScopeConfig(space.ID, name) + fmt.Sprintf(`
resource "octopusdeploy_aws_openid_connect_account" "account" {
  name                              = "%s"
  description                       = "AWS OIDC account migration test"
  space_id                          = "%s"
  role_arn                          = "arn:aws:iam::123456789012:role/migration-test"
  region                            = "ap-southeast-2"
  session_duration                  = 7200
  execution_subject_keys            = ["space", "project"]
  health_subject_keys               = ["target"]
  account_test_subject_keys         = ["type"]
  custom_claims = {
    claim1 = "value1"
  }
  environments                      = [octopusdeploy_environment.env1.id, octopusdeploy_environment.env2.id]
  tenanted_deployment_participation = "TenantedOrUntenanted"
  tenants                           = [octopusdeploy_tenant.tenant.id]
  tenant_tags                       = ["${octopusdeploy_tag_set.tag_set.name}/${octopusdeploy_tag.tag.name}"]
}`, name, space.ID)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccountsDestroyed("octopusdeploy_aws_openid_connect_account"),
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

func TestAwsOpenIDConnectAccountResource_UpgradeFromSDK_ToPluginFramework_Minimal(t *testing.T) {
	t.Skip(awsOpenIDConnectAccountMigrationSkipReason)
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := providerSpaceConfig(space.ID) + fmt.Sprintf(`
resource "octopusdeploy_aws_openid_connect_account" "account" {
  name     = "%s"
  role_arn = "arn:aws:iam::123456789012:role/migration-test"
}`, name)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccountsDestroyed("octopusdeploy_aws_openid_connect_account"),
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

package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/accounts"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// accountMigrationScopeConfig declares the environments, tenant and tenant tag that the account migration tests
// scope their accounts to: octopusdeploy_environment.env1/env2, octopusdeploy_tenant.tenant and the tenant tag
// "<tag set name>/tag".
func accountMigrationScopeConfig(spaceID string, prefix string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
resource "octopusdeploy_environment" "env1" {
  name     = "%[1]s-env1"
  space_id = "%[2]s"
}

resource "octopusdeploy_environment" "env2" {
  name     = "%[1]s-env2"
  space_id = "%[2]s"
}

resource "octopusdeploy_tenant" "tenant" {
  name     = "%[1]s-tenant"
  space_id = "%[2]s"
}

resource "octopusdeploy_tag_set" "tag_set" {
  name       = "%[1]s-tags"
  space_id   = "%[2]s"
  sort_order = 1
}

resource "octopusdeploy_tag" "tag" {
  name       = "tag"
  color      = "#333333"
  sort_order = 1
  tag_set_id = octopusdeploy_tag_set.tag_set.id
}
`, prefix, spaceID)
}

// testAccountMigration applies config with release 1.22.1 and expects an empty plan with this build. It then checks
// rollback: this build renames the account so it writes the state, and 1.22.1 must see no change on that config.
// Last, this build must see no change on the state 1.22.1 wrote.
func testAccountMigration(t *testing.T, resourceType string, config func(accountName string) string) {
	runAccountMigration(t, resourceType, config, func() {}, func() {}, nil)
}

// testAccountMigrationWithoutTFAcc runs testAccountMigration with TF_ACC unset for the 1.22.1 steps. With TF_ACC set,
// the SDK panics when d.Set fails; customers never set it, so for them the failed d.Set is ignored.
// rollbackPlanChecks, when given, replace the empty plan check of the rollback step; a further 1.22.1 step then
// expects an empty plan.
func testAccountMigrationWithoutTFAcc(t *testing.T, resourceType string, config func(accountName string) string, rollbackPlanChecks ...plancheck.PlanCheck) {
	runAccountMigration(t, resourceType, config,
		func() { t.Setenv("TF_ACC", "") },
		func() { t.Setenv("TF_ACC", "1") },
		rollbackPlanChecks,
	)
}

func runAccountMigration(t *testing.T, resourceType string, config func(accountName string) string, releasedPreConfig func(), frameworkPreConfig func(), rollbackPlanChecks []plancheck.PlanCheck) {
	// Register this build under the released provider's address, so 1.22.1 can read the state it writes.
	t.Setenv("TF_ACC_PROVIDER_NAMESPACE", "octopusdeploy")

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	renamed := name + "-renamed"
	expectEmptyPlan := resource.ConfigPlanChecks{
		PreApply: []plancheck.PlanCheck{
			plancheck.ExpectEmptyPlan(),
		},
	}

	steps := []resource.TestStep{
		{
			PreConfig:         releasedPreConfig,
			ExternalProviders: releasedProvider("1.22.1"),
			Config:            config(name),
		},
		{
			PreConfig:                frameworkPreConfig,
			ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
			Config:                   config(name),
			ConfigPlanChecks:         expectEmptyPlan,
		},
		{
			PreConfig:                frameworkPreConfig,
			ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
			Config:                   config(renamed),
		},
		{
			PreConfig:         releasedPreConfig,
			ExternalProviders: releasedProvider("1.22.1"),
			Config:            config(renamed),
			ConfigPlanChecks:  expectEmptyPlan,
		},
	}

	if len(rollbackPlanChecks) > 0 {
		steps[3].ConfigPlanChecks = resource.ConfigPlanChecks{PreApply: rollbackPlanChecks}
		steps = append(steps, resource.TestStep{
			PreConfig:         releasedPreConfig,
			ExternalProviders: releasedProvider("1.22.1"),
			Config:            config(renamed),
			ConfigPlanChecks:  expectEmptyPlan,
		})
	}

	// Upgrade again after 1.22.1 wrote the state.
	steps = append(steps, resource.TestStep{
		PreConfig:                frameworkPreConfig,
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Config:                   config(renamed),
		ConfigPlanChecks:         expectEmptyPlan,
	})

	resource.Test(t, resource.TestCase{
		CheckDestroy: testAccountsDestroyed(resourceType),
		Steps:        steps,
	})
}

// testAccountsDestroyed checks that no account of the given resource type is left in its space.
func testAccountsDestroyed(resourceType string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != resourceType {
				continue
			}

			if account, err := accounts.GetByID(octoClient, rs.Primary.Attributes["space_id"], rs.Primary.ID); err == nil && account != nil {
				return fmt.Errorf("account (%s) still exists", rs.Primary.ID)
			}
		}

		return nil
	}
}

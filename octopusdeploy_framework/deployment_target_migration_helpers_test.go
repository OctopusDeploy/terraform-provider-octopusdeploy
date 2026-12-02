package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Helpers for the deployment target migration tests.
//
// The tests do not configure the endpoint block. Release 1.22.1 always filled it in from the API, the Framework keeps
// it only as configured, and Read empties it in state the SDK wrote, so a configuration that sets it plans a one-time
// update.

// testDeploymentTargetMigration manages one target of resourceType, named "target", that sets attributes, next to the
// resources dependencies returns for a random name. It applies the configuration with release 1.22.1 and expects this
// build to plan no change. It then renames the target with this build, so the Framework writes the state, and expects
// 1.22.1 to plan no change for it, which is what a rollback sees. That 1.22.1 apply saves its refreshed state, and this
// build is expected to plan no change for it either, which is what upgrading again sees.
func testDeploymentTargetMigration(t *testing.T, resourceType string, dependencies func(name string) string, attributes string) {
	t.Helper()
	testDeploymentTargetMigrationSteps(t, resourceType, dependencies, attributes, true)
}

// testDeploymentTargetMigrationSteps is testDeploymentTargetMigration, where upgradeAgain says whether to check the
// final upgrade again.
func testDeploymentTargetMigrationSteps(t *testing.T, resourceType string, dependencies func(name string) string, attributes string, upgradeAgain bool) {
	t.Helper()
	useRegistryProviders(t)
	// This build runs under the released provider's source address, so the state it writes names the provider 1.22.1
	// is installed under, and the rollback step can read it.
	t.Setenv("TF_ACC_PROVIDER_NAMESPACE", "octopusdeploy")

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := func(targetName string) string {
		return dependencies(name) + fmt.Sprintf(`
		resource %q "target" {
			name = %q
			%s
		}`, resourceType, targetName, attributes)
	}
	thisBuild := func(targetName string) string {
		return `
		terraform {
			required_providers {
				octopusdeploy = {
					source = "octopusdeploy/octopusdeploy"
				}
			}
		}` + config(targetName)
	}
	emptyPlan := resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}

	steps := []resource.TestStep{
		{
			ExternalProviders: releasedProvider("1.22.1"),
			Config:            config("target " + name),
		},
		{
			ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
			Config:                   thisBuild("target " + name),
			ConfigPlanChecks:         emptyPlan,
		},
		{
			ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
			Config:                   thisBuild("renamed " + name),
		},
		{
			ExternalProviders: releasedProvider("1.22.1"),
			Config:            config("renamed " + name),
			ConfigPlanChecks:  emptyPlan,
		},
	}
	if upgradeAgain {
		// Only the target is checked: the dependencies (accounts) are not part of this group.
		steps = append(steps, resource.TestStep{
			ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
			Config:                   thisBuild("renamed " + name),
			ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
				plancheck.ExpectResourceAction(resourceType+".target", plancheck.ResourceActionNoop),
			}},
		})
	}

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { TestAccPreCheck(t) },
		CheckDestroy: testAccDeploymentTargetsDestroyed(resourceType),
		Steps:        steps,
	})
}

// deploymentTargetMigrationDependencies returns an environment, a tenant and a tenant tag, referenced by
// deploymentTargetMigrationSharedAttributes.
func deploymentTargetMigrationDependencies(name string) string {
	return fmt.Sprintf(`
		resource "octopusdeploy_environment" "target" {
			name = "environment %[1]s"
		}

		resource "octopusdeploy_tenant" "target" {
			name = "tenant %[1]s"
		}

		resource "octopusdeploy_tag_set" "target" {
			name = "tag set %[1]s"
		}

		resource "octopusdeploy_tag" "target" {
			name       = "tag"
			color      = "#ff0000"
			tag_set_id = octopusdeploy_tag_set.target.id
		}
	`, name)
}

// deploymentTargetMigrationSharedAttributes sets the shared deployment target attributes a customer configures. Roles
// are sorted because the server sorts them, which 1.22.1 shows as a change on every plan.
const deploymentTargetMigrationSharedAttributes = `
			environments                      = [octopusdeploy_environment.target.id]
			roles                             = ["migration-role-a", "migration-role-b"]
			is_disabled                       = true
			machine_policy_id                 = "MachinePolicies-1"
			tenanted_deployment_participation = "TenantedOrUntenanted"
			tenants                           = [octopusdeploy_tenant.target.id]
			tenant_tags                       = [octopusdeploy_tag.target.canonical_tag_name]
`

// deploymentTargetMigrationZeroAttributes sets the shared deployment target attributes a customer may set to zero
// values.
const deploymentTargetMigrationZeroAttributes = `
			environments = [octopusdeploy_environment.target.id]
			roles        = ["migration-role"]
			is_disabled  = false
			tenants      = []
			tenant_tags  = []
`

// deploymentTargetsMissingFilters returns filters for a deployment target data source that match nothing. Release
// 1.22.1 panics in these data sources whenever a target is found, so their migration tests can only compare an empty
// result, which they feed into a terraform_data resource.
func deploymentTargetsMissingFilters(name string) string {
	return fmt.Sprintf(`
			deployment_id   = "Deployments-0"
			health_statuses = ["Healthy", "Unknown"]
			ids             = ["Machines-0"]
			is_disabled     = false
			name            = "missing %[1]s"
			partial_name    = "missing %[1]s"
			roles           = ["missing-role"]
			shell_names     = ["PowerShell"]
			skip            = 0
			take            = 10
			tenant_tags     = ["missing/tag"]
			thumbprint      = "missing"
	`, name)
}

// testAccDeploymentTargetsDestroyed checks that no deployment target of the given resource type is left.
func testAccDeploymentTargetsDestroyed(resourceType string) func(*terraform.State) error {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != resourceType {
				continue
			}
			if target, err := machines.GetByID(octoClient, rs.Primary.Attributes["space_id"], rs.Primary.ID); err == nil {
				return fmt.Errorf("deployment target (%s) still exists", target.GetID())
			}
		}
		return nil
	}
}

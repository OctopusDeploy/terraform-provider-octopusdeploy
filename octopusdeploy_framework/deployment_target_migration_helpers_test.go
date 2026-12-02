package octopusdeploy_framework

import (
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Helpers for the deployment target migration tests.
//
// The tests do not configure the endpoint block. Release 1.22.1 always filled it in from the API, the Framework keeps
// it only as configured, and the state upgrade empties it, so a configuration that sets it plans a one-time update.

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

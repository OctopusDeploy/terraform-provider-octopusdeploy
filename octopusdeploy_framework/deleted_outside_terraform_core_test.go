package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Projects, environments, lifecycles, channels and tenants deleted outside Terraform.

func deletedOutsideName() string {
	return acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
}

func deletedOutsideProjectConfig(space *TestSpace) string {
	return space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_project" "test" {
  name             = "%s"
  lifecycle_id     = "%s"
  project_group_id = "%s"
}
`, deletedOutsideName(), space.LifecycleID, space.ProjectGroupID)
}

func deletedOutsideTenantProjectConfig(space *TestSpace) string {
	return deletedOutsideProjectConfig(space) + fmt.Sprintf(`
resource "octopusdeploy_environment" "test" {
  name = "%s"
}

resource "octopusdeploy_tenant" "test" {
  name = "%s"
}

resource "octopusdeploy_tenant_project" "test" {
  tenant_id       = octopusdeploy_tenant.test.id
  project_id      = octopusdeploy_project.test.id
  environment_ids = [octopusdeploy_environment.test.id]
}
`, deletedOutsideName(), deletedOutsideName())
}

func TestAccDeletedOutsideTerraformEnvironment(t *testing.T) {
	space := NewTestSpace(t)
	config := space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_environment" "test" {
  name = "%s"
}
`, deletedOutsideName())
	testDeletedOutsideTerraform(t, config, "octopusdeploy_environment.test", deleteFromSpace(space.ID, "octopusdeploy_environment.test", "environments"))
}

func TestAccDeletedOutsideTerraformProjectGroup(t *testing.T) {
	space := NewTestSpace(t)
	config := space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_project_group" "test" {
  name = "%s"
}
`, deletedOutsideName())
	testDeletedOutsideTerraform(t, config, "octopusdeploy_project_group.test", deleteFromSpace(space.ID, "octopusdeploy_project_group.test", "projectgroups"))
}

func TestAccDeletedOutsideTerraformLifecycle(t *testing.T) {
	space := NewTestSpace(t)
	config := space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_lifecycle" "test" {
  name = "%s"
}
`, deletedOutsideName())
	testDeletedOutsideTerraform(t, config, "octopusdeploy_lifecycle.test", deleteFromSpace(space.ID, "octopusdeploy_lifecycle.test", "lifecycles"))
}

func TestAccDeletedOutsideTerraformProject(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideProjectConfig(space), "octopusdeploy_project.test", deleteFromSpace(space.ID, "octopusdeploy_project.test", "projects"))
}

func channelDeletedOutsideConfig(space *TestSpace) string {
	return deletedOutsideProjectConfig(space) + fmt.Sprintf(`
resource "octopusdeploy_channel" "test" {
  name       = "%s"
  project_id = octopusdeploy_project.test.id
}
`, deletedOutsideName())
}

func TestAccDeletedOutsideTerraformChannel(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, channelDeletedOutsideConfig(space), "octopusdeploy_channel.test", deleteFromSpace(space.ID, "octopusdeploy_channel.test", "channels"))
}

func TestAccDeletedOutsideTerraformChannelProjectDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, channelDeletedOutsideConfig(space), "octopusdeploy_channel.test", deleteFromSpace(space.ID, "octopusdeploy_project.test", "projects"))
}

func TestAccDeletedOutsideTerraformTenant(t *testing.T) {
	space := NewTestSpace(t)
	config := space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_tenant" "test" {
  name = "%s"
}
`, deletedOutsideName())
	testDeletedOutsideTerraform(t, config, "octopusdeploy_tenant.test", deleteFromSpace(space.ID, "octopusdeploy_tenant.test", "tenants"))
}

func TestAccDeletedOutsideTerraformTenantProjectTenantDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideTenantProjectConfig(space), "octopusdeploy_tenant_project.test", deleteFromSpace(space.ID, "octopusdeploy_tenant.test", "tenants"))
}

func TestAccDeletedOutsideTerraformTenantProjectProjectDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideTenantProjectConfig(space), "octopusdeploy_tenant_project.test", deleteFromSpace(space.ID, "octopusdeploy_project.test", "projects"))
}

// tenantVariablesDeletedOutsideConfig connects a tenant to a project that has a project template and includes a
// library variable set with a template, and sets both tenant variables.
func tenantVariablesDeletedOutsideConfig(space *TestSpace) string {
	return space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_environment" "test" {
  name = "%[1]s"
}

resource "octopusdeploy_library_variable_set" "test" {
  name = "%[2]s"
  template {
    name             = "Common"
    label            = "Common"
    display_settings = { "Octopus.ControlType" = "SingleLineText" }
  }
}

resource "octopusdeploy_project" "test" {
  name                           = "%[3]s"
  lifecycle_id                   = "%[4]s"
  project_group_id               = "%[5]s"
  included_library_variable_sets = [octopusdeploy_library_variable_set.test.id]
  template {
    name             = "Project"
    label            = "Project"
    display_settings = { "Octopus.ControlType" = "SingleLineText" }
  }
}

resource "octopusdeploy_tenant" "test" {
  name = "%[6]s"
}

resource "octopusdeploy_tenant_project" "test" {
  tenant_id       = octopusdeploy_tenant.test.id
  project_id      = octopusdeploy_project.test.id
  environment_ids = [octopusdeploy_environment.test.id]
}

resource "octopusdeploy_tenant_common_variable" "test" {
  library_variable_set_id = octopusdeploy_library_variable_set.test.id
  template_id             = octopusdeploy_library_variable_set.test.template[0].id
  tenant_id               = octopusdeploy_tenant.test.id
  value                   = "common"
  depends_on              = [octopusdeploy_tenant_project.test]
}

resource "octopusdeploy_tenant_project_variable" "test" {
  tenant_id      = octopusdeploy_tenant.test.id
  project_id     = octopusdeploy_project.test.id
  template_id    = octopusdeploy_project.test.template[0].id
  environment_id = octopusdeploy_environment.test.id
  value          = "project"
  depends_on     = [octopusdeploy_tenant_project.test]
}
`, deletedOutsideName(), deletedOutsideName(), deletedOutsideName(), space.LifecycleID, space.ProjectGroupID, deletedOutsideName())
}

func TestAccDeletedOutsideTerraformTenantCommonVariableTenantDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, tenantVariablesDeletedOutsideConfig(space), "octopusdeploy_tenant_common_variable.test", deleteFromSpace(space.ID, "octopusdeploy_tenant.test", "tenants"))
}

func TestAccDeletedOutsideTerraformTenantProjectVariableTenantDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, tenantVariablesDeletedOutsideConfig(space), "octopusdeploy_tenant_project_variable.test", deleteFromSpace(space.ID, "octopusdeploy_tenant.test", "tenants"))
}

func TestAccDeletedOutsideTerraformTenantProjectVariableProjectDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, tenantVariablesDeletedOutsideConfig(space), "octopusdeploy_tenant_project_variable.test", deleteFromSpace(space.ID, "octopusdeploy_project.test", "projects"))
}

func TestAccDeletedOutsideTerraformVariableLibraryVariableSetDeleted(t *testing.T) {
	space := NewTestSpace(t)
	config := space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_library_variable_set" "test" {
  name = "%s"
}

resource "octopusdeploy_variable" "test" {
  owner_id = octopusdeploy_library_variable_set.test.id
  name     = "%s"
  type     = "String"
  value    = "value"
}
`, deletedOutsideName(), deletedOutsideName())
	testDeletedOutsideTerraform(t, config, "octopusdeploy_variable.test", deleteFromSpace(space.ID, "octopusdeploy_library_variable_set.test", "libraryvariablesets"))
}

func TestAccDeletedOutsideTerraformTenantProject(t *testing.T) {
	space := NewTestSpace(t)
	disconnect := func(s *terraform.State) error {
		tenant, err := stateAttributes(s, "octopusdeploy_tenant.test")
		if err != nil {
			return err
		}
		return updateAPIJSON(fmt.Sprintf("/api/%s/tenants/%s", space.ID, tenant["id"]), func(body map[string]any) {
			body["ProjectEnvironments"] = map[string]any{}
		})
	}
	testDeletedOutsideTerraform(t, deletedOutsideTenantProjectConfig(space), "octopusdeploy_tenant_project.test", disconnect)
}

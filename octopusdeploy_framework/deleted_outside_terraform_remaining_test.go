package octopusdeploy_framework

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Deleted outside Terraform cases for deployment freezes, Git triggers, Kubernetes monitors and automatic release
// creation. Tag cases are in resource_tag_deleted_test.go.

func deletedOutsideFreezeConfig(space *TestSpace) string {
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	start := time.Now().UTC().AddDate(1, 0, 0).Truncate(time.Hour)
	return space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_environment" "test" {
  name = "environment %[1]s"
}

resource "octopusdeploy_project" "test" {
  name             = "project %[1]s"
  lifecycle_id     = "%[2]s"
  project_group_id = "%[3]s"
}

resource "octopusdeploy_tenant" "test" {
  name = "tenant %[1]s"
}

resource "octopusdeploy_tenant_project" "test" {
  tenant_id       = octopusdeploy_tenant.test.id
  project_id      = octopusdeploy_project.test.id
  environment_ids = [octopusdeploy_environment.test.id]
}

resource "octopusdeploy_deployment_freeze" "test" {
  name  = "freeze %[1]s"
  start = "%[4]s"
  end   = "%[5]s"
}

resource "octopusdeploy_deployment_freeze_project" "test" {
  deploymentfreeze_id = octopusdeploy_deployment_freeze.test.id
  project_id          = octopusdeploy_project.test.id
  environment_ids     = [octopusdeploy_environment.test.id]
}

resource "octopusdeploy_deployment_freeze_tenant" "test" {
  deploymentfreeze_id = octopusdeploy_deployment_freeze.test.id
  tenant_id           = octopusdeploy_tenant.test.id
  project_id          = octopusdeploy_project.test.id
  environment_id      = octopusdeploy_environment.test.id
  depends_on          = [octopusdeploy_tenant_project.test]
}
`, name, space.LifecycleID, space.ProjectGroupID, start.Format(time.RFC3339), start.Add(2*time.Hour).Format(time.RFC3339))
}

// updateFreeze changes the deployment freeze at address through the API, as editing its scope in the UI does.
func updateFreeze(change func(map[string]any)) func(*terraform.State) error {
	return func(s *terraform.State) error {
		freeze, err := stateAttributes(s, "octopusdeploy_deployment_freeze.test")
		if err != nil {
			return err
		}
		return updateAPIJSON("/api/deploymentfreezes/"+freeze["id"], change)
	}
}

func TestAccDeletedOutsideTerraformDeploymentFreeze(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideFreezeConfig(space), "octopusdeploy_deployment_freeze.test", deleteGlobal("octopusdeploy_deployment_freeze.test", "deploymentfreezes"))
}

func TestAccDeletedOutsideTerraformDeploymentFreezeProject(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideFreezeConfig(space), "octopusdeploy_deployment_freeze_project.test", updateFreeze(func(body map[string]any) {
		body["ProjectEnvironmentScope"] = map[string]any{}
	}))
}

func TestAccDeletedOutsideTerraformDeploymentFreezeProjectFreezeDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideFreezeConfig(space), "octopusdeploy_deployment_freeze_project.test", deleteGlobal("octopusdeploy_deployment_freeze.test", "deploymentfreezes"))
}

func TestAccDeletedOutsideTerraformDeploymentFreezeTenant(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideFreezeConfig(space), "octopusdeploy_deployment_freeze_tenant.test", updateFreeze(func(body map[string]any) {
		body["TenantProjectEnvironmentScope"] = []any{}
	}))
}

func TestAccDeletedOutsideTerraformDeploymentFreezeTenantFreezeDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideFreezeConfig(space), "octopusdeploy_deployment_freeze_tenant.test", deleteGlobal("octopusdeploy_deployment_freeze.test", "deploymentfreezes"))
}

func deletedOutsideProjectFreezeConfig(space *TestSpace) string {
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	start := time.Now().UTC().AddDate(1, 0, 0).Truncate(time.Hour)
	return space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_environment" "test" {
  name = "environment %[1]s"
}

resource "octopusdeploy_project" "test" {
  name             = "project %[1]s"
  lifecycle_id     = "%[2]s"
  project_group_id = "%[3]s"
}

resource "octopusdeploy_project_deployment_freeze" "test" {
  owner_id        = octopusdeploy_project.test.id
  name            = "freeze %[1]s"
  start           = "%[4]s"
  end             = "%[5]s"
  environment_ids = [octopusdeploy_environment.test.id]
}
`, name, space.LifecycleID, space.ProjectGroupID, start.Format(time.RFC3339), start.Add(2*time.Hour).Format(time.RFC3339))
}

func TestAccDeletedOutsideTerraformProjectDeploymentFreeze(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideProjectFreezeConfig(space), "octopusdeploy_project_deployment_freeze.test", deleteGlobal("octopusdeploy_project_deployment_freeze.test", "deploymentfreezes"))
}

func TestAccDeletedOutsideTerraformProjectDeploymentFreezeProjectDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideProjectFreezeConfig(space), "octopusdeploy_project_deployment_freeze.test", deleteFromSpace(space.ID, "octopusdeploy_project.test", "projects"))
}

func deletedOutsideGitTriggerConfig(space *TestSpace) string {
	return testAccGitTriggerConfig(space, "test", gitTriggerTestConfig{name: "trigger " + acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)})
}

func TestAccDeletedOutsideTerraformGitTrigger(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideGitTriggerConfig(space), "octopusdeploy_git_trigger.test", deleteFromSpace(space.ID, "octopusdeploy_git_trigger.test", "projecttriggers"))
}

func TestAccDeletedOutsideTerraformGitTriggerProjectDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideGitTriggerConfig(space), "octopusdeploy_git_trigger.test", deleteFromSpace(space.ID, "octopusdeploy_project.test", "projects"))
}

func TestAccDeletedOutsideTerraformKubernetesMonitor(t *testing.T) {
	space := NewTestSpace(t)
	localName := "test" + acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)
	address := "octopusdeploy_kubernetes_monitor." + localName
	config := testAccKubernetesMonitorConfig(space, localName, uuid.NewString(), "")
	testDeletedOutsideTerraform(t, config, address, deleteFromSpace(space.ID, address, "observability/kubernetes-monitors"))
}

func TestAccDeletedOutsideTerraformKubernetesMonitorTargetDeleted(t *testing.T) {
	space := NewTestSpace(t)
	localName := "test" + acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)
	config := testAccKubernetesMonitorConfig(space, localName, uuid.NewString(), "")
	testDeletedOutsideTerraform(t, config, "octopusdeploy_kubernetes_monitor."+localName, deleteFromSpace(space.ID, "octopusdeploy_kubernetes_agent_deployment_target."+localName, "machines"))
}

// Removing automatic release creation from the project is how it is deleted outside Terraform; the server will not
// delete a project that uses it.
func TestAccDeletedOutsideTerraformProjectAutoCreateRelease(t *testing.T) {
	space := NewTestSpace(t)
	config := testAccProjectAutoCreateReleaseConfig(space, "test", "first", "AppOne", false)
	removeAutomaticReleaseCreation := func(s *terraform.State) error {
		project, err := stateAttributes(s, "octopusdeploy_project.test")
		if err != nil {
			return err
		}
		return updateAPIJSON(fmt.Sprintf("/api/%s/projects/%s", space.ID, project["id"]), func(body map[string]any) {
			body["AutoCreateRelease"] = false
			body["ReleaseCreationStrategy"] = map[string]any{}
		})
	}
	testDeletedOutsideTerraform(t, config, "octopusdeploy_project_auto_create_release.test", removeAutomaticReleaseCreation)
}

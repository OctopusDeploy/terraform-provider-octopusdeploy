package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Spaces, users, service account identities, scoped user roles and community step templates deleted outside
// Terraform.

func TestAccDeletedOutsideTerraformSpace(t *testing.T) {
	config := fmt.Sprintf(`
resource "octopusdeploy_space" "test" {
  name                  = "TF-%s"
  is_task_queue_stopped = true
  space_managers_teams  = ["teams-managers"]
  lifecycle {
    ignore_changes = [space_managers_teams]
  }
}
`, deletedOutsideName())
	testDeletedOutsideTerraform(t, config, "octopusdeploy_space.test", deleteGlobal("octopusdeploy_space.test", "spaces"))
}

func deletedOutsideServiceAccountConfig() string {
	name := deletedOutsideName()
	return fmt.Sprintf(`
resource "octopusdeploy_user" "test" {
  display_name = "%[1]s"
  username     = "%[1]s"
  is_service   = true
}

resource "octopusdeploy_service_account_oidc_identity" "test" {
  name               = "%[1]s"
  service_account_id = octopusdeploy_user.test.id
  issuer             = "https://token.example.com"
  subject            = "subject"
}
`, name)
}

func TestAccDeletedOutsideTerraformUser(t *testing.T) {
	testDeletedOutsideTerraform(t, deletedOutsideServiceAccountConfig(), "octopusdeploy_user.test", deleteGlobal("octopusdeploy_user.test", "users"))
}

func TestAccDeletedOutsideTerraformServiceAccountOIDCIdentity(t *testing.T) {
	testDeletedOutsideTerraform(t, deletedOutsideServiceAccountConfig(), "octopusdeploy_service_account_oidc_identity.test", func(s *terraform.State) error {
		identity, err := stateAttributes(s, "octopusdeploy_service_account_oidc_identity.test")
		if err != nil {
			return err
		}
		return deleteAPIPath(fmt.Sprintf("/api/serviceaccounts/%s/oidcidentities/%s/v1", identity["service_account_id"], identity["id"]))
	})
}

func TestAccDeletedOutsideTerraformServiceAccountOIDCIdentityUserDeleted(t *testing.T) {
	testDeletedOutsideTerraform(t, deletedOutsideServiceAccountConfig(), "octopusdeploy_service_account_oidc_identity.test", deleteGlobal("octopusdeploy_user.test", "users"))
}

func deletedOutsideScopedUserRoleConfig(space *TestSpace) string {
	return space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_team" "test" {
  name     = "%[1]s"
  space_id = "%[3]s"
}

resource "octopusdeploy_user_role" "test" {
  name                      = "%[2]s"
  granted_space_permissions = ["EnvironmentView"]
}

resource "octopusdeploy_scoped_user_role" "test" {
  space_id     = "%[3]s"
  team_id      = octopusdeploy_team.test.id
  user_role_id = octopusdeploy_user_role.test.id
}
`, deletedOutsideName(), deletedOutsideName(), space.ID)
}

func TestAccDeletedOutsideTerraformScopedUserRole(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideScopedUserRoleConfig(space), "octopusdeploy_scoped_user_role.test", deleteFromSpace(space.ID, "octopusdeploy_scoped_user_role.test", "scopeduserroles"))
}

func TestAccDeletedOutsideTerraformScopedUserRoleTeamDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideScopedUserRoleConfig(space), "octopusdeploy_scoped_user_role.test", deleteFromSpace(space.ID, "octopusdeploy_team.test", "teams"))
}

func TestAccDeletedOutsideTerraformCommunityStepTemplate(t *testing.T) {
	space := NewTestSpace(t)
	config := space.ProviderConfig() + `
data "octopusdeploy_community_step_template" "test" {
  website = "https://library.octopus.com/step-templates/04a74a00-967d-496a-a966-1acd17fededf"
}

resource "octopusdeploy_community_step_template" "test" {
  community_action_template_id = data.octopusdeploy_community_step_template.test.steps[0].id
}
`
	testDeletedOutsideTerraform(t, config, "octopusdeploy_community_step_template.test", deleteFromSpace(space.ID, "octopusdeploy_community_step_template.test", "actiontemplates"))
}

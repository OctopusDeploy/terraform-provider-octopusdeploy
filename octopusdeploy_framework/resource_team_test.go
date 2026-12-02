package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccOctopusDeployTeamBasic(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_team." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccTeamCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccTeamExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "description", description),
					resource.TestCheckResourceAttrSet(prefix, "id"),
					resource.TestCheckResourceAttrSet(prefix, "space_id"),
				),
				Config: testAccTeamBasic(localName, name, description, space.ID),
			},
		},
	})
}

func TestAccOctopusDeployTeamUpdate(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_team." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	newDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccTeamCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccTeamExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "description", description),
				),
				Config: testAccTeamBasic(localName, name, description, space.ID),
			},
			{
				Check: resource.ComposeTestCheckFunc(
					testAccTeamExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "description", newDescription),
				),
				Config: testAccTeamBasic(localName, name, newDescription, space.ID),
			},
		},
	})
}

func TestAccOctopusDeployTeamWithUserRoleBlocks(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	userRoleName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_team." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccTeamCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccTeamExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "description", description),
					resource.TestCheckResourceAttr(prefix, "user_role.#", "1"),
				),
				Config: testAccTeamWithUserRole(localName, name, description, userRoleName, space.ID),
			},
		},
	})
}

func TestAccOctopusDeployTeamWithExternalSecurityGroupBlocks(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_team." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	externalGroupId := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	externalGroupName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccTeamCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccTeamExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "description", description),
					resource.TestCheckResourceAttr(prefix, "external_security_group.#", "1"),
				),
				Config: testAccTeamWithExternalSecurityGroup(localName, name, description, externalGroupId, externalGroupName),
			},
		},
	})
}

func TestAccOctopusDeployTeamImport(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	resourceName := "octopusdeploy_team." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccTeamCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccTeamBasic(localName, name, description, space.ID),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccTeamImportStateIdFunc(resourceName),
			},
		},
	})
}

func testAccTeamBasic(localName string, name string, description string, spaceID string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`resource "octopusdeploy_team" "%s" {
		name        = "%s"
		description = "%s"
		space_id    = "%s"
	}`, localName, name, description, spaceID)
}

func testAccTeamWithUserRole(localName string, name string, description string, userRoleName string, spaceID string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
	resource "octopusdeploy_user_role" "%s" {
		granted_space_permissions = ["AccountCreate"]
		name = "%s"
	}

	resource "octopusdeploy_team" "%s" {
		name        = "%s"
		description = "%s"
		space_id    = "%s"

		user_role {
			space_id     = "%s"
			user_role_id = octopusdeploy_user_role.%s.id
		}
	}`, userRoleName, userRoleName, localName, name, description, spaceID, spaceID, userRoleName)
}

func testAccTeamWithExternalSecurityGroup(localName string, name string, description string, externalGroupId string, externalGroupName string) string {
	return fmt.Sprintf(`resource "octopusdeploy_team" "%s" {
		name        = "%s"
		description = "%s"
		
		external_security_group {
			id           = "%s"
			display_name = "%s"
		}
	}`, localName, name, description, externalGroupId, externalGroupName)
}

func testAccTeamExists(prefix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		teamID := s.RootModule().Resources[prefix].Primary.ID
		if _, err := octoClient.Teams.GetByID(teamID); err != nil {
			return err
		}

		return nil
	}
}

func testAccTeamCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_team" {
			continue
		}

		if team, err := octoClient.Teams.GetByID(rs.Primary.ID); err == nil {
			return fmt.Errorf("team (%s) still exists", team.GetID())
		}
	}

	return nil
}

func TestAccOctopusDeployTeamScopedUserRoleNoConflict(t *testing.T) {
	teamName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	userRoleName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccTeamCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			// Create team without user_role blocks
			{
				Config: testAccTeamWithoutUserRolesConfig(teamName, space.ID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("octopusdeploy_team.test_team", "name", teamName),
					resource.TestCheckNoResourceAttr("octopusdeploy_team.test_team", "user_role.#"),
				),
			},
			// Add standalone scoped_user_role resource
			{
				Config: testAccTeamWithStandaloneScopedUserRoleConfig(teamName, userRoleName, space.ID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("octopusdeploy_team.test_team", "name", teamName),
					resource.TestCheckResourceAttrSet("octopusdeploy_scoped_user_role.test_role", "id"),
					resource.TestCheckResourceAttrSet("octopusdeploy_scoped_user_role.test_role", "team_id"),
				),
			},
			// Apply again with no changes - should have no diff (this is the critical test)
			{
				Config:             testAccTeamWithStandaloneScopedUserRoleConfig(teamName, userRoleName, space.ID),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false, // This should pass with the fix
			},
			// Apply a third time to ensure stability
			{
				Config:             testAccTeamWithStandaloneScopedUserRoleConfig(teamName, userRoleName, space.ID),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false, // This should also pass with the fix
			},
		},
	})
}

func testAccTeamWithoutUserRolesConfig(teamName, spaceID string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
resource "octopusdeploy_team" "test_team" {
	name        = "%s"
	description = "Test team without user roles"
	space_id    = "%s"
	# Explicitly no user_role blocks
}`, teamName, spaceID)
}

func testAccTeamWithStandaloneScopedUserRoleConfig(teamName, userRoleName, spaceID string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
resource "octopusdeploy_user_role" "test_user_role" {
	name = "%s"
	description = "Test user role"
	granted_space_permissions = ["EnvironmentView"]
}

resource "octopusdeploy_team" "test_team" {
	name        = "%s"
	description = "Test team without user roles"
	space_id    = "%s"
	# Explicitly no user_role blocks - standalone scoped_user_role should not conflict
}

resource "octopusdeploy_scoped_user_role" "test_role" {
	team_id      = octopusdeploy_team.test_team.id
	user_role_id = octopusdeploy_user_role.test_user_role.id
	space_id     = "%s"
}`, userRoleName, teamName, spaceID, spaceID)
}

// Regression test for #180: a team update must not delete a standalone scoped user role.
func TestAccOctopusDeployTeamUpdateKeepsStandaloneScopedUserRole(t *testing.T) {
	teamName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	userRoleName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccTeamCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccTeamWithStandaloneScopedUserRoleConfigDesc(teamName, userRoleName, space.ID, "before update"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("octopusdeploy_scoped_user_role.test_role", "id"),
				),
			},
			// Change the team description to force a team update; the standalone role must survive
			{
				Config: testAccTeamWithStandaloneScopedUserRoleConfigDesc(teamName, userRoleName, space.ID, "after update"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("octopusdeploy_team.test_team", "description", "after update"),
					resource.TestCheckResourceAttrSet("octopusdeploy_scoped_user_role.test_role", "id"),
				),
			},
			{
				Config:             testAccTeamWithStandaloneScopedUserRoleConfigDesc(teamName, userRoleName, space.ID, "after update"),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func testAccTeamWithStandaloneScopedUserRoleConfigDesc(teamName, userRoleName, spaceID, description string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
resource "octopusdeploy_user_role" "test_user_role" {
	name = "%s"
	description = "Test user role"
	granted_space_permissions = ["EnvironmentView"]
}

resource "octopusdeploy_team" "test_team" {
	name        = "%s"
	description = "%s"
	space_id    = "%s"
}

resource "octopusdeploy_scoped_user_role" "test_role" {
	team_id      = octopusdeploy_team.test_team.id
	user_role_id = octopusdeploy_user_role.test_user_role.id
	space_id     = "%s"
}`, userRoleName, teamName, description, spaceID, spaceID)
}

// Over-correction guard for #180: dropping an inline user_role on update must still delete that role
// server-side. The ownership narrowing must not stop removing roles the team resource genuinely owned.
// The scoped-user-role count is asserted against the server API rather than Terraform state, because the
// read path filters roles out of state and would otherwise hide a role that leaked server-side.
func TestAccOctopusDeployTeamUpdateRemovesDroppedInlineUserRole(t *testing.T) {
	teamName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccTeamCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccTeamWithInlineUserRoles(teamName, space.ID, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("octopusdeploy_team.test_team", "user_role.#", "2"),
					testAccCheckTeamScopedUserRoleCount("octopusdeploy_team.test_team", 2),
				),
			},
			// Drop one inline user_role; the previously-owned role must be removed server-side, leaving one.
			{
				Config: testAccTeamWithInlineUserRoles(teamName, space.ID, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("octopusdeploy_team.test_team", "user_role.#", "1"),
					testAccCheckTeamScopedUserRoleCount("octopusdeploy_team.test_team", 1),
				),
			},
			{
				Config:             testAccTeamWithInlineUserRoles(teamName, space.ID, false),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

// testAccCheckTeamScopedUserRoleCount asserts the number of scoped user roles attached to the team on the
// server, bypassing Terraform state so a role that leaked server-side cannot be masked by the read filter.
func testAccCheckTeamScopedUserRoleCount(resourceName string, expected int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("not found: %s", resourceName)
		}

		team, err := octoClient.Teams.GetByID(rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("error retrieving team %s: %w", rs.Primary.ID, err)
		}

		roles, err := octoClient.Teams.GetScopedUserRoles(*team, core.SkipTakeQuery{})
		if err != nil {
			return fmt.Errorf("error retrieving scoped user roles for team %s: %w", rs.Primary.ID, err)
		}

		if len(roles.Items) != expected {
			return fmt.Errorf("expected %d scoped user role(s) on team %s, got %d", expected, rs.Primary.ID, len(roles.Items))
		}

		return nil
	}
}

func testAccTeamWithInlineUserRoles(teamName, spaceID string, includeSecond bool) string {
	secondRole := ""
	if includeSecond {
		secondRole = fmt.Sprintf(`
	user_role {
		space_id     = "%s"
		user_role_id = octopusdeploy_user_role.role_b.id
	}`, spaceID)
	}

	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
resource "octopusdeploy_user_role" "role_a" {
	name                      = "%[1]s-a"
	granted_space_permissions = ["EnvironmentView"]
}

resource "octopusdeploy_user_role" "role_b" {
	name                      = "%[1]s-b"
	granted_space_permissions = ["EnvironmentView"]
}

resource "octopusdeploy_team" "test_team" {
	name        = "%[1]s"
	description = "inline user role removal test"
	space_id    = "%[2]s"

	user_role {
		space_id     = "%[2]s"
		user_role_id = octopusdeploy_user_role.role_a.id
	}%[3]s
}`, teamName, spaceID, secondRole)
}

func testAccTeamImportStateIdFunc(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("Not found: %s", resourceName)
		}

		return rs.Primary.ID, nil
	}
}

// Helper function to validate team properties for CRUD test
func testAccTeamValidateProperties(expectedName string, expectedDescription string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		teamResource := s.RootModule().Resources["octopusdeploy_team.team1"]
		teamID := teamResource.Primary.ID

		team, err := octoClient.Teams.GetByID(teamID)
		if err != nil {
			return fmt.Errorf("Received an error retrieving team %s", err)
		}

		if team.Name != expectedName {
			return fmt.Errorf("Expected team name to be %s but was %s", expectedName, team.Name)
		}

		if team.Description != expectedDescription {
			return fmt.Errorf("Expected team description to be %s but was %s", expectedDescription, team.Description)
		}

		return nil
	}
}

// Regression test for #319: users = [] must remove every member and leave a clean plan.
func TestAccOctopusDeployTeamUsersCanBeEmptied(t *testing.T) {
	teamName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	userName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_team.team"

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccTeamCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccTeamWithUsers(teamName, userName, "[octopusdeploy_user.member.id]"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "users.#", "1"),
					testAccCheckTeamMemberCount(prefix, 1),
				),
			},
			{
				Config: testAccTeamWithUsers(teamName, userName, "[]"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "users.#", "0"),
					testAccCheckTeamMemberCount(prefix, 0),
				),
			},
		},
	})
}

func testAccTeamWithUsers(teamName, userName, users string) string {
	return fmt.Sprintf(`
	resource "octopusdeploy_user" "member" {
		display_name  = "%[2]s"
		email_address = "%[2]s@example.com"
		is_active     = true
		is_service    = false
		password      = "Password01!Password01!"
		username      = "%[2]s"
	}

	resource "octopusdeploy_team" "team" {
		name  = "%[1]s"
		users = %[3]s
	}`, teamName, userName, users)
}

func testAccCheckTeamMemberCount(prefix string, expected int) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		team, err := octoClient.Teams.GetByID(s.RootModule().Resources[prefix].Primary.ID)
		if err != nil {
			return err
		}
		if len(team.MemberUserIDs) != expected {
			return fmt.Errorf("expected %d team members on the server, got %d", expected, len(team.MemberUserIDs))
		}
		return nil
	}
}

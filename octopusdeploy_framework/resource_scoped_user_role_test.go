package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccOctopusDeployScopedUserRoleBasic(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_scoped_user_role." + localName

	userRoleLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	userRoleName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccScopedUserRoleCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccScopedUserRoleExists(prefix),
					resource.TestCheckResourceAttrSet(prefix, "team_id"),
					resource.TestCheckResourceAttrSet(prefix, "user_role_id"),
					resource.TestCheckResourceAttr(prefix, "space_id", space.ID),
				),
				Config: testAccScopedUserRoleBasic(localName, userRoleLocalName, userRoleName, space.ID),
			},
		},
	})
}

func TestAccOctopusDeployScopedUserRoleWithScopes(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_scoped_user_role." + localName

	userRoleLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	userRoleName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environmentLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environmentName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectGroupLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectGroupName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccScopedUserRoleCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccScopedUserRoleExists(prefix),
					resource.TestCheckResourceAttrSet(prefix, "team_id"),
					resource.TestCheckResourceAttrSet(prefix, "user_role_id"),
					resource.TestCheckResourceAttr(prefix, "environment_ids.#", "1"),
					resource.TestCheckResourceAttr(prefix, "project_group_ids.#", "1"),
				),
				Config: testAccScopedUserRoleWithScopes(localName, userRoleLocalName, userRoleName, environmentLocalName, environmentName, projectGroupLocalName, projectGroupName, space.ID),
			},
		},
	})
}

func TestAccOctopusDeployScopedUserRoleUpdate(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_scoped_user_role." + localName

	userRoleLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	userRoleName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environmentLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environmentName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environment2LocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environment2Name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccScopedUserRoleCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccScopedUserRoleExists(prefix),
					resource.TestCheckResourceAttr(prefix, "environment_ids.#", "1"),
				),
				Config: testAccScopedUserRoleUpdate1(localName, userRoleLocalName, userRoleName, environmentLocalName, environmentName, space.ID),
			},
			{
				Check: resource.ComposeTestCheckFunc(
					testAccScopedUserRoleExists(prefix),
					resource.TestCheckResourceAttr(prefix, "environment_ids.#", "2"),
				),
				Config: testAccScopedUserRoleUpdate2(localName, userRoleLocalName, userRoleName, environmentLocalName, environmentName, environment2LocalName, environment2Name, space.ID),
			},
		},
	})
}

func TestAccOctopusDeployScopedUserRoleSystemLevel(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_scoped_user_role." + localName

	userRoleLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	userRoleName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccScopedUserRoleCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccScopedUserRoleExists(prefix),
					resource.TestCheckResourceAttrSet(prefix, "team_id"),
					resource.TestCheckResourceAttrSet(prefix, "user_role_id"),
					resource.TestCheckNoResourceAttr(prefix, "space_id"),
				),
				Config: testAccScopedUserRoleSystemLevel(localName, userRoleLocalName, userRoleName),
			},
		},
	})
}

func TestAccOctopusDeployScopedUserRoleImport(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	resourceName := "octopusdeploy_scoped_user_role." + localName

	userRoleLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	userRoleName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	space := NewTestSpace(t)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccScopedUserRoleCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccScopedUserRoleBasic(localName, userRoleLocalName, userRoleName, space.ID),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: testAccScopedUserRoleImportStateIdFunc(resourceName),
			},
		},
	})
}

func TestAccOctopusDeployScopedUserRoleProjectsAndTenants(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_scoped_user_role." + localName

	config := func(scopes string) string {
		return space.ProviderConfig() + fmt.Sprintf(`
			resource "octopusdeploy_user_role" "role" {
				name                      = "%s"
				granted_space_permissions = ["ProjectView", "TenantView"]
			}

			resource "octopusdeploy_project" "one" {
				name             = "One"
				lifecycle_id     = "%s"
				project_group_id = "%s"
			}

			resource "octopusdeploy_project" "two" {
				name             = "Two"
				lifecycle_id     = "%s"
				project_group_id = "%s"
			}

			resource "octopusdeploy_tenant" "alpha" {
				name = "Alpha"
			}

			resource "octopusdeploy_tenant" "beta" {
				name = "Beta"
			}

			resource "octopusdeploy_scoped_user_role" "%s" {
				space_id     = "%s"
				team_id      = "teams-everyone"
				user_role_id = octopusdeploy_user_role.role.id
				%s
			}`, localName, space.LifecycleID, space.ProjectGroupID, space.LifecycleID, space.ProjectGroupID, localName, space.ID, scopes)
	}
	checkOnServer := func(projects, tenants []string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			role, err := space.Client.ScopedUserRoles.GetByID(s.RootModule().Resources[prefix].Primary.ID)
			if err != nil {
				return err
			}
			ids := func(names []string, resourceType string) []string {
				var result []string
				for _, n := range names {
					result = append(result, s.RootModule().Resources[resourceType+"."+n].Primary.ID)
				}
				return result
			}
			if !sameElements(role.ProjectIDs, ids(projects, "octopusdeploy_project")) || !sameElements(role.TenantIDs, ids(tenants, "octopusdeploy_tenant")) {
				return fmt.Errorf("scoped user role on the server has projects %v and tenants %v", role.ProjectIDs, role.TenantIDs)
			}
			return nil
		}
	}

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccScopedUserRoleCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config(`
				project_ids = [octopusdeploy_project.one.id]
				tenant_ids  = [octopusdeploy_tenant.alpha.id]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "project_ids.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(prefix, "project_ids.*", "octopusdeploy_project.one", "id"),
					resource.TestCheckResourceAttr(prefix, "tenant_ids.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(prefix, "tenant_ids.*", "octopusdeploy_tenant.alpha", "id"),
					checkOnServer([]string{"one"}, []string{"alpha"}),
				),
			},
			{
				Config: config(`
				project_ids = [octopusdeploy_project.one.id, octopusdeploy_project.two.id]
				tenant_ids  = [octopusdeploy_tenant.beta.id]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "project_ids.#", "2"),
					resource.TestCheckResourceAttr(prefix, "tenant_ids.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(prefix, "tenant_ids.*", "octopusdeploy_tenant.beta", "id"),
					checkOnServer([]string{"one", "two"}, []string{"beta"}),
				),
			},
			{
				ResourceName:      prefix,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// The attributes are Optional+Computed, so clearing them needs empty sets.
				Config: config(`
				project_ids = []
				tenant_ids  = []`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "project_ids.#", "0"),
					resource.TestCheckResourceAttr(prefix, "tenant_ids.#", "0"),
					checkOnServer(nil, nil),
				),
			},
		},
	})
}

// sameElements reports whether two string slices hold the same values, ignoring order.
func sameElements(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	counts := map[string]int{}
	for _, v := range a {
		counts[v]++
	}
	for _, v := range b {
		counts[v]--
		if counts[v] < 0 {
			return false
		}
	}
	return true
}

func testAccScopedUserRoleBasic(localName, userRoleLocalName, userRoleName, spaceID string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
	resource "octopusdeploy_user_role" "%s" {
		name = "%s"
		description = "Test user role with environment permissions"
		granted_space_permissions = ["EnvironmentView"]
	}

	resource "octopusdeploy_scoped_user_role" "%s" {
		space_id     = "%s"
		team_id      = "teams-everyone"
		user_role_id = octopusdeploy_user_role.%s.id
	}`, userRoleLocalName, userRoleName, localName, spaceID, userRoleLocalName)
}

func testAccScopedUserRoleWithScopes(localName, userRoleLocalName, userRoleName, environmentLocalName, environmentName, projectGroupLocalName, projectGroupName, spaceID string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
	resource "octopusdeploy_user_role" "%s" {
		name = "%s"
		description = "Test user role with environment permissions"
		granted_space_permissions = ["EnvironmentView"]
	}

	resource "octopusdeploy_environment" "%s" {
		name     = "%s"
		space_id = "%s"
	}

	resource "octopusdeploy_project_group" "%s" {
		name     = "%s"
		space_id = "%s"
	}

	resource "octopusdeploy_scoped_user_role" "%s" {
		space_id          = "%s"
		team_id           = "teams-everyone"
		user_role_id      = octopusdeploy_user_role.%s.id
		environment_ids   = [octopusdeploy_environment.%s.id]
		project_group_ids = [octopusdeploy_project_group.%s.id]
	}`, userRoleLocalName, userRoleName, environmentLocalName, environmentName, spaceID, projectGroupLocalName, projectGroupName, spaceID, localName, spaceID, userRoleLocalName, environmentLocalName, projectGroupLocalName)
}

func testAccScopedUserRoleUpdate1(localName, userRoleLocalName, userRoleName, environmentLocalName, environmentName, spaceID string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
	resource "octopusdeploy_user_role" "%s" {
		name = "%s"
		description = "Test user role with environment permissions"
		granted_space_permissions = ["EnvironmentView"]
	}

	resource "octopusdeploy_environment" "%s" {
		name     = "%s"
		space_id = "%s"
	}

	resource "octopusdeploy_scoped_user_role" "%s" {
		space_id        = "%s"
		team_id         = "teams-everyone"
		user_role_id    = octopusdeploy_user_role.%s.id
		environment_ids = [octopusdeploy_environment.%s.id]
	}`, userRoleLocalName, userRoleName, environmentLocalName, environmentName, spaceID, localName, spaceID, userRoleLocalName, environmentLocalName)
}

func testAccScopedUserRoleUpdate2(localName, userRoleLocalName, userRoleName, environmentLocalName, environmentName, environment2LocalName, environment2Name, spaceID string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
	resource "octopusdeploy_user_role" "%s" {
		name = "%s"
		description = "Test user role with environment permissions"
		granted_space_permissions = ["EnvironmentView"]
	}

	resource "octopusdeploy_environment" "%s" {
		name     = "%s"
		space_id = "%s"
	}

	resource "octopusdeploy_environment" "%s" {
		name     = "%s"
		space_id = "%s"
	}

	resource "octopusdeploy_scoped_user_role" "%s" {
		space_id        = "%s"
		team_id         = "teams-everyone"
		user_role_id    = octopusdeploy_user_role.%s.id
		environment_ids = [
			octopusdeploy_environment.%s.id,
			octopusdeploy_environment.%s.id
		]
	}`, userRoleLocalName, userRoleName, environmentLocalName, environmentName, spaceID, environment2LocalName, environment2Name, spaceID, localName, spaceID, userRoleLocalName, environmentLocalName, environment2LocalName)
}

func testAccScopedUserRoleSystemLevel(localName, userRoleLocalName, userRoleName string) string {
	return fmt.Sprintf(`
	resource "octopusdeploy_user_role" "%s" {
		name = "%s"
		description = "Test user role with system permissions"
		granted_system_permissions = ["SpaceView"]
	}

	resource "octopusdeploy_scoped_user_role" "%s" {
		team_id      = "teams-everyone"
		user_role_id = octopusdeploy_user_role.%s.id
	}`, userRoleLocalName, userRoleName, localName, userRoleLocalName)
}

func testAccScopedUserRoleExists(prefix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[prefix]
		if !ok {
			return fmt.Errorf("not found: %s", prefix)
		}

		// Simply check if we have an ID set
		if rs.Primary.ID == "" {
			return fmt.Errorf("scoped user role ID is not set")
		}

		return nil
	}
}

func testAccScopedUserRoleCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_scoped_user_role" {
			continue
		}
		if scopedUserRole, err := octoClient.ScopedUserRoles.GetByID(rs.Primary.ID); err == nil {
			return fmt.Errorf("scoped user role (%s) still exists", scopedUserRole.GetID())
		}
	}
	return nil
}

func testAccScopedUserRoleImportStateIdFunc(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("not found: %s", resourceName)
		}

		return rs.Primary.ID, nil
	}
}

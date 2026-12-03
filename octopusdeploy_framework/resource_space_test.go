package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/spaces"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccOctopusDeploySpaceBasic(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_space." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	slug := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testSpaceCheckDestroy,
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		PreCheck:                 func() { TestAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testSpaceExists(prefix),
					resource.TestCheckResourceAttrSet(prefix, "id"),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "slug", slug),
					resource.TestCheckResourceAttr(prefix, "space_managers_teams.#", "1"),
					resource.TestCheckResourceAttrSet(prefix, "space_managers_teams.0"),
				),
				Config: testSpaceBasic(localName, name, slug),
			},
		},
	})
}

func TestAccOctopusDeploySpaceUpdate(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_space." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	newName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	slug := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	newDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testSpaceCheckDestroy,
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		PreCheck:                 func() { TestAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testSpaceExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "slug", slug),
					resource.TestCheckResourceAttr(prefix, "description", description),
				),
				Config: testSpaceWithDescription(localName, name, slug, description),
			},
			{
				Check: resource.ComposeTestCheckFunc(
					testSpaceExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", newName),
					resource.TestCheckResourceAttr(prefix, "slug", slug),
					resource.TestCheckResourceAttr(prefix, "description", newDescription),
				),
				Config: testSpaceWithDescription(localName, newName, slug, newDescription),
			},
		},
	})
}

func TestAccOctopusDeploySpaceWithTaskQueueStopped(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_space." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	slug := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testSpaceCheckDestroy,
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		PreCheck:                 func() { TestAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testSpaceExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "slug", slug),
					resource.TestCheckResourceAttr(prefix, "is_task_queue_stopped", "true"),
				),
				Config: testSpaceWithTaskQueueStopped(localName, name, slug),
			},
		},
	})
}

func TestAccOctopusDeploySpaceImport(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	resourceName := "octopusdeploy_space." + localName

	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	slug := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testSpaceCheckDestroy,
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		PreCheck:                 func() { TestAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config: testSpaceBasic(localName, name, slug),
			},
			{
				ResourceName:      resourceName,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateVerifyIgnore: []string{
					"space_managers_teams",
				},
			},
		},
	})
}

// Update used to send an empty slug when slug was not configured and store "" in state.
func TestAccOctopusDeploySpaceSlugUnsetOnUpdate(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_space." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := func(description string) string {
		return fmt.Sprintf(`resource "octopusdeploy_space" "%s" {
			name                  = "%s"
			description           = "%s"
			is_task_queue_stopped = true
			space_managers_teams  = ["teams-managers"]
			lifecycle {
				ignore_changes = [space_managers_teams]
			}
		}`, localName, name, description)
	}
	slugMatchesServer := func(s *terraform.State) error {
		rs := s.RootModule().Resources[prefix]
		space, err := spaces.GetByID(octoClient, rs.Primary.ID)
		if err != nil {
			return err
		}
		if space.Slug == "" || rs.Primary.Attributes["slug"] != space.Slug {
			return fmt.Errorf("slug in state = %q, on the server = %q", rs.Primary.Attributes["slug"], space.Slug)
		}
		return nil
	}

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testSpaceCheckDestroy,
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		PreCheck:                 func() { TestAccPreCheck(t) },
		Steps: []resource.TestStep{
			{Config: config("first"), Check: slugMatchesServer},
			{Config: config("second"), Check: slugMatchesServer},
		},
	})
}

func TestAccOctopusDeploySpaceManagersTeamMembers(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_space." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	userPrefix := acctest.RandStringFromCharSet(10, acctest.CharSetAlpha)

	config := func(members string) string {
		return fmt.Sprintf(`
			resource "octopusdeploy_user" "alice" {
				display_name = "Alice"
				username     = "%[1]s-alice"
				password     = "%[2]s"
				is_service   = false
			}

			resource "octopusdeploy_user" "bob" {
				display_name = "Bob"
				username     = "%[1]s-bob"
				password     = "%[2]s"
				is_service   = false
			}

			resource "octopusdeploy_space" "%[3]s" {
				name                        = "%[4]s"
				is_task_queue_stopped       = true
				space_managers_team_members = %[5]s
				space_managers_teams        = ["teams-managers"]
				lifecycle {
					ignore_changes = [space_managers_teams]
				}
			}`, userPrefix, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha), localName, name, members)
	}
	checkOnServer := func(users ...string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			space, err := spaces.GetByID(octoClient, s.RootModule().Resources[prefix].Primary.ID)
			if err != nil {
				return err
			}
			var want []string
			for _, u := range users {
				want = append(want, s.RootModule().Resources["octopusdeploy_user."+u].Primary.ID)
			}
			if !sameElements(space.SpaceManagersTeamMembers, want) {
				return fmt.Errorf("space managers on the server = %v, want %v", space.SpaceManagersTeamMembers, want)
			}
			return nil
		}
	}

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testSpaceCheckDestroy,
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		PreCheck:                 func() { TestAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config: config("[octopusdeploy_user.alice.id]"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "space_managers_team_members.#", "1"),
					resource.TestCheckTypeSetElemAttrPair(prefix, "space_managers_team_members.*", "octopusdeploy_user.alice", "id"),
					checkOnServer("alice"),
				),
			},
			{
				Config: config("[octopusdeploy_user.alice.id, octopusdeploy_user.bob.id]"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "space_managers_team_members.#", "2"),
					resource.TestCheckTypeSetElemAttrPair(prefix, "space_managers_team_members.*", "octopusdeploy_user.bob", "id"),
					checkOnServer("alice", "bob"),
				),
			},
			{
				ResourceName:            prefix,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"space_managers_teams"},
			},
			{
				Config: config("[]"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "space_managers_team_members.#", "0"),
					checkOnServer(),
				),
			},
		},
	})
}

func testSpaceBasic(localName string, name string, slug string) string {
	return fmt.Sprintf(`resource "octopusdeploy_space" "%s" {
		name = "%s"
		slug = "%s"
		space_managers_teams = ["teams-managers"]
		lifecycle {
			ignore_changes = [space_managers_teams]
		}
	}`, localName, name, slug)
}

func testSpaceWithDescription(localName string, name string, slug string, description string) string {
	return fmt.Sprintf(`resource "octopusdeploy_space" "%s" {
		name = "%s"
		slug = "%s"
		description = "%s"
		space_managers_teams = ["teams-managers"]
		lifecycle {
			ignore_changes = [space_managers_teams]
		}
	}`, localName, name, slug, description)
}

func testSpaceWithTaskQueueStopped(localName string, name string, slug string) string {
	return fmt.Sprintf(`resource "octopusdeploy_space" "%s" {
		name = "%s"
		slug = "%s"
		is_task_queue_stopped = true
		space_managers_teams = ["teams-managers"]
		lifecycle {
			ignore_changes = [space_managers_teams]
		}
	}`, localName, name, slug)
}

func testSpaceExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("Not found: %s", resourceName)
		}

		if _, err := spaces.GetByID(octoClient, rs.Primary.ID); err != nil {
			return err
		}

		return nil
	}
}

func testSpaceCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_space" {
			continue
		}

		spaceID := rs.Primary.ID
		space, err := spaces.GetByID(octoClient, spaceID)
		if err != nil {
			// If we get an error (like 404), the space is likely deleted, which is what we want
			continue
		}
		if space != nil {
			return fmt.Errorf("space (%s) still exists", rs.Primary.ID)
		}
	}

	return nil
}

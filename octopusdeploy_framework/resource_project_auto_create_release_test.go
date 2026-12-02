package octopusdeploy_framework

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/projects"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccOctopusDeployProjectAutoCreateRelease(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_project_auto_create_release." + localName
	project := "octopusdeploy_project." + localName
	step := "octopusdeploy_process_step." + localName

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccProjectAutoCreateReleaseCheckDestroy(space),
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccProjectAutoCreateReleaseConfig(space, localName, "first", "AppOne", false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "space_id", space.ID),
					resource.TestCheckResourceAttrPair(prefix, "deployment_process_id", "octopusdeploy_process."+localName, "id"),
					resource.TestCheckResourceAttrPair(prefix, "channel_id", "octopusdeploy_channel.first_"+localName, "id"),
					resource.TestCheckResourceAttrPair(prefix, "release_creation_package_step_id", step, "action_id"),
					resource.TestCheckResourceAttr(prefix, "release_creation_package.#", "1"),
					resource.TestCheckResourceAttr(prefix, "release_creation_package.0.deployment_action", "Deploy package"),
					resource.TestCheckResourceAttr(prefix, "release_creation_package.0.package_reference", "AppOne"),
					testAccProjectAutoCreateReleaseMatchesServer(space, prefix, project, "AppOne"),
				),
			},
			{
				// Moves to another channel and package, and sets the step ID explicitly.
				Config: testAccProjectAutoCreateReleaseConfig(space, localName, "second", "AppTwo", true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(prefix, "channel_id", "octopusdeploy_channel.second_"+localName, "id"),
					resource.TestCheckResourceAttrPair(prefix, "release_creation_package_step_id", step, "action_id"),
					resource.TestCheckResourceAttr(prefix, "release_creation_package.0.package_reference", "AppTwo"),
					testAccProjectAutoCreateReleaseMatchesServer(space, prefix, project, "AppTwo"),
				),
			},
			{
				ResourceName:      prefix,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					return s.RootModule().Resources[project].Primary.ID, nil
				},
			},
			{
				// Leaving out the step ID keeps the one found from the deployment action.
				Config: testAccProjectAutoCreateReleaseConfig(space, localName, "second", "AppTwo", false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(prefix, "release_creation_package_step_id", step, "action_id"),
					testAccProjectAutoCreateReleaseMatchesServer(space, prefix, project, "AppTwo"),
				),
			},
			{
				Config:      testAccProjectAutoCreateReleaseConfig(space, localName, "second", "Missing", false),
				ExpectError: regexp.MustCompile(`package reference 'Missing' not found in deployment action 'Deploy package'`),
			},
		},
	})
}

// testAccProjectAutoCreateReleaseMatchesServer checks the project read back through the API.
func testAccProjectAutoCreateReleaseMatchesServer(space *TestSpace, prefix, projectName, packageReference string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs := s.RootModule().Resources[prefix]
		projectID := s.RootModule().Resources[projectName].Primary.ID

		if want := projectID + "-auto-create-release"; rs.Primary.ID != want {
			return fmt.Errorf("id: got %q, want %q", rs.Primary.ID, want)
		}

		project, err := projects.GetByID(space.Client, space.ID, projectID)
		if err != nil {
			return err
		}
		if !project.AutoCreateRelease {
			return fmt.Errorf("project %s does not create releases automatically", projectID)
		}
		strategy := project.ReleaseCreationStrategy
		if strategy == nil || strategy.ReleaseCreationPackage == nil {
			return fmt.Errorf("project %s has no release creation package", projectID)
		}
		if strategy.ChannelID != rs.Primary.Attributes["channel_id"] {
			return fmt.Errorf("channel: got %q, want %q", strategy.ChannelID, rs.Primary.Attributes["channel_id"])
		}
		if strategy.ReleaseCreationPackageStepID != rs.Primary.Attributes["release_creation_package_step_id"] {
			return fmt.Errorf("step: got %q, want %q", strategy.ReleaseCreationPackageStepID, rs.Primary.Attributes["release_creation_package_step_id"])
		}
		if got := strategy.ReleaseCreationPackage.DeploymentAction; got != "Deploy package" {
			return fmt.Errorf("deployment action: got %q, want %q", got, "Deploy package")
		}
		if got := strategy.ReleaseCreationPackage.PackageReference; got != packageReference {
			return fmt.Errorf("package reference: got %q, want %q", got, packageReference)
		}
		return nil
	}
}

func testAccProjectAutoCreateReleaseCheckDestroy(space *TestSpace) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "octopusdeploy_project" {
				continue
			}
			project, err := projects.GetByID(space.Client, space.ID, rs.Primary.ID)
			if err != nil {
				// The project is gone too.
				continue
			}
			if project.AutoCreateRelease {
				return fmt.Errorf("project %s still creates releases automatically", rs.Primary.ID)
			}
		}
		return nil
	}
}

func testAccProjectAutoCreateReleaseConfig(space *TestSpace, localName, channel, packageReference string, explicitStepID bool) string {
	stepID := ""
	if explicitStepID {
		// The server returns the deployment action ID here, whatever was sent.
		stepID = fmt.Sprintf("\n  release_creation_package_step_id = octopusdeploy_process_step.%s.action_id", localName)
	}

	return space.ProviderConfig() + fmt.Sprintf(`
data "octopusdeploy_feeds" "%[1]s" {
  feed_type = "BuiltIn"
  take      = 1
}

resource "octopusdeploy_project" "%[1]s" {
  name             = "auto-create-release-%[1]s"
  lifecycle_id     = "%[2]s"
  project_group_id = "%[3]s"
}

resource "octopusdeploy_channel" "first_%[1]s" {
  name       = "first"
  project_id = octopusdeploy_project.%[1]s.id
}

resource "octopusdeploy_channel" "second_%[1]s" {
  name       = "second"
  project_id = octopusdeploy_project.%[1]s.id
}

resource "octopusdeploy_process" "%[1]s" {
  project_id = octopusdeploy_project.%[1]s.id
}

resource "octopusdeploy_process_step" "%[1]s" {
  process_id = octopusdeploy_process.%[1]s.id
  name       = "Deploy package"
  type       = "Octopus.Script"
  execution_properties = {
    "Octopus.Action.RunOnServer"         = "True"
    "Octopus.Action.Script.ScriptSource" = "Inline"
    "Octopus.Action.Script.Syntax"       = "Bash"
    "Octopus.Action.Script.ScriptBody"   = "echo hello"
  }
  packages = {
    "AppOne" = {
      package_id           = "AppOne"
      acquisition_location = "Server"
      feed_id              = data.octopusdeploy_feeds.%[1]s.feeds[0].id
    }
    "AppTwo" = {
      package_id           = "AppTwo"
      acquisition_location = "Server"
      feed_id              = data.octopusdeploy_feeds.%[1]s.feeds[0].id
    }
  }
}

resource "octopusdeploy_project_auto_create_release" "%[1]s" {
  deployment_process_id = octopusdeploy_process.%[1]s.id
  channel_id            = octopusdeploy_channel.%[4]s_%[1]s.id%[6]s

  release_creation_package {
    deployment_action = octopusdeploy_process_step.%[1]s.name
    package_reference = "%[5]s"
  }
}
`, localName, space.LifecycleID, space.ProjectGroupID, channel, packageReference, stepID)
}

package octopusdeploy_framework

import (
	"fmt"
	"strings"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/projects"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccResourceBuiltInTrigger(t *testing.T) {
	localName := acctest.RandStringFromCharSet(50, acctest.CharSetAlpha)
	prefix := fmt.Sprintf("octopusdeploy_built_in_trigger.%s", localName)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             func(s *terraform.State) error { return testBuiltInTriggerCheckDestroy(s) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		PreCheck:                 func() { TestAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config: configTestAccBuiltInTrigger(localName, "Action One", "console.one"),
				Check:  testAssertBuiltInResourceAttributesAreSet(prefix),
			},
			{
				Config: configTestAccBuiltInTrigger(localName, "Action Two", "console.two"),
				Check:  testAssertBuiltInResourceAttributesAreSet(prefix),
			},
		},
	})
}

func TestAccResourceBuiltInTriggerPackageStepID(t *testing.T) {
	localName := acctest.RandStringFromCharSet(50, acctest.CharSetAlpha)
	prefix := fmt.Sprintf("octopusdeploy_built_in_trigger.%s", localName)
	config := func(actionName, packageReference, step string) string {
		return strings.Replace(
			configTestAccBuiltInTrigger(localName, actionName, packageReference),
			"channel_id = octopusdeploy_channel.test.id",
			"channel_id = octopusdeploy_channel.test.id\n\t\t  release_creation_package_step_id = octopusdeploy_process_step."+step+".action_id",
			1)
	}
	checkOnServer := func(step string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			project, err := projects.GetByID(octoClient, octoClient.GetSpaceID(), s.RootModule().Resources[prefix].Primary.Attributes["project_id"])
			if err != nil {
				return err
			}
			want := s.RootModule().Resources["octopusdeploy_process_step."+step].Primary.Attributes["action_id"]
			if project.ReleaseCreationStrategy == nil || project.ReleaseCreationStrategy.ReleaseCreationPackageStepID != want {
				return fmt.Errorf("release creation strategy on the server = %+v, want package step %s", project.ReleaseCreationStrategy, want)
			}
			return nil
		}
	}

	resource.Test(t, resource.TestCase{
		CheckDestroy:             func(s *terraform.State) error { return testBuiltInTriggerCheckDestroy(s) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		PreCheck:                 func() { TestAccPreCheck(t) },
		Steps: []resource.TestStep{
			{
				Config: config("Action One", "console.one", "step_one"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(prefix, "release_creation_package_step_id", "octopusdeploy_process_step.step_one", "action_id"),
					checkOnServer("step_one"),
				),
			},
			{
				Config: config("Action Two", "console.two", "step_two"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(prefix, "release_creation_package_step_id", "octopusdeploy_process_step.step_two", "action_id"),
					checkOnServer("step_two"),
				),
			},
		},
	})
}

func testAssertBuiltInResourceAttributesAreSet(prefix string) resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttrSet(prefix, "project_id"),
		resource.TestCheckResourceAttrSet(prefix, "channel_id"),
		resource.TestCheckResourceAttrSet(prefix, "release_creation_package.deployment_action"),
		resource.TestCheckResourceAttrSet(prefix, "release_creation_package.package_reference"),
		testBuiltInTriggerExists(prefix),
	)
}

func testBuiltInTriggerExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		triggerResource, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("not found: %s", resourceName)
		}

		projectId, ok := triggerResource.Primary.Attributes["project_id"]
		if !ok {
			return fmt.Errorf("no project_id found: %s", resourceName)
		}

		project, failure := projects.GetByID(octoClient, octoClient.GetSpaceID(), projectId)
		if failure != nil {
			return fmt.Errorf("failed to read project(%s) of built-in trigger: %s", projectId, failure.Error())
		}

		if project.AutoCreateRelease == false {
			return fmt.Errorf("expected project.AutoCreateRelease not to be false")
		}

		if project.ReleaseCreationStrategy == nil {
			return fmt.Errorf("expected project.ReleaseCreationStrategy not to be nil")
		}

		return nil
	}
}

func testBuiltInTriggerCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_built_in_trigger" {
			continue
		}

		projectId := rs.Primary.Attributes["project_id"]
		project, err := projects.GetByID(octoClient, octoClient.GetSpaceID(), projectId)
		if err == nil && project != nil {
			return fmt.Errorf("project of built-in trigger (%s) still exists", projectId)
		}
	}

	return nil
}

func configTestAccBuiltInTrigger(localName string, actionName string, packageReference string) string {
	return fmt.Sprintf(`
		data "octopusdeploy_lifecycles" "default" {
		  ids          = null
		  partial_name = "Default Lifecycle"
		  skip         = 0
		  take         = 1
		}
		
		resource "octopusdeploy_project_group" "test" {
		  name        = "Test"
		  description = "Test project group"
		}

		resource "octopusdeploy_project" "test" {
		  name                                 = "Test"
		  lifecycle_id                         = data.octopusdeploy_lifecycles.default.lifecycles[0].id
		  project_group_id                     = octopusdeploy_project_group.test.id
		  default_guided_failure_mode          = "EnvironmentDefault"
		  default_to_skip_if_already_installed = false
		  description                          = "Project with Built-In Trigger"
		  is_disabled                          = false
		  is_discrete_channel_release          = false
		  is_version_controlled                = false
		  tenanted_deployment_participation    = "Untenanted"
		  included_library_variable_sets       = []
		
		  connectivity_policy {
			allow_deployments_to_no_targets = false
			exclude_unhealthy_targets       = false
			skip_machine_behavior           = "SkipUnavailableMachines"
		  }
		}
		
		resource "octopusdeploy_channel" "test" {
			name = "Test Channel"
			project_id = octopusdeploy_project.test.id
			lifecycle_id = data.octopusdeploy_lifecycles.default.lifecycles[0].id
		}
		
		data "octopusdeploy_feeds" "built_in_feed" {
		  feed_type    = "BuiltIn"
		  ids          = null
		  partial_name = ""
		  skip         = 0
		  take         = 1
		}
		
		resource "octopusdeploy_process" "test" {
		  project_id = octopusdeploy_project.test.id
		}

		resource "octopusdeploy_process_step" "step_one" {
		  process_id = octopusdeploy_process.test.id
		  name       = "Action One"
		  type       = "Octopus.Script"
		  execution_properties = {
			"Octopus.Action.RunOnServer"         = "True"
			"Octopus.Action.Script.ScriptSource" = "Inline"
			"Octopus.Action.Script.Syntax"       = "PowerShell"
			"Octopus.Action.Script.ScriptBody"   = <<-EOT
				$ExtractedPath = $OctopusParameters["Octopus.Action.Package[console.one].ExtractedPath"]
				Write-Host $ExtractedPath
			  EOT
		  }
		  packages = {
			"console.one" = {
			  package_id           = "console.one"
			  feed_id              = data.octopusdeploy_feeds.built_in_feed.feeds[0].id
			  acquisition_location = "Server"
			  properties = {
				"Extract" = "True"
			  }
			}
		  }
		}

		resource "octopusdeploy_process_step" "step_two" {
		  process_id = octopusdeploy_process.test.id
		  name       = "Action Two"
		  type       = "Octopus.Script"
		  execution_properties = {
			"Octopus.Action.RunOnServer"         = "True"
			"Octopus.Action.Script.ScriptSource" = "Inline"
			"Octopus.Action.Script.Syntax"       = "PowerShell"
			"Octopus.Action.Script.ScriptBody"   = <<-EOT
				$ExtractedPath = $OctopusParameters["Octopus.Action.Package[console.two].ExtractedPath"]
				Write-Host $ExtractedPath
			  EOT
		  }
		  packages = {
			"console.two" = {
			  package_id           = "console.two"
			  feed_id              = data.octopusdeploy_feeds.built_in_feed.feeds[0].id
			  acquisition_location = "Server"
			  properties = {
				"Extract" = "True"
			  }
			}
		  }
		}

		resource "octopusdeploy_built_in_trigger" "%s" {
		  project_id = octopusdeploy_project.test.id
		  channel_id = octopusdeploy_channel.test.id

		  release_creation_package = {
			deployment_action = "%s"
			package_reference = "%s"
		  }

		  depends_on = [
			octopusdeploy_project.test,
			octopusdeploy_channel.test,
			octopusdeploy_process_step.step_one,
			octopusdeploy_process_step.step_two
		  ]
		}
		`,
		localName,
		actionName,
		packageReference,
	)
}

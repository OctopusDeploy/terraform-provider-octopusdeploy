package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestExternalFeedCreateReleaseTriggerResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	config := externalFeedCreateReleaseTriggerMigrationConfig(space.ID, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha))

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { TestAccPreCheck(t) },
		CheckDestroy: testAccExternalFeedCreateReleaseTriggerCheckDestroy(space),
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				ResourceName:             "octopusdeploy_external_feed_create_release_trigger.trigger",
				ImportState:              true,
				ImportStateVerify:        true,
			},
		},
	})
}

// space_id is set: without it the SDK resource already planned to remove the space_id it read back on every run.
func TestExternalFeedCreateReleaseTriggerResource_UpgradeFromSDK_Defaults(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	config := externalFeedCreateReleaseTriggerMigrationDefaultsConfig(space.ID, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha))

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { TestAccPreCheck(t) },
		CheckDestroy: testAccExternalFeedCreateReleaseTriggerCheckDestroy(space),
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
		},
	})
}

func externalFeedCreateReleaseTriggerMigrationDependencies(spaceID, name string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
resource "octopusdeploy_lifecycle" "lifecycle" {
  space_id = "%[1]s"
  name     = "%[2]s"
}

resource "octopusdeploy_project_group" "group" {
  space_id = "%[1]s"
  name     = "%[2]s"
}

resource "octopusdeploy_project" "project" {
  space_id         = "%[1]s"
  name             = "%[2]s"
  lifecycle_id     = octopusdeploy_lifecycle.lifecycle.id
  project_group_id = octopusdeploy_project_group.group.id
}

resource "octopusdeploy_channel" "channel" {
  space_id   = "%[1]s"
  name       = "%[2]s"
  project_id = octopusdeploy_project.project.id
}
`, spaceID, name)
}

func externalFeedCreateReleaseTriggerMigrationConfig(spaceID, name string) string {
	return externalFeedCreateReleaseTriggerMigrationDependencies(spaceID, name) + fmt.Sprintf(`
data "octopusdeploy_feeds" "built_in" {
  space_id  = "%[1]s"
  feed_type = "BuiltIn"
  take      = 1
}

resource "octopusdeploy_process" "process" {
  space_id   = "%[1]s"
  project_id = octopusdeploy_project.project.id
}

# The server rejects trigger packages whose action slug is not in the deployment process.
resource "octopusdeploy_process_step" "script" {
  space_id   = "%[1]s"
  process_id = octopusdeploy_process.process.id
  name       = "Deploy Script"
  slug       = "deploy-script"
  type       = "Octopus.Script"
  execution_properties = {
    "Octopus.Action.RunOnServer"         = "True"
    "Octopus.Action.Script.ScriptSource" = "Inline"
    "Octopus.Action.Script.Syntax"       = "PowerShell"
    "Octopus.Action.Script.ScriptBody"   = "Write-Host 'hello'"
  }
  packages = {
    "website" = {
      package_id           = "website"
      feed_id              = data.octopusdeploy_feeds.built_in.feeds[0].id
      acquisition_location = "Server"
    }
    "api" = {
      package_id           = "api"
      feed_id              = data.octopusdeploy_feeds.built_in.feeds[0].id
      acquisition_location = "Server"
    }
  }
}

resource "octopusdeploy_process_step" "package" {
  space_id   = "%[1]s"
  process_id = octopusdeploy_process.process.id
  name       = "Deploy Package"
  slug       = "deploy-package"
  type       = "Octopus.TentaclePackage"
  properties = {
    "Octopus.Action.TargetRoles" = "web"
  }
  primary_package = {
    package_id = "worker"
    feed_id    = data.octopusdeploy_feeds.built_in.feeds[0].id
  }
  execution_properties = {
    "Octopus.Action.RunOnServer" = "True"
  }
}

resource "octopusdeploy_external_feed_create_release_trigger" "trigger" {
  name        = "%[2]s"
  space_id    = "%[1]s"
  project_id  = octopusdeploy_project.project.id
  channel_id  = octopusdeploy_channel.channel.id
  is_disabled = true

  package {
    deployment_action_slug = octopusdeploy_process_step.script.slug
    package_reference      = "website"
  }

  package {
    deployment_action_slug = octopusdeploy_process_step.script.slug
    package_reference      = "api"
  }

  primary_package {
    deployment_action_slug = octopusdeploy_process_step.package.slug
  }
}
`, spaceID, name)
}

func externalFeedCreateReleaseTriggerMigrationDefaultsConfig(spaceID, name string) string {
	return externalFeedCreateReleaseTriggerMigrationDependencies(spaceID, name) + fmt.Sprintf(`
resource "octopusdeploy_external_feed_create_release_trigger" "trigger" {
  name       = "%[2]s"
  space_id   = "%[1]s"
  project_id = octopusdeploy_project.project.id
  channel_id = octopusdeploy_channel.channel.id
}
`, spaceID, name)
}

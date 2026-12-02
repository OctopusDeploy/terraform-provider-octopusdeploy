package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// Feeds the data source's attributes into terraform_data, which plans a change if any of them differ after upgrading.
// The id holds a timestamp that changes on every read, so it is left out.
func TestChannelsDataSource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	config := providerSpaceConfig(space.ID) + fmt.Sprintf(`
data "octopusdeploy_feeds" "built_in_feed" {
  feed_type = "BuiltIn"
  take      = 1
}

resource "octopusdeploy_project" "project" {
  lifecycle_id     = "%[3]s"
  name             = "%[1]s"
  project_group_id = "%[4]s"
}

resource "octopusdeploy_process" "process" {
  project_id = octopusdeploy_project.project.id
}

resource "octopusdeploy_process_step" "package_step" {
  process_id = octopusdeploy_process.process.id
  name       = "Package deployment"
  type       = "Octopus.TentaclePackage"
  properties = {
    "Octopus.Action.TargetRoles" = "Webserver"
  }
  primary_package = {
    feed_id    = data.octopusdeploy_feeds.built_in_feed.feeds[0].id
    package_id = "MyPackage"
  }
  execution_properties = {
    "Octopus.Action.RunOnServer" = "True"
  }
}

resource "octopusdeploy_tag_set" "tag_set" {
  name       = "%[1]s"
  sort_order = 1
}

resource "octopusdeploy_tag" "tag" {
  name       = "tag"
  color      = "#6e6e6e"
  tag_set_id = octopusdeploy_tag_set.tag_set.id
  sort_order = 1
}

resource "octopusdeploy_channel" "channel" {
  name         = "%[1]s"
  description  = "Channel %[1]s"
  project_id   = octopusdeploy_project.project.id
  lifecycle_id = "%[3]s"
  tenant_tags  = [octopusdeploy_tag.tag.canonical_tag_name]

  rule {
    version_range = "[1.0.0,2.0.0)"
    tag           = "^$"

    action_package {
      deployment_action = octopusdeploy_process_step.package_step.name
    }
  }

  depends_on = [octopusdeploy_process_step.package_step]
}

# The project's channels, including its Default channel, which has no rules or tenant tags.
data "octopusdeploy_channels" "by_project" {
  ids          = [octopusdeploy_channel.channel.id]
  partial_name = octopusdeploy_channel.channel.name
  project_id   = octopusdeploy_project.project.id
  skip         = 0
  take         = 10
  space_id     = "%[2]s"
}

data "octopusdeploy_channels" "all" {
  depends_on = [octopusdeploy_channel.channel]
}

resource "terraform_data" "channels" {
  input = {
    by_project = {
      ids          = data.octopusdeploy_channels.by_project.ids
      partial_name = data.octopusdeploy_channels.by_project.partial_name
      project_id   = data.octopusdeploy_channels.by_project.project_id
      skip         = data.octopusdeploy_channels.by_project.skip
      take         = data.octopusdeploy_channels.by_project.take
      space_id     = data.octopusdeploy_channels.by_project.space_id
      channels     = data.octopusdeploy_channels.by_project.channels
    }
    all = {
      space_id = data.octopusdeploy_channels.all.space_id
      channels = data.octopusdeploy_channels.all.channels
    }
  }
}`, name, space.ID, space.LifecycleID, space.ProjectGroupID)

	resource.Test(t, resource.TestCase{
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.octopusdeploy_channels.by_project", "channels.#", "1"),
					resource.TestCheckResourceAttr("data.octopusdeploy_channels.by_project", "channels.0.rule.0.action_package.#", "1"),
					resource.TestCheckResourceAttr("data.octopusdeploy_channels.all", "channels.#", "2"),
				),
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("data.octopusdeploy_channels.by_project", "channels.#", "1"),
					resource.TestCheckResourceAttr("data.octopusdeploy_channels.by_project", "channels.0.rule.0.action_package.0.deployment_action", "Package deployment"),
					resource.TestCheckResourceAttr("data.octopusdeploy_channels.all", "channels.#", "2"),
				),
			},
		},
	})
}

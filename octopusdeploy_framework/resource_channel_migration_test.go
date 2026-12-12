package octopusdeploy_framework

import (
	"fmt"
	"strings"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/channels"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
)

func TestChannelResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	suffix := acctest.RandStringFromCharSet(8, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy: testChannelDestroy,
		Steps: []resource.TestStep{
			{
				ExternalProviders: releasedProvider("1.3.1"),
				Config:            channelConfig(suffix),
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   channelConfig(suffix),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						// Lifecycles get the documented v1.3.12 retention change, so only the channel must be unchanged.
						plancheck.ExpectResourceAction("octopusdeploy_channel.test_channel", plancheck.ResourceActionNoop),
					},
				},
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   updatedChannelConfig(suffix),
				Check: resource.ComposeTestCheckFunc(
					testChannelUpdated(t, suffix),
				),
			},
		},
	})
}

func channelConfig(suffix string) string {
	return strings.NewReplacer(
		"Test Lifecycle", "Test Lifecycle "+suffix,
		"Custom Lifecycle", "Custom Lifecycle "+suffix,
		"Test Project Group", "Test Project Group "+suffix,
		"test-tagset", "test-tagset-"+suffix,
		"\"Test Project\"", "\"Test Project "+suffix+"\"",
	).Replace(`
	resource "octopusdeploy_lifecycle" "test_lifecycle" {
	  name = "Test Lifecycle"
	  description = "Test lifecycle for channel migration"
	}

	resource "octopusdeploy_lifecycle" "custom_lifecycle" {
	  name = "Custom Lifecycle"
	  description = "Custom lifecycle for channel"
	}

	resource "octopusdeploy_project_group" "test_project_group" {
	  name = "Test Project Group"
	  description = "Test project group for channel migration"
	}

	resource "octopusdeploy_tag_set" "test_tagset" {
	  name = "test-tagset"
	  description = "Test tagset for channel"
	}

	resource "octopusdeploy_tag" "test_tag1" {
	  name = "tag1"
	  color = "#ff0000"
	  tag_set_id = octopusdeploy_tag_set.test_tagset.id
	}

	resource "octopusdeploy_tag" "test_tag2" {
	  name = "tag2"
	  color = "#00ff00"
	  tag_set_id = octopusdeploy_tag_set.test_tagset.id
	}

	resource "octopusdeploy_project" "test_project" {
	  lifecycle_id     = octopusdeploy_lifecycle.test_lifecycle.id
	  name             = "Test Project"
	  description      = "Test project for channel migration"
	  project_group_id = octopusdeploy_project_group.test_project_group.id
	}

	resource "octopusdeploy_channel" "test_channel" {
	  name         = "Test Channel"
	  description  = "Test channel for migration"
	  project_id   = octopusdeploy_project.test_project.id
	  lifecycle_id = octopusdeploy_lifecycle.custom_lifecycle.id
	  is_default   = false
	  tenant_tags  = [octopusdeploy_tag.test_tag1.canonical_tag_name, octopusdeploy_tag.test_tag2.canonical_tag_name]
	}`)
}

func updatedChannelConfig(suffix string) string {
	return strings.NewReplacer(
		"Test Lifecycle", "Test Lifecycle "+suffix,
		"Custom Lifecycle", "Custom Lifecycle "+suffix,
		"Test Project Group", "Test Project Group "+suffix,
		"test-tagset", "test-tagset-"+suffix,
		"\"Test Project\"", "\"Test Project "+suffix+"\"",
	).Replace(`
	resource "octopusdeploy_lifecycle" "test_lifecycle" {
	  name = "Test Lifecycle"
	  description = "Test lifecycle for channel migration"
	}

	resource "octopusdeploy_lifecycle" "custom_lifecycle" {
	  name = "Custom Lifecycle"
	  description = "Custom lifecycle for channel"
	}

	resource "octopusdeploy_project_group" "test_project_group" {
	  name = "Test Project Group"
	  description = "Test project group for channel migration"
	}

	resource "octopusdeploy_tag_set" "test_tagset" {
	  name = "test-tagset"
	  description = "Test tagset for channel"
	}

	resource "octopusdeploy_tag" "test_tag1" {
	  name = "tag1"
	  color = "#ff0000"
	  tag_set_id = octopusdeploy_tag_set.test_tagset.id
	}

	resource "octopusdeploy_tag" "test_tag2" {
	  name = "tag2"
	  color = "#00ff00"
	  tag_set_id = octopusdeploy_tag_set.test_tagset.id
	}

	resource "octopusdeploy_tag" "test_tag3" {
	  name = "tag3"
	  color = "#0000ff"
	  tag_set_id = octopusdeploy_tag_set.test_tagset.id
	}

	resource "octopusdeploy_project" "test_project" {
	  lifecycle_id     = octopusdeploy_lifecycle.test_lifecycle.id
	  name             = "Test Project"
	  description      = "Test project for channel migration"
	  project_group_id = octopusdeploy_project_group.test_project_group.id
	}

	resource "octopusdeploy_channel" "test_channel" {
	  name         = "Updated Test Channel"
	  description  = "Updated test channel for migration"
	  project_id   = octopusdeploy_project.test_project.id
	  lifecycle_id = octopusdeploy_lifecycle.custom_lifecycle.id
	  is_default   = false
	  tenant_tags  = [octopusdeploy_tag.test_tag1.canonical_tag_name, octopusdeploy_tag.test_tag3.canonical_tag_name]
	  custom_field_definitions = [
	    {
	      field_name  = "MyField"
	      description = "A custom field"
	    }
	  ]
	}`)
}

func testChannelUpdated(t *testing.T, suffix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		channelId := s.RootModule().Resources["octopusdeploy_channel.test_channel"].Primary.ID
		channel, err := channels.GetByID(octoClient, octoClient.GetSpaceID(), channelId)
		if err != nil {
			return fmt.Errorf("failed to retrieve channel by ID: %s", err)
		}

		projectID := s.RootModule().Resources["octopusdeploy_project.test_project"].Primary.ID
		lifecycleID := s.RootModule().Resources["octopusdeploy_lifecycle.custom_lifecycle"].Primary.ID

		assert.NotEmpty(t, channel.GetID(), "Channel ID should not be empty")
		assert.Equal(t, "Updated Test Channel", channel.Name, "Channel name did not match expected value")
		assert.Equal(t, "Updated test channel for migration", channel.Description, "Channel description did not match expected value")
		assert.Equal(t, projectID, channel.ProjectID, "Project ID did not match expected value")
		assert.Equal(t, lifecycleID, channel.LifecycleID, "Lifecycle ID did not match expected value")
		assert.False(t, channel.IsDefault, "Channel should not be default")

		expectedTenantTags := []string{"test-tagset-" + suffix + "/tag1", "test-tagset-" + suffix + "/tag3"}
		assert.ElementsMatch(t, expectedTenantTags, channel.TenantTags, "Tenant tags should match expected values")

		assert.Len(t, channel.CustomFieldDefinitions, 1, "Channel should have one custom field definition")
		assert.Equal(t, "MyField", channel.CustomFieldDefinitions[0].FieldName, "Custom field name did not match expected value")
		assert.Equal(t, "A custom field", channel.CustomFieldDefinitions[0].Description, "Custom field description did not match expected value")

		return nil
	}
}

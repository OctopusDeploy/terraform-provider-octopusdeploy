package octopusdeploy_framework

import (
	"fmt"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/spaces"
	"strconv"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/environments"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccOctopusDeployEnvironmentBasic(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_environment." + localName

	allowDynamicInfrastructure := false
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	sortOrder := acctest.RandIntRange(1, 10) // 0 on create means "server assigns"
	useGuidedFailure := false

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccEnvironmentCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccEnvironmentExists(prefix),
					resource.TestCheckResourceAttr(prefix, "allow_dynamic_infrastructure", strconv.FormatBool(allowDynamicInfrastructure)),
					resource.TestCheckResourceAttr(prefix, "description", description),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "sort_order", strconv.Itoa(sortOrder)),
					resource.TestCheckResourceAttr(prefix, "use_guided_failure", strconv.FormatBool(useGuidedFailure)),
				),
				Config: testAccEnvironment(localName, name, description, allowDynamicInfrastructure, sortOrder, useGuidedFailure),
			},
			{
				// Import used to leave allow_dynamic_infrastructure and use_guided_failure unset.
				ResourceName:      prefix,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func TestAccOctopusDeployEnvironmentMinimum(t *testing.T) {
	allowDynamicInfrastructure := false
	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	resourceName := "octopusdeploy_environment." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	sortOrder := acctest.RandIntRange(1, 10) // 0 on create means "server assigns"
	useGuidedFailure := false

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccEnvironmentCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccEnvironmentExists(resourceName),
					resource.TestCheckResourceAttr(resourceName, "name", name),
				),
				Config: testAccEnvironment(localName, name, description, allowDynamicInfrastructure, sortOrder, useGuidedFailure),
			},
		},
	})
}

func TestAccOctopusDeployEnvironmentReplacement(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	spaceResourceName := "octopusdeploy_space." + localName
	environmentResourceName := "octopusdeploy_environment." + localName
	clientSpaceId := octoClient.GetSpaceID()

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccEnvironmentAndSpaceCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccEnvironmentWithSpace(localName, ""),
				Check: resource.ComposeTestCheckFunc(
					testAccEnvironmentExistsInSpace(environmentResourceName, spaceResourceName),
				),
			},
			{
				Config: testAccEnvironmentWithSpace(localName, clientSpaceId),
				Check: resource.ComposeTestCheckFunc(
					testAccEnvironmentExistsInSpace(environmentResourceName, ""),
					resource.TestCheckResourceAttr(environmentResourceName, "space_id", clientSpaceId),
				),
			},
		},
	})
}

func TestAccOctopusDeployEnvironmentTagsAndExtensionSettings(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_environment." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	config := func(environmentAttributes string) string {
		return space.ProviderConfig() + fmt.Sprintf(`
			resource "octopusdeploy_tag_set" "tier" {
				name   = "Tier"
				scopes = ["Environment"]
			}

			resource "octopusdeploy_tag" "gold" {
				name       = "Gold"
				color      = "#6e6e6e"
				tag_set_id = octopusdeploy_tag_set.tier.id
			}

			resource "octopusdeploy_tag" "silver" {
				name       = "Silver"
				color      = "#6e6e6e"
				tag_set_id = octopusdeploy_tag_set.tier.id
			}

			resource "octopusdeploy_environment" "%s" {
				name = "%s"
				%s
			}`, localName, name, environmentAttributes)
	}
	extensionSettings := func(jiraType string, enabled bool) string {
		return fmt.Sprintf(`
				jira_extension_settings {
					environment_type = "%s"
				}

				jira_service_management_extension_settings {
					is_enabled = %v
				}

				servicenow_extension_settings {
					is_enabled = %v
				}`, jiraType, enabled, enabled)
	}
	checkOnServer := func(tags []string, extensionCount int) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			env, err := environments.GetByID(space.Client, space.ID, s.RootModule().Resources[prefix].Primary.ID)
			if err != nil {
				return err
			}
			if fmt.Sprint(env.EnvironmentTags) != fmt.Sprint(tags) || len(env.ExtensionSettings) != extensionCount {
				return fmt.Errorf("environment on the server has tags %v and %d extension settings, want %v and %d",
					env.EnvironmentTags, len(env.ExtensionSettings), tags, extensionCount)
			}
			return nil
		}
	}

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccEnvironmentCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config(`environment_tags = [octopusdeploy_tag.gold.canonical_tag_name]` + extensionSettings("development", true)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "environment_tags.#", "1"),
					resource.TestCheckTypeSetElemAttr(prefix, "environment_tags.*", "Tier/Gold"),
					resource.TestCheckResourceAttr(prefix, "jira_extension_settings.0.environment_type", "development"),
					resource.TestCheckResourceAttr(prefix, "jira_service_management_extension_settings.0.is_enabled", "true"),
					resource.TestCheckResourceAttr(prefix, "servicenow_extension_settings.0.is_enabled", "true"),
					checkOnServer([]string{"Tier/Gold"}, 3),
				),
			},
			{
				Config: config(`environment_tags = [octopusdeploy_tag.silver.canonical_tag_name]` + extensionSettings("production", false)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "environment_tags.#", "1"),
					resource.TestCheckTypeSetElemAttr(prefix, "environment_tags.*", "Tier/Silver"),
					resource.TestCheckResourceAttr(prefix, "jira_extension_settings.0.environment_type", "production"),
					resource.TestCheckResourceAttr(prefix, "jira_service_management_extension_settings.0.is_enabled", "false"),
					resource.TestCheckResourceAttr(prefix, "servicenow_extension_settings.0.is_enabled", "false"),
					checkOnServer([]string{"Tier/Silver"}, 3),
				),
			},
			{
				ResourceName:      prefix,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: config(`environment_tags = []`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "environment_tags.#", "0"),
					resource.TestCheckResourceAttr(prefix, "jira_extension_settings.#", "0"),
					resource.TestCheckResourceAttr(prefix, "jira_service_management_extension_settings.#", "0"),
					resource.TestCheckResourceAttr(prefix, "servicenow_extension_settings.#", "0"),
					checkOnServer([]string{}, 0),
				),
			},
		},
	})
}

func TestAccOctopusDeployEnvironmentSlug(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_environment." + localName
	config := func(slug string) string {
		return space.ProviderConfig() + fmt.Sprintf(`
			resource "octopusdeploy_environment" "%s" {
				name = "Slug Test"
				%s
			}`, localName, slug)
	}
	checkOnServer := func(slug string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			env, err := environments.GetByID(space.Client, space.ID, s.RootModule().Resources[prefix].Primary.ID)
			if err != nil {
				return err
			}
			if env.Slug != slug {
				return fmt.Errorf("slug on the server = %q, want %q", env.Slug, slug)
			}
			return nil
		}
	}

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccEnvironmentCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config(`slug = "custom-slug"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "slug", "custom-slug"),
					checkOnServer("custom-slug"),
				),
			},
			{
				Config: config(`slug = "custom-slug-changed"`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "slug", "custom-slug-changed"),
					checkOnServer("custom-slug-changed"),
				),
			},
			{
				ResourceName:      prefix,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				// Removing slug from config keeps the server value.
				Config: config(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "slug", "custom-slug-changed"),
					checkOnServer("custom-slug-changed"),
				),
			},
		},
	})
}

func testAccEnvironment(localName string, name string, description string, allowDynamicInfrastructure bool, sortOrder int, useGuidedFailure bool) string {
	return fmt.Sprintf(`resource "octopusdeploy_environment" "%s" {
		allow_dynamic_infrastructure = "%v"
		description                  = "%s"
		name                         = "%s"
		sort_order                   = %v
		use_guided_failure           = "%v"
	}`, localName, allowDynamicInfrastructure, description, name, sortOrder, useGuidedFailure)
}

func testAccEnvironmentExists(prefix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		environmentID := s.RootModule().Resources[prefix].Primary.ID
		if _, err := environments.GetByID(octoClient, octoClient.GetSpaceID(), environmentID); err != nil {
			return err
		}

		return nil
	}
}

func testAccEnvironmentCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_environment" {
			continue
		}

		if environment, err := environments.GetByID(octoClient, octoClient.GetSpaceID(), rs.Primary.ID); err == nil {
			return fmt.Errorf("environment (%s) still exists", environment.GetID())
		}
	}

	return nil
}

func testAccEnvironmentWithSpace(localName string, spaceId string) string {
	environmentSpaceId := "octopusdeploy_space." + localName + ".id"
	if spaceId != "" {
		environmentSpaceId = fmt.Sprintf(`"%s"`, spaceId)
	}

	return fmt.Sprintf(`
		resource "octopusdeploy_space" "%[1]s" {
			name                        = "Replacement Space"
			description                 = "A space for environment replacement."
			space_managers_teams        = ["teams-everyone"]
		}

		resource "octopusdeploy_environment" "%[1]s" {
			name		= "Replacement"
			description	= "Replacement environment"
			space_id	= %s
		}
		`,
		localName,
		environmentSpaceId,
	)
}

func testAccEnvironmentExistsInSpace(environmentResource string, spaceResource string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		spaceId := octoClient.GetSpaceID()
		if spaceResource != "" {
			spaceId = s.RootModule().Resources[spaceResource].Primary.ID
		}

		environmentID := s.RootModule().Resources[environmentResource].Primary.ID
		if _, err := environments.GetByID(octoClient, spaceId, environmentID); err != nil {
			return err
		}

		return nil
	}
}

func testAccEnvironmentAndSpaceCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type == "octopusdeploy_environment" {
			if environment, err := environments.GetByID(octoClient, octoClient.GetSpaceID(), rs.Primary.ID); err == nil {
				return fmt.Errorf("environment (%s) still exists", environment.GetID())
			}
		}

		if rs.Type == "octopusdeploy_space" {
			if space, err := spaces.GetByID(octoClient, rs.Primary.ID); err == nil {
				return fmt.Errorf("space (%s) still exists", space.GetID())
			}
		}
	}

	return nil
}

package octopusdeploy_framework

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The project template features behind feature toggles that are off by default. These tests skip on servers without
// them, which includes the server CI runs.
var platformHubProjectTemplateToggles = []string{
	"project-template-lifecycles",
	"project-templates-managed-lifecycles-and-channels",
	"flexible-project-templates",
	"retiring-templates-and-policies",
}

func platformHubProjectTemplateLifecycleHCL(template platformHubProjectTemplateTestConfig, description string) string {
	return fmt.Sprintf(`
resource "octopusdeploy_platform_hub_project_template_lifecycle" "fast" {
  git_ref       = %[1]s.git_ref
  template_slug = octopusdeploy_platform_hub_project_template_parameters.%[2]s.template_slug
  name          = "Fast track"
  slug          = "fast-track"
  description   = %[3]q
  release_retention_policy = { should_keep_forever = false, quantity_to_keep = 3, unit = "Items" }
  phases = [
    { name = "Everywhere", manual_environments = ["Environments"] },
  ]
}

resource "octopusdeploy_platform_hub_project_template_channel" "hotfix" {
  git_ref        = %[1]s.git_ref
  template_slug  = %[1]s.slug
  name           = "Hotfix"
  description    = %[3]q
  lifecycle_slug = octopusdeploy_platform_hub_project_template_lifecycle.fast.slug
}
`, template.address(), template.localName, description)
}

// Authors a template that manages channels and lifecycles, with a slot in its process, publishes it, creates a project
// from it and destroys everything, which deletes the template through the server's delete.
func TestAccPlatformHubProjectTemplateManagedChannelsAndLifecycles(t *testing.T) {
	t.Parallel()
	requirePlatformHubFeatureToggles(t, platformHubProjectTemplateToggles...)
	branch := usePlatformHubGitea(t)
	space := NewTestSpace(t)
	workerPoolID := defaultWorkerPoolID(t, space.ID)

	template := newPlatformHubProjectTemplateTestConfig(branch)
	template.slot = true
	withLifecycle := template
	withLifecycle.extra = "  lifecycle_slug = \"fast-track\"\n"

	address := template.address()
	lifecycleAddress := "octopusdeploy_platform_hub_project_template_lifecycle.fast"
	channelAddress := "octopusdeploy_platform_hub_project_template_channel.hotfix"
	projectAddress := "octopusdeploy_project.templated"

	first := template.hcl() + platformHubProjectTemplateLifecycleHCL(template, "Straight through")
	second := withLifecycle.hcl() + platformHubProjectTemplateLifecycleHCL(template, "Urgent fixes")
	consumer := strings.Replace(platformHubProjectTemplateConsumerHCL(template, space, workerPoolID, []string{"1.0.0"}, "1.x", "hi there", "fast-track"),
		"depends_on = [\n    octopusdeploy_platform_hub_project_template_process", "depends_on = [\n    octopusdeploy_platform_hub_project_template_channel.hotfix,\n    octopusdeploy_platform_hub_project_template_process", 1)
	var slug string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		CheckDestroy: func(*terraform.State) error {
			if slug == "" {
				return nil
			}
			err := sendAPIJSON(http.MethodGet, platformHubProjectTemplateAPIPath(branch, slug), nil, nil)
			if err == nil || !strings.Contains(err.Error(), "returned 404") {
				return fmt.Errorf("expected project template %s to be deleted from %s: %v", slug, branch, err)
			}
			var versions struct{ ProjectTemplateVersions []any }
			if err := sendAPIJSON(http.MethodGet, "/api/platformhub/projecttemplates/"+url.PathEscape(slug)+"/versions?skip=0&take=10", nil, &versions); err != nil {
				return err
			}
			if len(versions.ProjectTemplateVersions) != 0 {
				return fmt.Errorf("expected the versions published from %s to be deleted with the template, got %d", branch, len(versions.ProjectTemplateVersions))
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: first,
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						var err error
						slug, err = platformHubProcessTemplateSlug(s, address)
						return err
					},
					resource.TestCheckResourceAttr(address, "manage_channels_and_lifecycles", "true"),
					resource.TestCheckResourceAttr(address, "lifecycle_slug", "default"),
					resource.TestCheckResourceAttr(template.partAddress("process"), "elements.#", "2"),
					resource.TestCheckResourceAttr(template.partAddress("process"), "elements.1.slot.name", "App steps"),
					resource.TestCheckResourceAttr(template.partAddress("process"), "elements.1.slot.slug", "app-steps"),
					resource.TestCheckResourceAttr(lifecycleAddress, "slug", "fast-track"),
					resource.TestCheckResourceAttr(lifecycleAddress, "phases.0.manual_environments.0", "Environments"),
					resource.TestCheckResourceAttr(lifecycleAddress, "release_retention_policy.quantity_to_keep", "3"),
					resource.TestCheckResourceAttr(lifecycleAddress, "tentacle_retention_policy.should_keep_forever", "true"),
					resource.TestMatchResourceAttr(lifecycleAddress, "id", regexp.MustCompile("^"+branch+":tf-[a-z]+:fast-track$")),
					resource.TestCheckResourceAttr(channelAddress, "slug", "hotfix"),
					resource.TestCheckResourceAttr(channelAddress, "lifecycle_slug", "fast-track"),
					resource.TestCheckResourceAttr(channelAddress, "is_default", "false"),
				),
			},
			{
				Config: second,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(lifecycleAddress, plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(channelAddress, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "lifecycle_slug", "fast-track"),
					resource.TestCheckResourceAttr(lifecycleAddress, "description", "Urgent fixes"),
					resource.TestCheckResourceAttr(channelAddress, "description", "Urgent fixes"),
				),
			},
			{
				ResourceName:            lifecycleAddress,
				ImportState:             true,
				ImportStateIdFunc:       func(*terraform.State) (string, error) { return branch + ":" + slug + ":fast-track", nil },
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"change_description"},
			},
			{
				ResourceName:            channelAddress,
				ImportState:             true,
				ImportStateIdFunc:       func(*terraform.State) (string, error) { return branch + ":" + slug + ":hotfix", nil },
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"change_description"},
			},
			{
				Config: second + consumer,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(projectAddress, "project_template.managed_channels_and_lifecycles", "true"),
					resource.TestCheckResourceAttr(projectAddress, "lifecycle_id", "fast-track"),
					resource.TestCheckResourceAttr("octopusdeploy_project_template_parameter_values.values", "values.Greeting", "hi there"),
				),
			},
			{
				Config:   second + consumer,
				PlanOnly: true,
			},
		},
	})
}

// Octopus will not delete a shared template, and Terraform does not unshare it: destroy fails until it is unshared.
func TestAccPlatformHubProjectTemplateDestroyWhileShared(t *testing.T) {
	t.Parallel()
	requirePlatformHubFeatureToggles(t, "retiring-templates-and-policies")
	branch := usePlatformHubGitea(t)
	space := NewTestSpace(t)

	config := fmt.Sprintf(`
resource "octopusdeploy_platform_hub_project_template" "shared" {
  git_ref = %q
  name    = "tf %s"
}
`, branch, acctest.RandStringFromCharSet(16, acctest.CharSetAlpha))
	address := "octopusdeploy_platform_hub_project_template.shared"
	var slug string
	share := func(spaceIDs []string) error {
		return sendAPIJSON(http.MethodPost, platformHubProjectTemplateAPIPath(branch, slug)+"/share",
			map[string]any{"GitRef": branch, "Slug": slug, "IndividuallySharedSpaceIds": spaceIDs, "ShareToAllSpaces": false}, nil)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		CheckDestroy: func(*terraform.State) error {
			err := sendAPIJSON(http.MethodGet, platformHubProjectTemplateAPIPath(branch, slug), nil, nil)
			if err == nil || !strings.Contains(err.Error(), "returned 404") {
				return fmt.Errorf("expected project template %s to be deleted from %s: %v", slug, branch, err)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: func(s *terraform.State) error {
					var err error
					if slug, err = platformHubProcessTemplateSlug(s, address); err != nil {
						return err
					}
					return share([]string{space.ID})
				},
			},
			{
				Config:      config,
				Destroy:     true,
				ExpectError: regexp.MustCompile(`must\s+be\s+unshared\s+before\s+being\s+deleted`),
			},
			{
				// The failed destroy did not unshare the template.
				PreConfig: func() {
					sharing, err := readPlatformHubProjectTemplateSharing(slug)
					if err != nil {
						t.Fatal(err)
					}
					if len(sharing.IndividuallySharedSpaceIds) != 1 {
						t.Fatalf("expected the template to stay shared after the failed destroy, got %+v", sharing)
					}
					if err := share([]string{}); err != nil {
						t.Fatal(err)
					}
				},
				Config:  config,
				Destroy: true,
			},
		},
	})
}

func readPlatformHubProjectTemplateSharing(slug string) (platformHubProcessTemplateSharing, error) {
	var sharing platformHubProcessTemplateSharing
	err := sendAPIJSON(http.MethodGet, "/api/platformhub/projecttemplates/"+url.PathEscape(slug)+"/share", nil, &sharing)
	return sharing, err
}

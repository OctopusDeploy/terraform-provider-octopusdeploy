package octopusdeploy_framework

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// platformHubProjectTemplateConsumerHCL publishes versions of a template, shares it with a space and creates a project
// from it with parameter values.
func platformHubProjectTemplateConsumerHCL(template platformHubProjectTemplateTestConfig, space *TestSpace, workerPoolID string, versions []string, versionMask string, greeting string, lifecycleID string) string {
	dependsOn := fmt.Sprintf(`[
    octopusdeploy_platform_hub_project_template_process.%[1]s,
    octopusdeploy_platform_hub_project_template_variables.%[1]s,
    octopusdeploy_platform_hub_project_template_sensitive_variables.%[1]s,
  ]`, template.localName)

	hcl := ""
	previous := ""
	for i, version := range versions {
		dependency := dependsOn
		if previous != "" {
			dependency = fmt.Sprintf("[octopusdeploy_platform_hub_project_template_version.v%d]", i-1)
		}
		hcl += fmt.Sprintf(`
resource "octopusdeploy_platform_hub_project_template_version" "v%d" {
  git_ref    = %s.git_ref
  slug       = %s.slug
  version    = %q
  depends_on = %s
}
`, i, template.address(), template.address(), version, dependency)
		previous = version
	}

	return hcl + fmt.Sprintf(`
resource "octopusdeploy_platform_hub_project_template_share" "share" {
  git_ref   = %[1]s.git_ref
  slug      = %[1]s.slug
  space_ids = [%[2]q]
}

resource "octopusdeploy_environment" "environment" {
  space_id = %[2]q
  name     = "tf-%[3]s"
}

resource "octopusdeploy_project" "templated" {
  space_id         = %[2]q
  name             = "tf-%[3]s"
  lifecycle_id     = %[4]q
  project_group_id = %[5]q
  project_template = {
    slug         = %[1]s.slug
    version_mask = %[6]q
  }
  depends_on = [octopusdeploy_platform_hub_project_template_version.v%[7]d, octopusdeploy_platform_hub_project_template_share.share]
}

resource "octopusdeploy_project_template_parameter_values" "values" {
  space_id   = %[2]q
  project_id = octopusdeploy_project.templated.id
  values = {
    Greeting     = %[8]q
    Environments = octopusdeploy_environment.environment.id
    Pool         = %[9]q
  }
  sensitive_values = {
    Secret = "pssst"
  }
}
`, template.address(), space.ID, acctest.RandStringFromCharSet(12, acctest.CharSetAlpha), lifecycleID, space.ProjectGroupID, versionMask, len(versions)-1, greeting, workerPoolID)
}

// defaultWorkerPoolID returns the ID of a space's default worker pool.
func defaultWorkerPoolID(t *testing.T, spaceID string) string {
	t.Helper()
	var pools []struct {
		Id        string
		IsDefault bool
	}
	if err := sendAPIJSON(http.MethodGet, "/api/"+spaceID+"/workerpools/all", nil, &pools); err != nil {
		t.Fatalf("reading worker pools of %s: %s", spaceID, err)
	}
	for _, pool := range pools {
		if pool.IsDefault {
			return pool.Id
		}
	}
	t.Fatalf("space %s has no default worker pool", spaceID)
	return ""
}

// Publishes a template, shares it with a space, creates a project from it and sets the project's parameter values,
// then moves the project to a newer version in place.
func TestAccProjectTemplateParameterValues(t *testing.T) {
	t.Parallel()
	branch := usePlatformHubGitea(t)
	space := NewTestSpace(t)
	workerPoolID := defaultWorkerPoolID(t, space.ID)

	template := newPlatformHubProjectTemplateTestConfig(branch)
	if platformHubFeatureToggleEnabled(t, "project-templates-managed-lifecycles-and-channels") {
		// The project gets its lifecycle from the template, so this test uses a template that does not manage them.
		template.extra = "  manage_channels_and_lifecycles = false\n"
	}
	projectAddress := "octopusdeploy_project.templated"
	valuesAddress := "octopusdeploy_project_template_parameter_values.values"

	first := template.hcl() + platformHubProjectTemplateConsumerHCL(template, space, workerPoolID, []string{"1.0.0"}, "1.x", "hi there", space.LifecycleID)
	second := template.hcl() + platformHubProjectTemplateConsumerHCL(template, space, workerPoolID, []string{"1.0.0", "1.1.0"}, "1.1.x", "hello again", space.LifecycleID)
	var projectID, slug string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		CheckDestroy: func(*terraform.State) error {
			if err := sendAPIJSON(http.MethodGet, "/api/"+space.ID+"/projects/"+projectID, nil, nil); err == nil {
				return fmt.Errorf("project %s still exists", projectID)
			}
			var sharing platformHubProcessTemplateSharing
			if err := sendAPIJSON(http.MethodGet, "/api/platformhub/projecttemplates/"+url.PathEscape(slug)+"/share", nil, &sharing); err != nil {
				return err
			}
			if len(sharing.IndividuallySharedSpaceIds) > 0 || sharing.SharedToAllSpaces {
				return fmt.Errorf("project template %s is still shared: %+v", slug, sharing)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: first,
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						attributes, err := stateAttributes(s, projectAddress)
						if err != nil {
							return err
						}
						projectID = attributes["id"]
						slug, err = platformHubProcessTemplateSlug(s, template.address())
						return err
					},
					resource.TestCheckResourceAttr("octopusdeploy_platform_hub_project_template_version.v0", "is_pre_release", "false"),
					resource.TestMatchResourceAttr("octopusdeploy_platform_hub_project_template_version.v0", "version_id", regexp.MustCompile(`^ProjectTemplateVersions-\d+$`)),
					resource.TestCheckResourceAttrPair(projectAddress, "project_template.slug", template.address(), "slug"),
					resource.TestCheckResourceAttr(projectAddress, "project_template.version_mask", "1.x"),
					resource.TestCheckResourceAttr(projectAddress, "project_template.is_shared", "true"),
					resource.TestCheckResourceAttr(projectAddress, "project_template.managed_channels_and_lifecycles", "false"),
					resource.TestCheckResourceAttrPair(valuesAddress, "id", projectAddress, "id"),
					resource.TestCheckResourceAttr(valuesAddress, "values.Greeting", "hi there"),
					resource.TestCheckResourceAttrPair(valuesAddress, "values.Environments", "octopusdeploy_environment.environment", "id"),
					resource.TestCheckResourceAttr(valuesAddress, "values.Pool", workerPoolID),
					resource.TestCheckResourceAttr(valuesAddress, "sensitive_values.Secret", "pssst"),
					func(*terraform.State) error {
						var summary struct{ Version string }
						if err := sendAPIJSON(http.MethodGet, "/api/"+space.ID+"/projects/"+projectID+"/template/summary", nil, &summary); err != nil {
							return err
						}
						if summary.Version != "1.0.0" {
							return fmt.Errorf("project uses template version %s, want 1.0.0", summary.Version)
						}
						return nil
					},
				),
			},
			{
				// A newer version and a narrower mask move the project in place.
				Config: second,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(projectAddress, plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(valuesAddress, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(projectAddress, "project_template.version_mask", "1.1.x"),
					resource.TestCheckResourceAttr(valuesAddress, "values.Greeting", "hello again"),
					func(*terraform.State) error {
						var summary struct{ Version string }
						if err := sendAPIJSON(http.MethodGet, "/api/"+space.ID+"/projects/"+projectID+"/template/summary", nil, &summary); err != nil {
							return err
						}
						if summary.Version != "1.1.0" {
							return fmt.Errorf("project uses template version %s, want 1.1.0", summary.Version)
						}
						return nil
					},
				),
			},
			{
				ResourceName:            valuesAddress,
				ImportState:             true,
				ImportStateIdFunc:       func(*terraform.State) (string, error) { return space.ID + ":" + projectID, nil },
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"sensitive_values.%", "sensitive_values.Secret"},
			},
			{
				ResourceName:      "octopusdeploy_platform_hub_project_template_version.v1",
				ImportState:       true,
				ImportStateIdFunc: func(*terraform.State) (string, error) { return branch + ":" + slug + ":1.1.0", nil },
				ImportStateVerify: true,
			},
			{
				ResourceName:      "octopusdeploy_platform_hub_project_template_share.share",
				ImportState:       true,
				ImportStateIdFunc: func(*terraform.State) (string, error) { return branch + ":" + slug, nil },
				ImportStateVerify: true,
			},
			{
				Config:   second,
				PlanOnly: true,
			},
		},
	})
}

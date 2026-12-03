package octopusdeploy_framework

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func platformHubProcessTemplateVersionHCL(template platformHubProcessTemplateTestConfig, localName string, version string) string {
	return fmt.Sprintf(`
resource "octopusdeploy_platform_hub_process_template_version" "%s" {
  git_ref = %s.git_ref
  slug    = %s.slug
  version = %q
}
`, localName, template.address(), template.address(), version)
}

func platformHubProcessTemplateShareHCL(template platformHubProcessTemplateTestConfig, sharing string) string {
	return fmt.Sprintf(`
resource "octopusdeploy_platform_hub_process_template_share" "share" {
  git_ref = %s.git_ref
  slug    = %s.slug
%s
}
`, template.address(), template.address(), sharing)
}

func platformHubProcessTemplateVersions(slug string) ([]string, error) {
	var versions []struct{ Version string }
	if err := sendAPIJSON(http.MethodGet, "/api/platformhub/processtemplates/"+url.PathEscape(slug)+"/versions", nil, &versions); err != nil {
		return nil, err
	}
	result := make([]string, 0, len(versions))
	for _, version := range versions {
		result = append(result, version.Version)
	}
	slices.Sort(result)
	return result, nil
}

// Publishes versions, shares the template with a space, then all spaces, then unshares it. Destroying the template
// deletes its file, and the versions published from the branch only with the retiring-templates-and-policies toggle.
func TestAccPlatformHubProcessTemplateVersionAndShare(t *testing.T) {
	t.Parallel()
	branch := usePlatformHubGitea(t)
	space := NewTestSpace(t)

	template := newPlatformHubProcessTemplateTestConfig(branch)
	versionAddress := "octopusdeploy_platform_hub_process_template_version.release"
	preReleaseAddress := "octopusdeploy_platform_hub_process_template_version.prerelease"
	partialAddress := "octopusdeploy_platform_hub_process_template_version.partial"
	shareAddress := "octopusdeploy_platform_hub_process_template_share.share"

	release := platformHubProcessTemplateVersionHCL(template, "release", "1.0.0")
	preRelease := platformHubProcessTemplateVersionHCL(template, "prerelease", "1.1.0-beta.1")
	partial := platformHubProcessTemplateVersionHCL(template, "partial", "1.2")
	var slug string
	remainingVersions := []string{"1.0.0", "1.1.0-beta.1", "1.2.0"}
	if platformHubRetiringEnabled(t) {
		remainingVersions = []string{}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		CheckDestroy: func(*terraform.State) error {
			err := sendAPIJSON(http.MethodGet, platformHubProcessTemplateAPIPath(branch, slug), nil, nil)
			if err == nil || !strings.Contains(err.Error(), "returned 404") {
				return fmt.Errorf("expected process template %s to be deleted from %s: %v", slug, branch, err)
			}
			versions, err := platformHubProcessTemplateVersions(slug)
			if err != nil {
				return err
			}
			if want := remainingVersions; !slices.Equal(versions, want) {
				return fmt.Errorf("versions of %s after destroy are %v, want %v", slug, versions, want)
			}
			return testPlatformHubProcessTemplateSharing(&slug, nil, false)(nil)
		},
		Steps: []resource.TestStep{
			{
				Config: template.hcl() + release + platformHubProcessTemplateShareHCL(template, fmt.Sprintf("  space_ids = [%q]", space.ID)),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						var err error
						slug, err = platformHubProcessTemplateSlug(s, template.address())
						return err
					},
					resource.TestCheckResourceAttrPair(versionAddress, "slug", template.address(), "slug"),
					resource.TestCheckResourceAttr(versionAddress, "git_ref", branch),
					resource.TestCheckResourceAttr(versionAddress, "is_pre_release", "false"),
					resource.TestMatchResourceAttr(versionAddress, "version_id", regexp.MustCompile(`^ProcessTemplateVersions-\d+$`)),
					resource.TestMatchResourceAttr(versionAddress, "git_commit", regexp.MustCompile(`^[0-9a-f]{40}$`)),
					resource.TestCheckResourceAttrSet(versionAddress, "published_date"),
					resource.TestCheckResourceAttrPair(shareAddress, "id", template.address(), "slug"),
					resource.TestCheckResourceAttr(shareAddress, "space_ids.#", "1"),
					resource.TestCheckResourceAttr(shareAddress, "share_with_all_spaces", "false"),
					testPlatformHubProcessTemplateSharing(&slug, []string{space.ID}, false),
				),
			},
			{
				Config: template.hcl() + release + preRelease + platformHubProcessTemplateShareHCL(template, "  share_with_all_spaces = true"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(shareAddress, plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(versionAddress, plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(preReleaseAddress, "is_pre_release", "true"),
					resource.TestCheckResourceAttr(shareAddress, "space_ids.#", "0"),
					resource.TestCheckResourceAttr(shareAddress, "share_with_all_spaces", "true"),
					testPlatformHubProcessTemplateSharing(&slug, nil, true),
				),
			},
			{
				ResourceName: versionAddress,
				ImportState:  true,
				ImportStateIdFunc: func(*terraform.State) (string, error) {
					return branch + ":" + slug + ":1.0.0", nil
				},
				ImportStateVerify: true,
			},
			{
				ResourceName: shareAddress,
				ImportState:  true,
				ImportStateIdFunc: func(*terraform.State) (string, error) {
					return branch + ":" + slug, nil
				},
				ImportStateVerify: true,
			},
			{
				// Removing the share unshares the template. Octopus publishes 1.2 as 1.2.0, which is not a change.
				Config: template.hcl() + release + preRelease + partial,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(partialAddress, "version", "1.2"),
					func(s *terraform.State) error {
						return resource.TestCheckResourceAttr(partialAddress, "id", branch+":"+slug+":1.2")(s)
					},
					testPlatformHubProcessTemplateSharing(&slug, nil, false),
				),
			},
			{
				Config:   template.hcl() + release + preRelease + partial,
				PlanOnly: true,
			},
		},
	})
}

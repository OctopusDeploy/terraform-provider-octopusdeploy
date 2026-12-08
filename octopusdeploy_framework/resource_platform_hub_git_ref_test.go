package octopusdeploy_framework

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Writing the same branch another way (main and refs/heads/main) updates the template in place. Changing to another
// branch replaces it, deleting it from the old branch, and replaces the version and share that use its slug.
func TestAccPlatformHubProcessTemplateGitRefChange(t *testing.T) {
	t.Parallel()
	oldBranch := usePlatformHubGitea(t)
	newBranch := usePlatformHubGiteaBranch(t)
	space := NewTestSpace(t)

	versionAddress := "octopusdeploy_platform_hub_process_template_version.release"
	shareAddress := "octopusdeploy_platform_hub_process_template_share.share"

	template := newPlatformHubProcessTemplateTestConfig(oldBranch)
	config := func(gitRef string, version string) string {
		template.gitRef = gitRef
		return template.hcl() +
			platformHubProcessTemplateVersionHCL(template, "release", version) +
			platformHubProcessTemplateShareHCL(template, fmt.Sprintf("  space_ids = [%q]", space.ID))
	}

	var slug string
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		CheckDestroy: func(*terraform.State) error {
			return testPlatformHubProcessTemplateNotOnBranch(newBranch, &slug)(nil)
		},
		Steps: []resource.TestStep{
			{
				Config: config(oldBranch, "1.0.0"),
				Check: func(s *terraform.State) error {
					var err error
					slug, err = platformHubProcessTemplateSlug(s, template.address())
					return err
				},
			},
			{
				// The same branch written in full is not a change of branch.
				Config: config("refs/heads/"+oldBranch, "1.0.0"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(template.address(), plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(versionAddress, plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(shareAddress, plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(template.address(), "git_ref", "refs/heads/"+oldBranch),
					func(s *terraform.State) error {
						return resource.TestCheckResourceAttr(template.address(), "slug", slug)(s)
					},
				),
			},
			{
				Config:   config("refs/heads/"+oldBranch, "1.0.0"),
				PlanOnly: true,
			},
			{
				// Another branch replaces the template and everything that uses its slug. The version number is bumped
				// because Octopus allows each number once per template across all branches, and without the
				// retiring-templates-and-policies toggle 1.0.0 stays in Octopus.
				Config: config(newBranch, "2.0.0"),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(template.address(), plancheck.ResourceActionDestroyBeforeCreate),
						plancheck.ExpectResourceAction(versionAddress, plancheck.ResourceActionDestroyBeforeCreate),
						plancheck.ExpectResourceAction(shareAddress, plancheck.ResourceActionDestroyBeforeCreate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(template.address(), "git_ref", newBranch),
					resource.TestCheckResourceAttr(versionAddress, "git_ref", newBranch),
					testPlatformHubProcessTemplateNotOnBranch(oldBranch, &slug),
					func(s *terraform.State) error {
						newSlug, err := platformHubProcessTemplateSlug(s, template.address())
						if err != nil {
							return err
						}
						slug = newSlug
						return sendAPIJSON(http.MethodGet, platformHubProcessTemplateAPIPath(newBranch, slug), nil, nil)
					},
					testPlatformHubProcessTemplateSharing(&slug, []string{space.ID}, false),
				),
			},
			{
				Config:   config(newBranch, "2.0.0"),
				PlanOnly: true,
			},
		},
	})
}

func testPlatformHubProcessTemplateNotOnBranch(branch string, slug *string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		err := sendAPIJSON(http.MethodGet, platformHubProcessTemplateAPIPath(branch, *slug), nil, nil)
		if err == nil || !strings.Contains(err.Error(), "returned 404") {
			return fmt.Errorf("expected process template %s to be deleted from %s: %v", *slug, branch, err)
		}
		return nil
	}
}

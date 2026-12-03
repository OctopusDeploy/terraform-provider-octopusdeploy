package octopusdeploy_framework

import (
	"fmt"
	"net/http"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

type platformHubPolicyVersionTestConfig struct {
	localName           string
	version             string
	isActive            *bool
	createBeforeDestroy bool
}

func (c platformHubPolicyVersionTestConfig) address() string {
	return "octopusdeploy_platform_hub_policy_version." + c.localName
}

func (c platformHubPolicyVersionTestConfig) hcl(policy platformHubPolicyTestConfig) string {
	optional := ""
	if c.isActive != nil {
		optional += fmt.Sprintf("  is_active = %t\n", *c.isActive)
	}
	if c.createBeforeDestroy {
		optional += "  lifecycle {\n    create_before_destroy = true\n  }\n"
	}
	return fmt.Sprintf(`
resource "octopusdeploy_platform_hub_policy_version" "%s" {
  git_ref = %s.git_ref
  slug    = %s.slug
  version = %q
%s}
`, c.localName, policy.address(), policy.address(), c.version, optional)
}

func TestAccPlatformHubPolicyVersionLifecycle(t *testing.T) {
	t.Parallel()
	branch := usePlatformHubGitea(t)

	policy := newPlatformHubPolicyTestConfig(branch)
	active, inactive := true, false
	first := platformHubPolicyVersionTestConfig{localName: "v" + acctest.RandStringFromCharSet(10, acctest.CharSetAlpha), version: "1.0.0"}
	firstActive := first
	firstActive.isActive = &active
	firstInactive := first
	firstInactive.isActive = &inactive
	address := first.address()

	// A new version replaces the old one: create_before_destroy activates it before the old one is deactivated.
	second := firstActive
	second.version = "1.1.0-beta.1"
	second.createBeforeDestroy = true
	firstActive.createBeforeDestroy = true

	older := second
	older.version = "1.0.1"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		CheckDestroy:             testPlatformHubPolicyVersionsDestroyed(t, policy.slug, []string{"1.0.0", "1.1.0-beta.1"}),
		Steps: []resource.TestStep{
			{
				Config: policy.hcl() + first.hcl(policy),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "id", branch+":"+policy.slug+":1.0.0"),
					resource.TestCheckResourceAttr(address, "git_ref", branch),
					resource.TestCheckResourceAttr(address, "is_active", "false"),
					resource.TestCheckResourceAttrSet(address, "git_commit"),
					resource.TestCheckResourceAttrSet(address, "published_date"),
					testPlatformHubPolicyVersionActive(policy.slug, "1.0.0", false),
				),
			},
			{
				Config: policy.hcl() + firstActive.hcl(policy),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "is_active", "true"),
					testPlatformHubPolicyVersionActive(policy.slug, "1.0.0", true),
				),
			},
			{
				ResourceName:      address,
				ImportState:       true,
				ImportStateId:     branch + ":" + policy.slug + ":1.0.0",
				ImportStateVerify: true,
			},
			{
				// Deactivated outside Terraform: the plan activates it again.
				PreConfig: func() {
					if err := sendAPIJSON(http.MethodPost, "/api/platformhub/policies/"+policy.slug+"/versions/1.0.0/modify-status", map[string]bool{"IsActive": false}, nil); err != nil {
						t.Fatalf("deactivating the version: %s", err)
					}
				},
				Config: policy.hcl() + firstActive.hcl(policy),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				Check: testPlatformHubPolicyVersionActive(policy.slug, "1.0.0", true),
			},
			{
				Config: policy.hcl() + firstInactive.hcl(policy),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "is_active", "false"),
					testPlatformHubPolicyVersionActive(policy.slug, "1.0.0", false),
				),
			},
			{
				Config: policy.hcl() + firstActive.hcl(policy),
				Check:  testPlatformHubPolicyVersionActive(policy.slug, "1.0.0", true),
			},
			{
				Config: policy.hcl() + second.hcl(policy),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionCreateBeforeDestroy)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "version", "1.1.0-beta.1"),
					resource.TestCheckResourceAttr(address, "is_active", "true"),
					testPlatformHubPolicyVersionActive(policy.slug, "1.1.0-beta.1", true),
					testPlatformHubPolicyVersionActive(policy.slug, "1.0.0", false),
				),
			},
			{
				// The server only publishes versions newer than the latest one.
				Config:      policy.hcl() + older.hcl(policy),
				ExpectError: regexp.MustCompile(`must\s+be\s+newer\s+than\s+the\s+latest\s+published\s+version`),
			},
		},
	})
}

func testPlatformHubPolicyVersionActive(slug string, version string, want bool) resource.TestCheckFunc {
	return func(*terraform.State) error {
		published, err := findPlatformHubPolicyVersion(octoClient, slug, version)
		if err != nil {
			return err
		}
		if published == nil {
			return fmt.Errorf("version %s of policy %s not found", version, slug)
		}
		if published.IsActivated() != want {
			return fmt.Errorf("version %s of policy %s: active is %t, want %t", version, slug, published.IsActivated(), want)
		}
		return nil
	}
}

// testPlatformHubPolicyVersionsDestroyed checks that destroy leaves the versions in Octopus, deactivated, or, with
// the retiring-templates-and-policies feature toggle, that Octopus deleted them with the policy.
func testPlatformHubPolicyVersionsDestroyed(t *testing.T, slug string, versions []string) resource.TestCheckFunc {
	retiring := platformHubRetiringEnabled(t)
	return func(s *terraform.State) error {
		for _, version := range versions {
			if retiring {
				published, err := findPlatformHubPolicyVersion(octoClient, slug, version)
				if err != nil {
					return err
				}
				if published != nil {
					return fmt.Errorf("version %s of policy %s remains after the policy was deleted", version, slug)
				}
				continue
			}
			if err := testPlatformHubPolicyVersionActive(slug, version, false)(s); err != nil {
				return err
			}
		}
		return nil
	}
}

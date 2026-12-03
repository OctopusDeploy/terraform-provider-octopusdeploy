package octopusdeploy_framework

import (
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubpolicies"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprocesstemplates"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The retiring-templates-and-policies feature toggle changes what Octopus deletes with a process template or policy.
// Tests of either behaviour skip on a server with the other.

const platformHubRetiringToggle = "retiring-templates-and-policies"

var (
	platformHubRetiringOnce         sync.Once
	platformHubRetiringEnabledValue bool
	platformHubRetiringErr          error
)

// platformHubRetiringEnabled reports whether the test server has the retiring-templates-and-policies feature toggle on.
func platformHubRetiringEnabled(t *testing.T) bool {
	t.Helper()
	platformHubRetiringOnce.Do(func() {
		var toggles struct {
			FeatureToggles []struct {
				Name      string
				IsEnabled bool
			}
		}
		platformHubRetiringErr = sendAPIJSON(http.MethodGet, "/api/configuration/feature-toggles?Name="+platformHubRetiringToggle, nil, &toggles)
		for _, toggle := range toggles.FeatureToggles {
			if toggle.Name == platformHubRetiringToggle {
				platformHubRetiringEnabledValue = toggle.IsEnabled
			}
		}
	})
	if platformHubRetiringErr != nil {
		t.Fatalf("reading the %s feature toggle: %s", platformHubRetiringToggle, platformHubRetiringErr)
	}
	return platformHubRetiringEnabledValue
}

func requirePlatformHubRetiring(t *testing.T) {
	t.Helper()
	if !platformHubRetiringEnabled(t) {
		t.Skipf("the %s feature toggle is off on this server", platformHubRetiringToggle)
	}
}

func skipIfPlatformHubRetiring(t *testing.T) {
	t.Helper()
	if platformHubRetiringEnabled(t) {
		t.Skipf("the %s feature toggle is on on this server", platformHubRetiringToggle)
	}
}

func testPlatformHubProcessTemplateGone(gitRef string, slug *string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		err := sendAPIJSON(http.MethodGet, platformHubProcessTemplateAPIPath(gitRef, *slug), nil, nil)
		if err == nil || !strings.Contains(err.Error(), "returned 404") {
			return fmt.Errorf("expected process template %s to be deleted from %s: %v", *slug, gitRef, err)
		}
		return nil
	}
}

func testPlatformHubProcessTemplateVersionsAre(slug *string, want ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		versions, err := platformHubProcessTemplateVersions(*slug)
		if err != nil {
			return err
		}
		if want == nil {
			want = []string{}
		}
		slices.Sort(want)
		if !slices.Equal(versions, want) {
			return fmt.Errorf("versions of process template %s are %v, want %v", *slug, versions, want)
		}
		return nil
	}
}

// Destroying a shared template on a feature branch: Octopus refuses and Terraform does not unshare it. Once it is
// unshared outside Terraform, the destroy deletes the file and the versions published from the branch. Deleting all
// versions is refused away from the default branch.
func TestAccPlatformHubProcessTemplateRetiringSharedOnFeatureBranch(t *testing.T) {
	t.Parallel()
	requirePlatformHubRetiring(t)
	branch := usePlatformHubGitea(t)
	space := NewTestSpace(t)

	template := newPlatformHubProcessTemplateTestConfig(branch)
	template.changeDescription = "Template " + template.localName
	allVersions := template
	allVersions.deleteAllVersions = true
	version := platformHubProcessTemplateVersionHCL(template, "release", "1.0.0")
	var slug string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		CheckDestroy: resource.ComposeTestCheckFunc(
			testPlatformHubProcessTemplateGone(branch, &slug),
			testPlatformHubProcessTemplateVersionsAre(&slug),
			testPlatformHubProcessTemplateSharing(&slug, nil, false),
		),
		Steps: []resource.TestStep{
			{
				Config: template.hcl() + version,
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						var err error
						if slug, err = platformHubProcessTemplateSlug(s, template.address()); err != nil {
							return err
						}
						return sharePlatformHubProcessTemplate(branch, slug, space.ID)
					},
					testPlatformHubProcessTemplateSharing(&slug, []string{space.ID}, false),
				),
			},
			{
				Config:      template.hcl() + version,
				Destroy:     true,
				ExpectError: regexp.MustCompile(`must\s+be\s+unshared\s+before\s+being\s+deleted`),
			},
			{
				// Still shared: Terraform did not unshare it. Unshare it outside Terraform. The failed destroy already
				// removed the version resource from state (it is state only), and version 1.0.0 stays published.
				PreConfig: func() {
					if err := testPlatformHubProcessTemplateSharing(&slug, []string{space.ID}, false)(nil); err != nil {
						t.Fatal(err)
					}
					if err := sharePlatformHubProcessTemplate(branch, slug); err != nil {
						t.Fatalf("unsharing the template: %s", err)
					}
				},
				Config: allVersions.hcl(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(template.address(), "delete_all_versions", "true"),
					testPlatformHubProcessTemplateVersionsAre(&slug, "1.0.0"),
				),
			},
			{
				Config:      allVersions.hcl(),
				Destroy:     true,
				ExpectError: regexp.MustCompile(`can\s+only\s+be\s+deleted\s+from\s+the\s+default\s+branch`),
			},
			{
				Config: template.hcl(),
			},
		},
	})
}

// A template on the default branch with a version published from it and one published from a feature branch.
// Destroying it deletes the default branch's versions, and the feature branch's too with delete_all_versions.
func testAccPlatformHubProcessTemplateRetiringDefaultBranch(t *testing.T, deleteAllVersions bool) {
	requirePlatformHubRetiring(t)
	usePlatformHubGitea(t)

	template := newPlatformHubProcessTemplateTestConfig("main")
	template.changeDescription = "Template " + template.localName
	withOption := template
	withOption.deleteAllVersions = deleteAllVersions
	version := platformHubProcessTemplateVersionHCL(template, "release", "1.0.0")
	var slug string
	remaining := []string{"2.0.0"}
	if deleteAllVersions {
		remaining = nil
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		CheckDestroy: resource.ComposeTestCheckFunc(
			testPlatformHubProcessTemplateGone("main", &slug),
			testPlatformHubProcessTemplateVersionsAre(&slug, remaining...),
		),
		Steps: []resource.TestStep{
			{
				Config: template.hcl() + version,
				Check: func(s *terraform.State) error {
					var err error
					slug, err = platformHubProcessTemplateSlug(s, template.address())
					return err
				},
			},
			{
				// Publish a newer version from a branch made after the template was written to main.
				PreConfig: func() {
					feature := usePlatformHubGiteaBranch(t)
					waitForPlatformHub(t, "Octopus to read the template on "+feature, func() error {
						return sendAPIJSON(http.MethodGet, platformHubProcessTemplateAPIPath(feature, slug), nil, nil)
					})
					if _, err := platformhubprocesstemplates.CreateVersion(octoClient, platformhubprocesstemplates.VersionDraft{GitRef: feature, Slug: slug, Version: "2.0.0"}); err != nil {
						t.Fatalf("publishing from %s: %s", feature, err)
					}
				},
				Config: withOption.hcl() + version,
				Check:  testPlatformHubProcessTemplateVersionsAre(&slug, "1.0.0", "2.0.0"),
			},
		},
	})
}

func TestAccPlatformHubProcessTemplateRetiringDefaultBranch(t *testing.T) {
	t.Parallel()
	testAccPlatformHubProcessTemplateRetiringDefaultBranch(t, false)
}

func TestAccPlatformHubProcessTemplateRetiringDeleteAllVersions(t *testing.T) {
	t.Parallel()
	testAccPlatformHubProcessTemplateRetiringDefaultBranch(t, true)
}

// publishPlatformHubPolicyVersion publishes a policy version outside Terraform, activating it when asked.
func publishPlatformHubPolicyVersion(t *testing.T, gitRef string, slug string, version string, active bool) {
	t.Helper()
	if _, err := platformhubpolicies.Publish(octoClient, platformHubPolicyKey{gitRef: gitRef, slug: slug}, version); err != nil {
		t.Fatalf("publishing version %s of policy %s: %s", version, slug, err)
	}
	if active {
		if _, err := platformhubpolicies.ActivateVersion(octoClient, platformHubPolicyVersionKey{slug: slug, version: version}); err != nil {
			t.Fatalf("activating version %s of policy %s: %s", version, slug, err)
		}
	}
}

func testPlatformHubPolicyVersionGone(slug string, version string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		published, err := findPlatformHubPolicyVersion(octoClient, slug, version)
		if err != nil {
			return err
		}
		if published != nil {
			return fmt.Errorf("version %s of policy %s remains", version, slug)
		}
		return nil
	}
}

// Destroying a policy with an inactive version published from its branch deletes both.
func TestAccPlatformHubPolicyRetiringInactiveVersion(t *testing.T) {
	t.Parallel()
	requirePlatformHubRetiring(t)
	branch := usePlatformHubGitea(t)

	policy := newPlatformHubPolicyTestConfig(branch)
	policy.changeDescription = "Policy " + policy.slug
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		CheckDestroy: resource.ComposeTestCheckFunc(
			testPlatformHubPolicyDestroyed(t, policy),
			testPlatformHubPolicyVersionGone(policy.slug, "1.0.0"),
		),
		Steps: []resource.TestStep{
			{
				Config: policy.hcl(),
				Check: func(*terraform.State) error {
					publishPlatformHubPolicyVersion(t, branch, policy.slug, "1.0.0", false)
					return nil
				},
			},
		},
	})
}

// Destroying a policy whose active version was published from its branch fails with Octopus's error. Once the version
// is deactivated, the destroy deletes the policy and the version.
func TestAccPlatformHubPolicyRetiringActiveVersionRefused(t *testing.T) {
	t.Parallel()
	requirePlatformHubRetiring(t)
	branch := usePlatformHubGitea(t)

	policy := newPlatformHubPolicyTestConfig(branch)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		CheckDestroy: resource.ComposeTestCheckFunc(
			testPlatformHubPolicyDestroyed(t, policy),
			testPlatformHubPolicyVersionGone(policy.slug, "1.0.0"),
		),
		Steps: []resource.TestStep{
			{
				Config: policy.hcl(),
				Check: func(*terraform.State) error {
					publishPlatformHubPolicyVersion(t, branch, policy.slug, "1.0.0", true)
					return nil
				},
			},
			{
				Config:      policy.hcl(),
				Destroy:     true,
				ExpectError: regexp.MustCompile(`active\s+version\s+of\s+this\s+compliance\s+policy\s+was\s+published\s+from\s+this\s+branch`),
			},
			{
				PreConfig: func() {
					if err := testPlatformHubPolicyVersionActive(policy.slug, "1.0.0", true)(nil); err != nil {
						t.Fatal(err)
					}
					if _, err := platformhubpolicies.DeactivateVersion(octoClient, platformHubPolicyVersionKey{slug: policy.slug, version: "1.0.0"}); err != nil {
						t.Fatalf("deactivating the version: %s", err)
					}
				},
				Config: policy.hcl(),
			},
		},
	})
}

// The whole set destroyed together: Terraform destroys the share and versions first, so Octopus deletes the template
// and policy with their versions, and nothing is left shared or active.
func TestAccPlatformHubRetiringHappyPath(t *testing.T) {
	t.Parallel()
	requirePlatformHubRetiring(t)
	branch := usePlatformHubGitea(t)
	space := NewTestSpace(t)

	template := newPlatformHubProcessTemplateTestConfig(branch)
	// Terraform creates both at once, and two commits to one branch at the same time can fail to lock the ref.
	policy := newPlatformHubPolicyTestConfig(usePlatformHubGiteaBranch(t))
	active := true
	policyVersion := platformHubPolicyVersionTestConfig{localName: "policy_release", version: "1.0.0", isActive: &active}
	config := template.hcl() +
		platformHubProcessTemplateVersionHCL(template, "release", "1.0.0") +
		platformHubProcessTemplateShareHCL(template, fmt.Sprintf("  space_ids = [%q]", space.ID)) +
		policy.hcl() + policyVersion.hcl(policy)
	var slug string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		CheckDestroy: resource.ComposeTestCheckFunc(
			testPlatformHubProcessTemplateGone(branch, &slug),
			testPlatformHubProcessTemplateVersionsAre(&slug),
			testPlatformHubProcessTemplateSharing(&slug, nil, false),
			testPlatformHubPolicyDestroyed(t, policy),
			testPlatformHubPolicyVersionGone(policy.slug, "1.0.0"),
		),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						var err error
						slug, err = platformHubProcessTemplateSlug(s, template.address())
						return err
					},
					testPlatformHubProcessTemplateSharing(&slug, []string{space.ID}, false),
					testPlatformHubPolicyVersionActive(policy.slug, "1.0.0", true),
				),
			},
		},
	})
}

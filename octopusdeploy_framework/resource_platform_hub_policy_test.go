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

type platformHubPolicyTestConfig struct {
	localName         string
	gitRef            string
	slug              string
	name              string
	description       string
	violationAction   string
	violationReason   string
	allowed           bool
	changeDescription string
}

func (c platformHubPolicyTestConfig) address() string {
	return "octopusdeploy_platform_hub_policy." + c.localName
}

func (c platformHubPolicyTestConfig) filePath() string {
	return ".octopus/policies/" + c.slug + ".ocl"
}

func (c platformHubPolicyTestConfig) hcl() string {
	optional := ""
	if c.description != "" {
		optional += fmt.Sprintf("  description        = %q\n", c.description)
	}
	if c.violationAction != "" {
		optional += fmt.Sprintf("  violation_action   = %q\n", c.violationAction)
	}
	if c.violationReason != "" {
		optional += fmt.Sprintf("  violation_reason   = %q\n", c.violationReason)
	}
	if c.changeDescription != "" {
		optional += fmt.Sprintf("  change_description = %q\n", c.changeDescription)
	}
	return fmt.Sprintf(`
resource "octopusdeploy_platform_hub_policy" "%s" {
  git_ref = %q
  slug    = %q
  name    = %q
%s
  scope_rego = <<-EOT
    package %s

    default evaluate := true
  EOT

  conditions_rego = <<-EOT
    package %s

    default result := {"allowed": %t}
  EOT
}
`, c.localName, c.gitRef, c.slug, c.name, optional, c.slug, c.slug, c.allowed)
}

func newPlatformHubPolicyTestConfig(gitRef string) platformHubPolicyTestConfig {
	return platformHubPolicyTestConfig{
		localName: acctest.RandStringFromCharSet(20, acctest.CharSetAlpha),
		gitRef:    gitRef,
		slug:      "tf_" + strings.ToLower(acctest.RandStringFromCharSet(16, acctest.CharSetAlpha)),
		name:      acctest.RandStringFromCharSet(20, acctest.CharSetAlpha),
		allowed:   true,
	}
}

func TestAccPlatformHubPolicyLifecycle(t *testing.T) {
	t.Parallel()
	branch := usePlatformHubGitea(t)

	created := newPlatformHubPolicyTestConfig(branch)
	created.changeDescription = "Create " + created.slug

	updated := created
	updated.name = acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	updated.description = "Blocks deployments that are not allowed"
	updated.violationAction = "warn"
	updated.violationReason = "Not allowed"
	updated.allowed = false
	updated.changeDescription = "Update " + created.slug

	messageOnly := updated
	messageOnly.changeDescription = "Only the message changed"

	editedInGitName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	address := created.address()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		CheckDestroy:             testPlatformHubPolicyDestroyed(t, messageOnly),
		Steps: []resource.TestStep{
			{
				Config: created.hcl(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "id", branch+":"+created.slug),
					resource.TestCheckResourceAttr(address, "name", created.name),
					resource.TestCheckResourceAttr(address, "description", ""),
					resource.TestCheckResourceAttr(address, "violation_action", "block"),
					resource.TestCheckResourceAttr(address, "violation_reason", ""),
					resource.TestCheckResourceAttr(address, "scope_rego", "package "+created.slug+"\n\ndefault evaluate := true\n"),
					testPlatformHubPolicyFileContains(created, `name = "`+created.name+`"`, `violation_action = "block"`, `"allowed": true`),
					testPlatformHubPolicyCommits(created, []string{created.changeDescription}),
				),
			},
			{
				Config: updated.hcl(),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "name", updated.name),
					resource.TestCheckResourceAttr(address, "description", updated.description),
					resource.TestCheckResourceAttr(address, "violation_action", "warn"),
					resource.TestCheckResourceAttr(address, "violation_reason", updated.violationReason),
					testPlatformHubPolicyFileContains(updated, `name = "`+updated.name+`"`, `violation_action = "warn"`, `"allowed": false`),
					testPlatformHubPolicyCommits(updated, []string{updated.changeDescription, created.changeDescription}),
				),
			},
			{
				// Changing only the commit message makes no commit.
				Config: messageOnly.hcl(),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "change_description", messageOnly.changeDescription),
					testPlatformHubPolicyCommits(updated, []string{updated.changeDescription, created.changeDescription}),
				),
			},
			{
				ResourceName:            address,
				ImportState:             true,
				ImportStateId:           branch + ":" + created.slug,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"change_description"},
			},
			{
				// An edit made in Git shows as drift, and applying writes the configured policy back.
				PreConfig: func() {
					if err := editGiteaFile(platformHubGiteaRepository, branch, updated.filePath(), func(content string) string {
						return strings.Replace(content, updated.name, editedInGitName, 1)
					}); err != nil {
						t.Fatalf("editing the policy in Git: %s", err)
					}
					waitForPlatformHubPolicyName(t, branch, updated.slug, editedInGitName)
				},
				Config: messageOnly.hcl(),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "name", updated.name),
					testPlatformHubPolicyFileContains(updated, `name = "`+updated.name+`"`),
					testPlatformHubPolicyCommits(updated, []string{messageOnly.changeDescription, "Edit in Git", updated.changeDescription, created.changeDescription}),
				),
			},
		},
	})
}

// The policy file is deleted in Git: Terraform plans to create it again.
func TestAccPlatformHubPolicyDeletedInGit(t *testing.T) {
	t.Parallel()
	branch := usePlatformHubGitea(t)

	// The full reference form also checks that a git_ref with slashes reaches the server intact.
	config := newPlatformHubPolicyTestConfig("refs/heads/" + branch)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: deletedOutsideTerraformSteps(t, config.hcl(), config.address(), func(*terraform.State) error {
			if err := deleteGiteaFile(platformHubGiteaRepository, branch, config.filePath()); err != nil {
				return err
			}
			waitForPlatformHub(t, "Octopus to see the policy deleted", func() error {
				err := sendAPIJSON(http.MethodGet, platformHubPolicyAPIPath(branch, config.slug), nil, nil)
				if err == nil {
					return fmt.Errorf("policy %s still exists", config.slug)
				}
				if !strings.Contains(err.Error(), "returned 404") {
					return err
				}
				return nil
			})
			return nil
		}),
	})
}

// A branch protected in the Platform Hub version control settings fails with an error naming the setting.
func TestAccPlatformHubPolicyProtectedBranch(t *testing.T) {
	t.Parallel()
	branch := usePlatformHubGitea(t)

	config := newPlatformHubPolicyTestConfig(branch)
	updated := config
	updated.name = acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	protectedError := regexp.MustCompile(`protected\s+by\s+the\s+Platform\s+Hub\s+version\s+control\s+settings[\s\S]*ProtectedBranchNamePatterns`)

	protectedBranch := usePlatformHubGiteaBranch(t)
	protectedConfig := newPlatformHubPolicyTestConfig(protectedBranch)
	protect := func() {
		changePlatformHubVersionControlSettings(t, func(settings map[string]any) {
			patterns, _ := settings["ProtectedBranchNamePatterns"].([]any)
			settings["ProtectedBranchNamePatterns"] = append(patterns, branch, protectedBranch)
		})
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config.hcl(),
			},
			{
				PreConfig:   protect,
				Config:      updated.hcl(),
				ExpectError: protectedError,
			},
			{
				Config:      config.hcl() + protectedConfig.hcl(),
				ExpectError: protectedError,
			},
			{
				// Unprotect the branch so the policy can be destroyed, which Octopus refuses on a protected branch.
				PreConfig: func() {
					platformHubGiteaMutex.Lock()
					defer platformHubGiteaMutex.Unlock()
					if err := updateAPIJSON("/api/platformhub/versioncontrol", func(settings map[string]any) {
						patterns, _ := settings["ProtectedBranchNamePatterns"].([]any)
						kept := []any{}
						for _, pattern := range patterns {
							if pattern != branch && pattern != protectedBranch {
								kept = append(kept, pattern)
							}
						}
						settings["ProtectedBranchNamePatterns"] = kept
					}); err != nil {
						t.Fatalf("unprotecting the branches: %s", err)
					}
				},
				Config: config.hcl(),
			},
		},
	})
}

// usePlatformHubGiteaBranch creates another branch for a test that already called usePlatformHubGitea.
func usePlatformHubGiteaBranch(t *testing.T) string {
	t.Helper()
	branch := createGiteaBranch(t, platformHubGiteaRepository)
	waitForPlatformHub(t, "Octopus to read branch "+branch, func() error {
		return sendAPIJSON(http.MethodGet, "/api/platformhub/"+url.PathEscape(branch)+"/policies", nil, nil)
	})
	return branch
}

func platformHubPolicyAPIPath(gitRef string, slug string) string {
	return "/api/platformhub/" + url.PathEscape(gitRef) + "/policies/" + slug
}

func waitForPlatformHubPolicyName(t *testing.T, gitRef string, slug string, name string) {
	t.Helper()
	waitForPlatformHub(t, "Octopus to read the policy edited in Git", func() error {
		var policy map[string]any
		if err := sendAPIJSON(http.MethodGet, platformHubPolicyAPIPath(gitRef, slug), nil, &policy); err != nil {
			return err
		}
		if policy["Name"] != name {
			return fmt.Errorf("policy name is %v, want %s", policy["Name"], name)
		}
		return nil
	})
}

func testPlatformHubPolicyFileContains(config platformHubPolicyTestConfig, fragments ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		file, err := readGiteaFile(platformHubGiteaRepository, strings.TrimPrefix(config.gitRef, "refs/heads/"), config.filePath())
		if err != nil {
			return fmt.Errorf("reading %s from Gitea: %w", config.filePath(), err)
		}
		for _, fragment := range fragments {
			if !strings.Contains(file.Content, fragment) {
				return fmt.Errorf("%s does not contain %q:\n%s", config.filePath(), fragment, file.Content)
			}
		}
		return nil
	}
}

func testPlatformHubPolicyCommits(config platformHubPolicyTestConfig, want []string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		messages, err := giteaCommitMessages(platformHubGiteaRepository, strings.TrimPrefix(config.gitRef, "refs/heads/"), config.filePath())
		if err != nil {
			return err
		}
		if strings.Join(messages, "\n") != strings.Join(want, "\n") {
			return fmt.Errorf("commits changing %s are %q, want %q", config.filePath(), messages, want)
		}
		return nil
	}
}

// testPlatformHubPolicyDestroyed checks what destroying the policy did to its file. With the
// retiring-templates-and-policies feature toggle, Octopus deletes it in a commit with change_description as the
// message. Without it, Octopus cannot delete a policy, so the file remains.
func testPlatformHubPolicyDestroyed(t *testing.T, config platformHubPolicyTestConfig) resource.TestCheckFunc {
	retiring := platformHubRetiringEnabled(t)
	return func(*terraform.State) error {
		branch := strings.TrimPrefix(config.gitRef, "refs/heads/")
		_, err := readGiteaFile(platformHubGiteaRepository, branch, config.filePath())
		if !retiring {
			if err != nil {
				return fmt.Errorf("expected %s to remain after destroy: %w", config.filePath(), err)
			}
			return nil
		}
		if err != errGiteaNotFound {
			return fmt.Errorf("expected %s to be deleted: %v", config.filePath(), err)
		}
		messages, err := giteaCommitMessages(platformHubGiteaRepository, branch, config.filePath())
		if err != nil {
			return err
		}
		if config.changeDescription != "" && (len(messages) == 0 || messages[0] != config.changeDescription) {
			return fmt.Errorf("commits changing %s are %q, want the newest to be %q", config.filePath(), messages, config.changeDescription)
		}
		return nil
	}
}

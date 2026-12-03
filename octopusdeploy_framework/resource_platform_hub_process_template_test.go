package octopusdeploy_framework

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

type platformHubProcessTemplateTestConfig struct {
	localName         string
	gitRef            string
	name              string
	description       string
	icon              bool
	greeting          string
	script            string
	extraStep         bool
	changeDescription string
	deleteAllVersions bool
	// accountAddress and environmentAddress add a scoped account parameter when set.
	accountAddress     string
	environmentAddress string
}

func newPlatformHubProcessTemplateTestConfig(gitRef string) platformHubProcessTemplateTestConfig {
	return platformHubProcessTemplateTestConfig{
		localName: acctest.RandStringFromCharSet(20, acctest.CharSetAlpha),
		gitRef:    gitRef,
		name:      "tf " + acctest.RandStringFromCharSet(16, acctest.CharSetAlpha),
		greeting:  "hello",
		script:    "echo #{Greeting}",
	}
}

func (c platformHubProcessTemplateTestConfig) address() string {
	return "octopusdeploy_platform_hub_process_template." + c.localName
}

func (c platformHubProcessTemplateTestConfig) hcl() string {
	optional := ""
	if c.description != "" {
		optional += fmt.Sprintf("  description        = %q\n", c.description)
	}
	if c.changeDescription != "" {
		optional += fmt.Sprintf("  change_description = %q\n", c.changeDescription)
	}
	if c.icon {
		optional += "  icon = { id = \"rocket\", color = \"#3CA4F3\" }\n"
	}
	if c.deleteAllVersions {
		optional += "  delete_all_versions = true\n"
	}

	accountParameter := ""
	if c.accountAddress != "" {
		accountParameter = fmt.Sprintf(`
    {
      name             = "Account"
      label            = "Account"
      display_settings = { "Octopus.ControlType" = "UsernamePasswordAccount" }
      default_values = [
        { value = %[1]s.id },
        { value = %[1]s.id, scope = { Environment = ["${%[2]s.space_id}/${%[2]s.id}"] } },
      ]
    },`, c.accountAddress, c.environmentAddress)
	}

	extraStep := ""
	if c.extraStep {
		extraStep = `
    {
      name                 = "Run a package script"
      type                 = "Octopus.Script"
      worker_pool_variable = "Pool"
      start_trigger        = "StartWithPrevious"
      notes                = "Runs a script from a package"
      execution_properties = {
        "Octopus.Action.RunOnServer"         = "true"
        "Octopus.Action.Script.ScriptSource" = "Package"
        "Octopus.Action.Script.ScriptFileName" = "run.sh"
      }
      primary_package = { package_id = "Scripts", feed_id = "#{Feed}" }
      packages = {
        tools = { package_id = "Tools", feed_id = "#{Feed}", acquisition_location = "Server", properties = { Extract = "True" } }
      }
    },`
	}

	return fmt.Sprintf(`
resource "octopusdeploy_platform_hub_process_template" "%s" {
  git_ref = %q
  name    = %q
%s
  parameters = [
    {
      name             = "Greeting"
      label            = "Greeting"
      help_text        = "What to say"
      display_settings = { "Octopus.ControlType" = "SingleLineText" }
      default_values   = [{ value = %q }]
    },
    {
      name             = "Pool"
      label            = "Worker pool"
      display_settings = { "Octopus.ControlType" = "WorkerPool" }
    },
    {
      name             = "Feed"
      label            = "Feed"
      display_settings = { "Octopus.ControlType" = "Feed" }
    },
    {
      name             = "Secret"
      label            = "Secret"
      is_optional      = true
      display_settings = { "Octopus.ControlType" = "Sensitive" }
      default_values   = [{ sensitive_value = "s3cret" }]
    },%s
  ]

  steps = [
    {
      name                 = "Say hello"
      type                 = "Octopus.Script"
      worker_pool_variable = "Pool"
      execution_properties = {
        "Octopus.Action.RunOnServer"         = "true"
        "Octopus.Action.Script.ScriptSource" = "Inline"
        "Octopus.Action.Script.Syntax"       = "Bash"
        "Octopus.Action.Script.ScriptBody"   = %q
      }
    },%s
    {
      name       = "Deploy package"
      type       = "Octopus.TentaclePackage"
      properties = { "Octopus.Action.TargetRoles" = "web" }
      primary_package = { package_id = "MyApp", feed_id = "#{Feed}" }
    },
  ]
}
`, c.localName, c.gitRef, c.name, optional, c.greeting, accountParameter, c.script, extraStep)
}

func platformHubProcessTemplateFilePath(slug string) string {
	return ".octopus/process-templates/" + slug + ".ocl"
}

func platformHubProcessTemplateAPIPath(gitRef string, slug string) string {
	return "/api/platformhub/" + url.PathEscape(gitRef) + "/processtemplates/" + slug
}

// platformHubProcessTemplateSlug returns the slug of the template in the state, which the server makes from the name.
func platformHubProcessTemplateSlug(s *terraform.State, address string) (string, error) {
	rs, ok := s.RootModule().Resources[address]
	if !ok {
		return "", fmt.Errorf("%s not found in state", address)
	}
	return rs.Primary.Attributes["slug"], nil
}

func testPlatformHubProcessTemplateFile(c platformHubProcessTemplateTestConfig, check func(content string, commits []string) error) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		slug, err := platformHubProcessTemplateSlug(s, c.address())
		if err != nil {
			return err
		}
		branch := strings.TrimPrefix(c.gitRef, "refs/heads/")
		file, err := readGiteaFile(platformHubGiteaRepository, branch, platformHubProcessTemplateFilePath(slug))
		if err != nil {
			return fmt.Errorf("reading %s from Gitea: %w", platformHubProcessTemplateFilePath(slug), err)
		}
		commits, err := giteaCommitMessages(platformHubGiteaRepository, branch, platformHubProcessTemplateFilePath(slug))
		if err != nil {
			return err
		}
		return check(file.Content, commits)
	}
}

func fileContains(content string, fragments ...string) error {
	for _, fragment := range fragments {
		if !strings.Contains(content, fragment) {
			return fmt.Errorf("the template file does not contain %q:\n%s", fragment, content)
		}
	}
	return nil
}

func commitsAre(commits []string, want ...string) error {
	if strings.Join(commits, "\n") != strings.Join(want, "\n") {
		return fmt.Errorf("commits changing the template file are %q, want %q", commits, want)
	}
	return nil
}

func TestAccPlatformHubProcessTemplateLifecycle(t *testing.T) {
	t.Parallel()
	branch := usePlatformHubGitea(t)
	space := NewTestSpace(t)

	accountName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environmentName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	dependencies := fmt.Sprintf(`
resource "octopusdeploy_platform_hub_username_password_account" "account" {
  name     = %q
  username = "deployer"
  password = "test_password_123456789"
}

resource "octopusdeploy_environment" "environment" {
  space_id = %q
  name     = %q
}
`, accountName, space.ID, environmentName)

	created := newPlatformHubProcessTemplateTestConfig(branch)
	created.icon = true
	created.description = "Deploys the app"
	created.changeDescription = "Create the template"
	created.accountAddress = "octopusdeploy_platform_hub_username_password_account.account"
	created.environmentAddress = "octopusdeploy_environment.environment"

	updated := created
	updated.name = "tf " + acctest.RandStringFromCharSet(16, acctest.CharSetAlpha)
	updated.description = ""
	updated.icon = false
	updated.greeting = "hi"
	updated.script = "echo #{Greeting} from Terraform"
	updated.extraStep = true
	updated.changeDescription = "Update the template"

	messageOnly := updated
	messageOnly.changeDescription = "Only the message changed"

	address := created.address()
	var slug string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		CheckDestroy: func(s *terraform.State) error {
			err := sendAPIJSON(http.MethodGet, platformHubProcessTemplateAPIPath(branch, slug), nil, nil)
			if err == nil || !strings.Contains(err.Error(), "returned 404") {
				return fmt.Errorf("expected process template %s to be deleted from %s: %v", slug, branch, err)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: dependencies + created.hcl(),
				Check: resource.ComposeTestCheckFunc(
					func(s *terraform.State) error {
						var err error
						slug, err = platformHubProcessTemplateSlug(s, address)
						return err
					},
					resource.TestMatchResourceAttr(address, "id", regexp.MustCompile("^"+branch+":tf-[a-z]+$")),
					resource.TestCheckResourceAttr(address, "name", created.name),
					resource.TestCheckResourceAttr(address, "description", created.description),
					resource.TestCheckResourceAttr(address, "icon.id", "rocket"),
					resource.TestCheckResourceAttr(address, "parameters.#", "5"),
					resource.TestCheckResourceAttr(address, "parameters.0.default_values.0.value", "hello"),
					resource.TestCheckResourceAttr(address, "parameters.3.default_values.0.sensitive_value", "s3cret"),
					resource.TestCheckResourceAttrPair(address, "parameters.4.default_values.1.value", created.accountAddress, "id"),
					resource.TestCheckResourceAttr(address, "parameters.4.default_values.1.scope.Environment.#", "1"),
					resource.TestCheckResourceAttr(address, "steps.#", "2"),
					resource.TestCheckResourceAttr(address, "steps.0.worker_pool_variable", "Pool"),
					resource.TestCheckResourceAttr(address, "steps.1.primary_package.feed_id", "#{Feed}"),
					resource.TestCheckResourceAttr(address, "steps.1.primary_package.acquisition_location", "Server"),
					testPlatformHubProcessTemplateFile(created, func(content string, commits []string) error {
						if err := fileContains(content, `name = "`+created.name+`"`, `step "say-hello"`, `step "deploy-package"`,
							`worker_pool_variable = "Pool"`, `Octopus.Action.TargetRoles = "web"`, `environment = ["`+space.ID+`/`); err != nil {
							return err
						}
						if strings.Contains(content, "s3cret") {
							return fmt.Errorf("the sensitive value was written to Git:\n%s", content)
						}
						return commitsAre(commits, created.changeDescription, created.changeDescription)
					}),
				),
			},
			{
				Config: dependencies + updated.hcl(),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "name", updated.name),
					resource.TestCheckResourceAttr(address, "description", ""),
					resource.TestCheckNoResourceAttr(address, "icon.id"),
					resource.TestCheckResourceAttr(address, "steps.#", "3"),
					resource.TestCheckResourceAttr(address, "steps.1.start_trigger", "StartWithPrevious"),
					resource.TestCheckResourceAttr(address, "steps.1.packages.tools.properties.Extract", "True"),
					testPlatformHubProcessTemplateFile(updated, func(content string, commits []string) error {
						if err := fileContains(content, `name = "`+updated.name+`"`, `echo #{Greeting} from Terraform`, `step "run-a-package-script"`, `value "hi" {}`); err != nil {
							return err
						}
						if strings.Contains(content, "icon {") || strings.Contains(content, "Deploys the app") {
							return fmt.Errorf("the icon and description were not cleared:\n%s", content)
						}
						return commitsAre(commits, updated.changeDescription, created.changeDescription, created.changeDescription)
					}),
				),
			},
			{
				// Changing only the commit message makes no commit.
				Config: dependencies + messageOnly.hcl(),
				Check: testPlatformHubProcessTemplateFile(updated, func(_ string, commits []string) error {
					return commitsAre(commits, updated.changeDescription, created.changeDescription, created.changeDescription)
				}),
			},
			{
				ResourceName: address,
				ImportState:  true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					return branch + ":" + slug, nil
				},
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"change_description", "parameters.3.default_values.0.sensitive_value"},
			},
			{
				// An edit made in Git shows as drift, and applying writes the configured template back.
				PreConfig: func() {
					if err := editGiteaFile(platformHubGiteaRepository, branch, platformHubProcessTemplateFilePath(slug), func(content string) string {
						return strings.Replace(content, "from Terraform", "from Git", 1)
					}); err != nil {
						t.Fatalf("editing the template in Git: %s", err)
					}
					waitForPlatformHub(t, "Octopus to read the template edited in Git", func() error {
						var processTemplate map[string]any
						if err := sendAPIJSON(http.MethodGet, platformHubProcessTemplateAPIPath(branch, slug), nil, &processTemplate); err != nil {
							return err
						}
						raw := fmt.Sprint(processTemplate["Steps"])
						if !strings.Contains(raw, "from Git") {
							return fmt.Errorf("the template does not have the edit yet")
						}
						return nil
					})
				},
				Config: dependencies + messageOnly.hcl(),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate)},
				},
				Check: testPlatformHubProcessTemplateFile(updated, func(content string, commits []string) error {
					if err := fileContains(content, "from Terraform"); err != nil {
						return err
					}
					return commitsAre(commits, messageOnly.changeDescription, "Edit in Git", updated.changeDescription, created.changeDescription, created.changeDescription)
				}),
			},
		},
	})
}

// The template file is deleted in Git: Terraform plans to create it again.
func TestAccPlatformHubProcessTemplateDeletedInGit(t *testing.T) {
	t.Parallel()
	branch := usePlatformHubGitea(t)

	// The full reference form also checks that a git_ref with slashes reaches the server intact.
	config := newPlatformHubProcessTemplateTestConfig("refs/heads/" + branch)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: deletedOutsideTerraformSteps(t, config.hcl(), config.address(), func(s *terraform.State) error {
			slug, err := platformHubProcessTemplateSlug(s, config.address())
			if err != nil {
				return err
			}
			if err := deleteGiteaFile(platformHubGiteaRepository, branch, platformHubProcessTemplateFilePath(slug)); err != nil {
				return err
			}
			waitForPlatformHub(t, "Octopus to see the template deleted", func() error {
				err := sendAPIJSON(http.MethodGet, platformHubProcessTemplateAPIPath(branch, slug), nil, nil)
				if err == nil {
					return fmt.Errorf("process template %s still exists", slug)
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
func TestAccPlatformHubProcessTemplateProtectedBranch(t *testing.T) {
	t.Parallel()
	branch := usePlatformHubGitea(t)

	config := newPlatformHubProcessTemplateTestConfig(branch)
	updated := config
	updated.greeting = "changed"
	protectedError := regexp.MustCompile(`protected\s+by\s+the\s+Platform\s+Hub\s+version\s+control\s+settings[\s\S]*ProtectedBranchNamePatterns`)

	protectedBranch := usePlatformHubGiteaBranch(t)
	protectedConfig := newPlatformHubProcessTemplateTestConfig(protectedBranch)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config.hcl(),
			},
			{
				PreConfig: func() {
					changePlatformHubVersionControlSettings(t, func(settings map[string]any) {
						patterns, _ := settings["ProtectedBranchNamePatterns"].([]any)
						settings["ProtectedBranchNamePatterns"] = append(patterns, branch, protectedBranch)
					})
				},
				Config:      updated.hcl(),
				ExpectError: protectedError,
			},
			{
				Config:      config.hcl() + protectedConfig.hcl(),
				ExpectError: protectedError,
			},
			{
				// Unprotect the branch so the template can be destroyed.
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

// Without the retiring-templates-and-policies feature toggle, destroying a template that was shared outside Terraform
// deletes its file and leaves it shared: Terraform never unshares on destroy.
func TestAccPlatformHubProcessTemplateDestroyLeavesShare(t *testing.T) {
	t.Parallel()
	skipIfPlatformHubRetiring(t)
	branch := usePlatformHubGitea(t)
	space := NewTestSpace(t)

	template := newPlatformHubProcessTemplateTestConfig(branch)
	template.changeDescription = "Template " + template.localName
	var slug string
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		CheckDestroy: func(*terraform.State) error {
			err := sendAPIJSON(http.MethodGet, platformHubProcessTemplateAPIPath(branch, slug), nil, nil)
			if err == nil || !strings.Contains(err.Error(), "returned 404") {
				return fmt.Errorf("expected process template %s to be deleted from %s: %v", slug, branch, err)
			}
			// The deletion is committed with change_description.
			commits, err := giteaCommitMessages(platformHubGiteaRepository, branch, platformHubProcessTemplateFilePath(slug))
			if err != nil {
				return err
			}
			if len(commits) == 0 || commits[0] != template.changeDescription {
				return fmt.Errorf("commits changing the template file are %q, want the newest to be %q", commits, template.changeDescription)
			}
			return testPlatformHubProcessTemplateSharing(&slug, []string{space.ID}, false)(nil)
		},
		Steps: []resource.TestStep{
			{
				Config: template.hcl(),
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
		},
	})
}

// sharePlatformHubProcessTemplate shares a template with spaces outside Terraform. No spaces unshares it.
func sharePlatformHubProcessTemplate(gitRef string, slug string, spaceIDs ...string) error {
	if spaceIDs == nil {
		spaceIDs = []string{}
	}
	return sendAPIJSON(http.MethodPost, "/api/platformhub/"+url.PathEscape(gitRef)+"/processtemplates/"+slug+"/share",
		map[string]any{"GitRef": gitRef, "Slug": slug, "IndividuallySharedSpaceIds": spaceIDs, "ShareToAllSpaces": false}, nil)
}

type platformHubProcessTemplateSharing struct {
	IndividuallySharedSpaceIds []string
	SharedToAllSpaces          bool
}

func readPlatformHubProcessTemplateSharing(slug string) (platformHubProcessTemplateSharing, error) {
	var sharing platformHubProcessTemplateSharing
	err := sendAPIJSON(http.MethodGet, "/api/platformhub/processtemplates/"+url.PathEscape(slug)+"/share", nil, &sharing)
	return sharing, err
}

func testPlatformHubProcessTemplateSharing(slug *string, spaceIDs []string, all bool) resource.TestCheckFunc {
	return func(*terraform.State) error {
		sharing, err := readPlatformHubProcessTemplateSharing(*slug)
		if err != nil {
			return err
		}
		got := slices.Clone(sharing.IndividuallySharedSpaceIds)
		slices.Sort(got)
		want := slices.Clone(spaceIDs)
		slices.Sort(want)
		if !slices.Equal(got, want) || sharing.SharedToAllSpaces != all {
			return fmt.Errorf("process template %s is shared with %v (all spaces: %t), want %v (all spaces: %t)", *slug, got, sharing.SharedToAllSpaces, want, all)
		}
		return nil
	}
}

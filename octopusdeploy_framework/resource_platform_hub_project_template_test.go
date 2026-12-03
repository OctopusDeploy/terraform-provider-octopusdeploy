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

// platformHubProjectTemplateTestConfig writes a project template with its parameters, process, variables and
// sensitive variables.
type platformHubProjectTemplateTestConfig struct {
	localName         string
	gitRef            string
	name              string
	description       string
	icon              bool
	tenantedMode      string
	greeting          string
	script            string
	colour            string
	secret            string
	changeDescription string
	// extra is added inside the template resource, for the toggled settings.
	extra string
	// slot adds a slot to the process.
	slot bool
}

func newPlatformHubProjectTemplateTestConfig(gitRef string) platformHubProjectTemplateTestConfig {
	return platformHubProjectTemplateTestConfig{
		localName: acctest.RandStringFromCharSet(20, acctest.CharSetAlpha),
		gitRef:    gitRef,
		name:      "tf " + acctest.RandStringFromCharSet(16, acctest.CharSetAlpha),
		greeting:  "hello",
		script:    "echo #{Greeting}",
		colour:    "blue",
		secret:    "s3cret",
	}
}

func (c platformHubProjectTemplateTestConfig) address() string {
	return "octopusdeploy_platform_hub_project_template." + c.localName
}

func (c platformHubProjectTemplateTestConfig) partAddress(part string) string {
	return "octopusdeploy_platform_hub_project_template_" + part + "." + c.localName
}

func (c platformHubProjectTemplateTestConfig) hcl() string {
	optional := ""
	if c.description != "" {
		optional += fmt.Sprintf("  description        = %q\n", c.description)
	}
	if c.changeDescription != "" {
		optional += fmt.Sprintf("  change_description = %q\n", c.changeDescription)
	}
	if c.tenantedMode != "" {
		optional += fmt.Sprintf("  tenanted_deployment_mode = %q\n", c.tenantedMode)
	}
	if c.icon {
		optional += "  icon = { id = \"rocket\", color = \"#3CA4F3\" }\n"
	}
	optional += c.extra

	slot := ""
	if c.slot {
		slot = `
    { slot = { name = "App steps", description = "Steps the project adds" } },`
	}

	return fmt.Sprintf(`
resource "octopusdeploy_platform_hub_project_template" "%[1]s" {
  git_ref = %[2]q
  name    = %[3]q
%[4]s
}

resource "octopusdeploy_platform_hub_project_template_parameters" "%[1]s" {
  git_ref       = octopusdeploy_platform_hub_project_template.%[1]s.git_ref
  template_slug = octopusdeploy_platform_hub_project_template.%[1]s.slug
  parameters = [
    {
      name             = "Greeting"
      label            = "Greeting"
      help_text        = "What to say"
      display_settings = { "Octopus.ControlType" = "SingleLineText" }
      default_values   = [{ value = %[5]q }]
    },
    {
      name             = "Environments"
      label            = "Environments"
      display_settings = { "Octopus.ControlType" = "Environments" }
    },
    {
      name             = "Pool"
      label            = "Worker pool"
      display_settings = { "Octopus.ControlType" = "WorkerPool" }
    },
    {
      name             = "Secret"
      label            = "Secret"
      display_settings = { "Octopus.ControlType" = "Sensitive" }
    },
  ]
}

resource "octopusdeploy_platform_hub_project_template_process" "%[1]s" {
  git_ref       = octopusdeploy_platform_hub_project_template.%[1]s.git_ref
  template_slug = octopusdeploy_platform_hub_project_template_parameters.%[1]s.template_slug
  elements = [
    {
      step = {
        name                 = "Say hello"
        type                 = "Octopus.Script"
        worker_pool_variable = "Pool"
        execution_properties = {
          "Octopus.Action.RunOnServer"         = "true"
          "Octopus.Action.Script.ScriptSource" = "Inline"
          "Octopus.Action.Script.Syntax"       = "Bash"
          "Octopus.Action.Script.ScriptBody"   = %[6]q
        }
      }
    },%[9]s
  ]
}

resource "octopusdeploy_platform_hub_project_template_variables" "%[1]s" {
  git_ref       = octopusdeploy_platform_hub_project_template.%[1]s.git_ref
  template_slug = octopusdeploy_platform_hub_project_template_process.%[1]s.template_slug
  variables = [
    { name = "Colour", value = %[7]q, description = "The colour", scope = { EnvironmentParameter = ["Environments"] } },
    { name = "Colour", value = "grey" },
  ]
}

resource "octopusdeploy_platform_hub_project_template_sensitive_variables" "%[1]s" {
  template_slug = octopusdeploy_platform_hub_project_template.%[1]s.slug
  variables = [
    { name = "Password", value = %[8]q, description = "The password" },
  ]
}
`, c.localName, c.gitRef, c.name, optional, c.greeting, c.script, c.colour, c.secret, slot)
}

func platformHubProjectTemplateFolder(slug string) string {
	return ".octopus/project-templates/" + slug
}

func platformHubProjectTemplateAPIPath(gitRef string, slug string) string {
	return "/api/platformhub/" + url.PathEscape(gitRef) + "/projecttemplates/" + slug
}

func testPlatformHubProjectTemplateFile(c platformHubProjectTemplateTestConfig, file string, fragments ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		slug, err := platformHubProcessTemplateSlug(s, c.address())
		if err != nil {
			return err
		}
		filePath := platformHubProjectTemplateFolder(slug) + "/" + file
		content, err := readGiteaFile(platformHubGiteaRepository, strings.TrimPrefix(c.gitRef, "refs/heads/"), filePath)
		if err != nil {
			return fmt.Errorf("reading %s from Gitea: %w", filePath, err)
		}
		return fileContains(content.Content, fragments...)
	}
}

func testPlatformHubProjectTemplateCommits(c platformHubProjectTemplateTestConfig, file string, want ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		slug, err := platformHubProcessTemplateSlug(s, c.address())
		if err != nil {
			return err
		}
		commits, err := giteaCommitMessages(platformHubGiteaRepository, strings.TrimPrefix(c.gitRef, "refs/heads/"), platformHubProjectTemplateFolder(slug)+"/"+file)
		if err != nil {
			return err
		}
		return commitsAre(commits, want...)
	}
}

// Creates a template with each of its parts, updates them, imports them and puts back a change made in Git. On a server
// without the retiring-templates-and-policies feature toggle, destroying the template leaves it in Git.
func TestAccPlatformHubProjectTemplateLifecycle(t *testing.T) {
	t.Parallel()
	branch := usePlatformHubGitea(t)

	created := newPlatformHubProjectTemplateTestConfig(branch)
	created.icon = true
	created.description = "Deploys the app"
	created.changeDescription = "Create the template"

	updated := created
	updated.name = "tf " + acctest.RandStringFromCharSet(16, acctest.CharSetAlpha)
	updated.description = ""
	updated.icon = false
	updated.tenantedMode = "TenantedOrUntenanted"
	updated.greeting = "hi"
	updated.script = "echo #{Greeting} from Terraform"
	updated.colour = "green"
	updated.secret = "n3w secret"
	updated.changeDescription = "Update the template"

	messageOnly := updated
	messageOnly.changeDescription = "Only the message changed"

	address := created.address()
	var slug string
	retiring := platformHubFeatureToggleEnabled(t, "retiring-templates-and-policies")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		CheckDestroy: func(*terraform.State) error {
			err := sendAPIJSON(http.MethodGet, platformHubProjectTemplateAPIPath(branch, slug), nil, nil)
			if retiring {
				if err == nil || !strings.Contains(err.Error(), "returned 404") {
					return fmt.Errorf("expected project template %s to be deleted from %s: %v", slug, branch, err)
				}
				return nil
			}
			if err != nil {
				return fmt.Errorf("expected project template %s to stay on %s without the retiring toggle: %v", slug, branch, err)
			}
			return nil
		},
		Steps: []resource.TestStep{
			{
				Config: created.hcl(),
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
					resource.TestCheckResourceAttr(address, "tenanted_deployment_mode", "Untenanted"),
					resource.TestCheckResourceAttr(address, "persistence", "Octopus"),
					resource.TestCheckResourceAttr(address, "lifecycle_slug", "default"),
					resource.TestCheckResourceAttrPair(created.partAddress("parameters"), "template_slug", address, "slug"),
					resource.TestCheckResourceAttr(created.partAddress("parameters"), "parameters.#", "4"),
					resource.TestCheckResourceAttr(created.partAddress("parameters"), "parameters.0.default_values.0.value", "hello"),
					resource.TestCheckResourceAttr(created.partAddress("parameters"), "parameters.1.default_values.#", "0"),
					resource.TestCheckResourceAttr(created.partAddress("process"), "elements.#", "1"),
					resource.TestCheckResourceAttr(created.partAddress("process"), "elements.0.step.worker_pool_variable", "Pool"),
					resource.TestCheckResourceAttr(created.partAddress("variables"), "variables.#", "2"),
					resource.TestCheckResourceAttr(created.partAddress("variables"), "variables.0.value", "blue"),
					resource.TestCheckResourceAttr(created.partAddress("variables"), "variables.0.type", "String"),
					resource.TestCheckResourceAttr(created.partAddress("variables"), "variables.0.scope.EnvironmentParameter.#", "1"),
					resource.TestCheckResourceAttr(created.partAddress("variables"), "variables.1.value", "grey"),
					resource.TestCheckResourceAttrPair(created.partAddress("sensitive_variables"), "id", address, "slug"),
					resource.TestCheckResourceAttr(created.partAddress("sensitive_variables"), "variables.0.value", "s3cret"),
					testPlatformHubProjectTemplateFile(created, "template.ocl", `name = "`+created.name+`"`),
					testPlatformHubProjectTemplateFile(created, "deployment_process.ocl", `step "say-hello"`, `worker_pool_variable = "Pool"`),
					testPlatformHubProjectTemplateFile(created, "variables.ocl", `Colour`, `blue`),
					testPlatformHubProjectTemplateCommits(created, "template.ocl", created.changeDescription),
				),
			},
			{
				Config: updated.hcl(),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(updated.partAddress("process"), plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(updated.partAddress("sensitive_variables"), plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "name", updated.name),
					resource.TestCheckResourceAttr(address, "description", ""),
					resource.TestCheckNoResourceAttr(address, "icon.id"),
					resource.TestCheckResourceAttr(address, "tenanted_deployment_mode", "TenantedOrUntenanted"),
					resource.TestCheckResourceAttr(updated.partAddress("parameters"), "parameters.0.default_values.0.value", "hi"),
					resource.TestCheckResourceAttr(updated.partAddress("variables"), "variables.0.value", "green"),
					resource.TestCheckResourceAttr(updated.partAddress("sensitive_variables"), "variables.0.value", "n3w secret"),
					testPlatformHubProjectTemplateFile(updated, "deployment_process.ocl", "from Terraform"),
					testPlatformHubProjectTemplateCommits(updated, "template.ocl", updated.changeDescription, created.changeDescription),
				),
			},
			{
				// Changing only the commit message makes no commit.
				Config: messageOnly.hcl(),
				Check:  testPlatformHubProjectTemplateCommits(updated, "template.ocl", updated.changeDescription, created.changeDescription),
			},
			{
				ResourceName:            address,
				ImportState:             true,
				ImportStateIdFunc:       func(*terraform.State) (string, error) { return branch + ":" + slug, nil },
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"change_description"},
			},
			{
				ResourceName:            updated.partAddress("process"),
				ImportState:             true,
				ImportStateIdFunc:       func(*terraform.State) (string, error) { return branch + ":" + slug, nil },
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"change_description"},
			},
			{
				ResourceName:            updated.partAddress("parameters"),
				ImportState:             true,
				ImportStateIdFunc:       func(*terraform.State) (string, error) { return branch + ":" + slug, nil },
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"change_description"},
			},
			{
				ResourceName:      updated.partAddress("sensitive_variables"),
				ImportState:       true,
				ImportStateIdFunc: func(*terraform.State) (string, error) { return slug, nil },
				ImportStateVerify: true,
				// Octopus never returns sensitive values.
				ImportStateVerifyIgnore: []string{"variables.0.value"},
			},
			{
				// Edits made in Git show as drift, and applying writes the configuration back.
				PreConfig: func() {
					folder := platformHubProjectTemplateFolder(slug)
					for file, change := range map[string][2]string{
						"template.ocl":           {updated.name, updated.name + " from Git"},
						"deployment_process.ocl": {"from Terraform", "from Git"},
					} {
						if err := editGiteaFile(platformHubGiteaRepository, branch, folder+"/"+file, func(content string) string {
							return strings.Replace(content, change[0], change[1], 1)
						}); err != nil {
							t.Fatalf("editing %s in Git: %s", file, err)
						}
					}
					waitForPlatformHub(t, "Octopus to read the template edited in Git", func() error {
						var process map[string]any
						if err := sendAPIJSON(http.MethodGet, platformHubProjectTemplateAPIPath(branch, slug)+"/deploymentprocess", nil, &process); err != nil {
							return err
						}
						if !strings.Contains(fmt.Sprint(process["Steps"]), "from Git") {
							return fmt.Errorf("the process does not have the edit yet")
						}
						return nil
					})
				},
				Config: messageOnly.hcl(),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction(address, plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(updated.partAddress("process"), plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction(updated.partAddress("variables"), plancheck.ResourceActionNoop),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					testPlatformHubProjectTemplateFile(updated, "deployment_process.ocl", "from Terraform"),
					testPlatformHubProjectTemplateCommits(updated, "template.ocl", messageOnly.changeDescription, "Edit in Git", updated.changeDescription, created.changeDescription),
				),
			},
		},
	})
}

// A branch protected in the Platform Hub version control settings fails with an error naming the setting.
func TestAccPlatformHubProjectTemplateProtectedBranch(t *testing.T) {
	t.Parallel()
	usePlatformHubGitea(t)
	protectedBranch := usePlatformHubGiteaBranch(t)
	changePlatformHubVersionControlSettings(t, func(settings map[string]any) {
		patterns, _ := settings["ProtectedBranchNamePatterns"].([]any)
		settings["ProtectedBranchNamePatterns"] = append(patterns, protectedBranch)
	})

	config := fmt.Sprintf(`
resource "octopusdeploy_platform_hub_project_template" "protected" {
  git_ref = %q
  name    = "tf %s"
}
`, protectedBranch, acctest.RandStringFromCharSet(16, acctest.CharSetAlpha))

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      config,
				ExpectError: regexp.MustCompile(`protected\s+by\s+the\s+Platform\s+Hub\s+version\s+control\s+settings[\s\S]*ProtectedBranchNamePatterns`),
			},
		},
	})
}

// The template folder is deleted in Git: Terraform plans to create the template again.
func TestAccPlatformHubProjectTemplateDeletedInGit(t *testing.T) {
	t.Parallel()
	branch := usePlatformHubGitea(t)

	config := fmt.Sprintf(`
resource "octopusdeploy_platform_hub_project_template" "deleted" {
  git_ref = %q
  name    = "tf %s"
}
`, "refs/heads/"+branch, acctest.RandStringFromCharSet(16, acctest.CharSetAlpha))
	address := "octopusdeploy_platform_hub_project_template.deleted"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: deletedOutsideTerraformSteps(t, config, address, func(s *terraform.State) error {
			slug, err := platformHubProcessTemplateSlug(s, address)
			if err != nil {
				return err
			}
			if err := deleteGiteaFolder(platformHubGiteaRepository, branch, platformHubProjectTemplateFolder(slug)); err != nil {
				return err
			}
			waitForPlatformHub(t, "Octopus to see the template deleted", func() error {
				err := sendAPIJSON(http.MethodGet, platformHubProjectTemplateAPIPath(branch, slug), nil, nil)
				if err == nil {
					return fmt.Errorf("project template %s still exists", slug)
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

// deleteGiteaFolder commits the removal of every file in a folder of a branch.
func deleteGiteaFolder(repository string, branch string, folder string) error {
	var entries []struct {
		Path string `json:"path"`
		Type string `json:"type"`
	}
	if err := giteaRequest(http.MethodGet, giteaContentsPath(repository, folder)+"?ref="+url.QueryEscape(branch), nil, &entries); err != nil {
		return err
	}
	for _, entry := range entries {
		var err error
		if entry.Type == "dir" {
			err = deleteGiteaFolder(repository, branch, entry.Path)
		} else {
			err = deleteGiteaFile(repository, branch, entry.Path)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// platformHubFeatureToggleEnabled reports whether the test server has a feature toggle on.
func platformHubFeatureToggleEnabled(t *testing.T, name string) bool {
	t.Helper()
	var toggles struct {
		FeatureToggles []struct {
			Name      string
			IsEnabled bool
		}
	}
	if err := sendAPIJSON(http.MethodGet, "/api/configuration/feature-toggles", nil, &toggles); err != nil {
		t.Fatalf("reading feature toggles: %s", err)
	}
	for _, toggle := range toggles.FeatureToggles {
		if toggle.Name == name {
			return toggle.IsEnabled
		}
	}
	return false
}

// requirePlatformHubFeatureToggles skips the test unless the test server has every feature toggle on.
func requirePlatformHubFeatureToggles(t *testing.T, names ...string) {
	t.Helper()
	for _, name := range names {
		if !platformHubFeatureToggleEnabled(t, name) {
			t.Skipf("the test server does not have the %q feature toggle on", name)
		}
	}
}

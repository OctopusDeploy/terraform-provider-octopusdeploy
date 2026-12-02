package octopusdeploy_framework

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/actions"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/filters"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

type gitTriggerTestConfig struct {
	name         string
	description  string // empty leaves the attribute out
	isDisabled   string // empty leaves the attribute out
	includePaths []string
	excludePaths []string
	dependency   string // empty means the step's "manifests" dependency
}

func TestAccOctopusDeployGitTrigger(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_git_trigger." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	newName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	created := gitTriggerTestConfig{
		name:         name,
		description:  "Created by Terraform",
		isDisabled:   "false",
		includePaths: []string{"src/**", "charts/**"},
		excludePaths: []string{"docs/**"},
	}
	updated := gitTriggerTestConfig{
		name:         newName,
		description:  "Updated by Terraform",
		isDisabled:   "true",
		includePaths: []string{"deploy/**"},
		excludePaths: []string{"README.md", "docs/**"},
	}
	// The description stays, see TestAccOctopusDeployGitTriggerClearDescription.
	minimal := gitTriggerTestConfig{
		name:         newName,
		description:  "Updated by Terraform",
		includePaths: []string{},
		excludePaths: []string{},
	}
	rejected := minimal
	rejected.dependency = "missing"

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccGitTriggerCheckDestroy(space),
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccGitTriggerConfig(space, localName, created),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(prefix, "id"),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckResourceAttr(prefix, "description", "Created by Terraform"),
					resource.TestCheckResourceAttr(prefix, "space_id", space.ID),
					resource.TestCheckResourceAttrPair(prefix, "project_id", "octopusdeploy_project."+localName, "id"),
					resource.TestCheckResourceAttrPair(prefix, "channel_id", "octopusdeploy_channel."+localName, "id"),
					resource.TestCheckResourceAttr(prefix, "is_disabled", "false"),
					resource.TestCheckResourceAttr(prefix, "sources.#", "1"),
					resource.TestCheckResourceAttrPair(prefix, "sources.0.deployment_action_slug", "octopusdeploy_process_step."+localName, "slug"),
					resource.TestCheckResourceAttr(prefix, "sources.0.git_dependency_name", "manifests"),
					resource.TestCheckResourceAttr(prefix, "sources.0.include_file_paths.#", "2"),
					resource.TestCheckResourceAttr(prefix, "sources.0.include_file_paths.0", "src/**"),
					resource.TestCheckResourceAttr(prefix, "sources.0.include_file_paths.1", "charts/**"),
					resource.TestCheckResourceAttr(prefix, "sources.0.exclude_file_paths.#", "1"),
					resource.TestCheckResourceAttr(prefix, "sources.0.exclude_file_paths.0", "docs/**"),
					testAccGitTriggerMatchesServer(space, prefix, localName, created),
				),
			},
			{
				Config: testAccGitTriggerConfig(space, localName, updated),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "name", newName),
					resource.TestCheckResourceAttr(prefix, "description", "Updated by Terraform"),
					resource.TestCheckResourceAttr(prefix, "is_disabled", "true"),
					resource.TestCheckResourceAttr(prefix, "sources.0.include_file_paths.#", "1"),
					resource.TestCheckResourceAttr(prefix, "sources.0.include_file_paths.0", "deploy/**"),
					resource.TestCheckResourceAttr(prefix, "sources.0.exclude_file_paths.#", "2"),
					testAccGitTriggerMatchesServer(space, prefix, localName, updated),
				),
			},
			{
				ResourceName:      prefix,
				ImportState:       true,
				ImportStateVerify: true,
				// Read leaves the description alone, as reading it back would show a lasting diff after clearing it.
				ImportStateVerifyIgnore: []string{"description"},
			},
			{
				// Leaving out is_disabled resets it, and the path lists can be emptied.
				Config: testAccGitTriggerConfig(space, localName, minimal),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "is_disabled", "false"),
					resource.TestCheckResourceAttr(prefix, "sources.0.include_file_paths.#", "0"),
					resource.TestCheckResourceAttr(prefix, "sources.0.exclude_file_paths.#", "0"),
					testAccGitTriggerMatchesServer(space, prefix, localName, minimal),
				),
			},
			{
				// The server rejects an unknown Git dependency, and the update must report it.
				Config:      testAccGitTriggerConfig(space, localName, rejected),
				ExpectError: regexp.MustCompile(`(?s)Git dependency 'missing'.*does\s+not\s+exist`),
			},
		},
	})
}

func TestAccOctopusDeployGitTriggerClearDescription(t *testing.T) {
	t.Skip("go-octopusdeploy omits an empty trigger description and the server then keeps the old one")

	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_git_trigger." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	withDescription := gitTriggerTestConfig{name: name, description: "Created by Terraform", includePaths: []string{}, excludePaths: []string{}}
	withoutDescription := gitTriggerTestConfig{name: name, includePaths: []string{}, excludePaths: []string{}}

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccGitTriggerCheckDestroy(space),
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccGitTriggerConfig(space, localName, withDescription),
				Check:  testAccGitTriggerMatchesServer(space, prefix, localName, withDescription),
			},
			{
				Config: testAccGitTriggerConfig(space, localName, withoutDescription),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "description", ""),
					testAccGitTriggerMatchesServer(space, prefix, localName, withoutDescription),
				),
			},
		},
	})
}

// testAccGitTriggerMatchesServer reads the trigger back through the API and compares it with the configuration.
func testAccGitTriggerMatchesServer(space *TestSpace, prefix, localName string, want gitTriggerTestConfig) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[prefix]
		if !ok {
			return fmt.Errorf("not found: %s", prefix)
		}
		channel := s.RootModule().Resources["octopusdeploy_channel."+localName]
		step := s.RootModule().Resources["octopusdeploy_process_step."+localName]

		trigger, err := space.Client.ProjectTriggers.GetByID(rs.Primary.ID)
		if err != nil {
			return err
		}

		if trigger.Name != want.name {
			return fmt.Errorf("name: got %q, want %q", trigger.Name, want.name)
		}
		if trigger.Description != want.description {
			return fmt.Errorf("description: got %q, want %q", trigger.Description, want.description)
		}
		if trigger.IsDisabled != (want.isDisabled == "true") {
			return fmt.Errorf("is_disabled: got %t, want %s", trigger.IsDisabled, want.isDisabled)
		}

		action, ok := trigger.Action.(*actions.CreateReleaseAction)
		if !ok {
			return fmt.Errorf("action: got %T, want a create release action", trigger.Action)
		}
		if action.ChannelID != channel.Primary.ID {
			return fmt.Errorf("channel: got %q, want %q", action.ChannelID, channel.Primary.ID)
		}

		filter, ok := trigger.Filter.(*filters.GitTriggerFilter)
		if !ok {
			return fmt.Errorf("filter: got %T, want a Git trigger filter", trigger.Filter)
		}
		if len(filter.Sources) != 1 {
			return fmt.Errorf("sources: got %d, want 1", len(filter.Sources))
		}
		source := filter.Sources[0]
		if source.DeploymentActionSlug != step.Primary.Attributes["slug"] || source.GitDependencyName != "manifests" {
			return fmt.Errorf("source: got %s/%s, want %s/manifests", source.DeploymentActionSlug, source.GitDependencyName, step.Primary.Attributes["slug"])
		}
		if got, want := strings.Join(source.IncludeFilePaths, ","), strings.Join(want.includePaths, ","); got != want {
			return fmt.Errorf("include paths: got %q, want %q", got, want)
		}
		if got, want := strings.Join(source.ExcludeFilePaths, ","), strings.Join(want.excludePaths, ","); got != want {
			return fmt.Errorf("exclude paths: got %q, want %q", got, want)
		}
		return nil
	}
}

func testAccGitTriggerCheckDestroy(space *TestSpace) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, rs := range s.RootModule().Resources {
			if rs.Type != "octopusdeploy_git_trigger" {
				continue
			}
			if trigger, err := space.Client.ProjectTriggers.GetByID(rs.Primary.ID); err == nil && trigger != nil {
				return fmt.Errorf("git trigger (%s) still exists", rs.Primary.ID)
			}
		}
		return nil
	}
}

func testAccGitTriggerConfig(space *TestSpace, localName string, c gitTriggerTestConfig) string {
	dependency := c.dependency
	if dependency == "" {
		dependency = "manifests"
	}
	optional := ""
	if c.description != "" {
		optional += fmt.Sprintf("\n  description = %q", c.description)
	}
	if c.isDisabled != "" {
		optional += fmt.Sprintf("\n  is_disabled = %s", c.isDisabled)
	}

	return space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_project" "%[1]s" {
  name             = "git-trigger-%[1]s"
  lifecycle_id     = "%[2]s"
  project_group_id = "%[3]s"
}

resource "octopusdeploy_channel" "%[1]s" {
  name       = "git-trigger-%[1]s"
  project_id = octopusdeploy_project.%[1]s.id
}

resource "octopusdeploy_process" "%[1]s" {
  project_id = octopusdeploy_project.%[1]s.id
}

resource "octopusdeploy_process_step" "%[1]s" {
  process_id = octopusdeploy_process.%[1]s.id
  name       = "Run script"
  type       = "Octopus.Script"
  execution_properties = {
    "Octopus.Action.RunOnServer"         = "True"
    "Octopus.Action.Script.ScriptSource" = "Inline"
    "Octopus.Action.Script.Syntax"       = "Bash"
    "Octopus.Action.Script.ScriptBody"   = "echo hello"
  }
  git_dependencies = {
    "manifests" = {
      repository_uri      = "https://example.com/manifests.git"
      default_branch      = "main"
      git_credential_type = "Anonymous"
      # Left out, the process step reads it back as "" and fails apply.
      github_connection_id = ""
    }
  }
}

resource "octopusdeploy_git_trigger" "%[1]s" {
  name       = "%[4]s"
  project_id = octopusdeploy_project.%[1]s.id
  channel_id = octopusdeploy_channel.%[1]s.id%[5]s
  sources = [{
    deployment_action_slug = octopusdeploy_process_step.%[1]s.slug
    git_dependency_name    = "%[8]s"
    include_file_paths     = %[6]s
    exclude_file_paths     = %[7]s
  }]
}
`, localName, space.LifecycleID, space.ProjectGroupID, c.name, optional, gitTriggerPathList(c.includePaths), gitTriggerPathList(c.excludePaths), dependency)
}

func gitTriggerPathList(values []string) string {
	quoted := make([]string, len(values))
	for i, v := range values {
		quoted[i] = fmt.Sprintf("%q", v)
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

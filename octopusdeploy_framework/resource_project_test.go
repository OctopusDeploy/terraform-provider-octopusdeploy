package octopusdeploy_framework

import (
	"context"
	"fmt"
	"net/url"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/credentials"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/projects"
	internaltest "github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/test"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAccProjectBasic(t *testing.T) {
	lifecycleTestOptions := internaltest.NewLifecycleTestOptions()
	projectGroupTestOptions := internaltest.NewProjectGroupTestOptions()
	projectTestOptions := internaltest.NewProjectTestOptions(lifecycleTestOptions, projectGroupTestOptions)
	projectTestOptions.Resource.IsDisabled = true

	resource.Test(t, resource.TestCase{
		CheckDestroy: resource.ComposeTestCheckFunc(
			testAccProjectCheckDestroy,
			testAccProjectGroupCheckDestroy,
			testAccLifecycleCheckDestroy,
		),
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccCheckLifecycleExists(lifecycleTestOptions.Resource.Name),
					testProjectGroupExists(projectGroupTestOptions.QualifiedName),
					testAccProjectCheckExists(),
					resource.TestCheckResourceAttr(projectTestOptions.QualifiedName, "description", projectTestOptions.Resource.Description),
					resource.TestCheckResourceAttr(projectTestOptions.QualifiedName, "name", projectTestOptions.Resource.Name),
				),
				Config: internaltest.GetConfiguration([]string{
					internaltest.LifecycleConfiguration(lifecycleTestOptions),
					internaltest.ProjectGroupConfiguration(projectGroupTestOptions),
					internaltest.ProjectConfiguration(projectTestOptions),
				}),
			},
		},
	})
}

func testAccProjectGroupCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_project_group" {
			continue
		}

		if projectGroup, err := octoClient.ProjectGroups.GetByID(rs.Primary.ID); err == nil {
			return fmt.Errorf("project group (%s) still exists", projectGroup.GetID())
		}
	}

	return nil
}

func testProjectGroupExists(resourceName string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("Not found: %s", resourceName)
		}

		if _, err := octoClient.ProjectGroups.GetByID(rs.Primary.ID); err != nil {
			return err
		}

		return nil
	}
}

func TestAccProjectWithUpdate(t *testing.T) {
	lifecycleLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	lifecycleName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectGroupLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectGroupName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_project." + localName

	description := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy: resource.ComposeTestCheckFunc(
			testAccProjectCheckDestroy,
			testAccLifecycleCheckDestroy,
		),
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccProjectCheckExists(),
					resource.TestCheckResourceAttr(prefix, "description", description),
					resource.TestCheckResourceAttr(prefix, "name", name),
				),
				Config: testAccProjectBasic(lifecycleLocalName, lifecycleName, projectGroupLocalName, projectGroupName, localName, name, description, 2),
			},
			{
				Check: resource.ComposeTestCheckFunc(
					testAccProjectCheckExists(),
					resource.TestCheckResourceAttr(prefix, "description", description),
					resource.TestCheckResourceAttr(prefix, "name", name),
					resource.TestCheckNoResourceAttr(prefix, "deployment_step.0.windows_service.0.step_name"),
					resource.TestCheckNoResourceAttr(prefix, "deployment_step.0.windows_service.1.step_name"),
					resource.TestCheckNoResourceAttr(prefix, "deployment_step.0.iis_website.0.step_name"),
				),
				Config: testAccProjectBasic(lifecycleLocalName, lifecycleName, projectGroupLocalName, projectGroupName, localName, name, description, 3),
			},
		},
	})
}

func TestAccProjectAdditionalSettings(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_project." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	config := func(projectAttributes string) string {
		return space.ProviderConfig() + fmt.Sprintf(`
			resource "octopusdeploy_project" "donor" {
				name             = "%[1]s-donor"
				lifecycle_id     = "%[2]s"
				project_group_id = "%[3]s"
			}

			resource "octopusdeploy_runbook" "donor" {
				project_id = octopusdeploy_project.donor.id
				name       = "Provision"
			}

			resource "octopusdeploy_project" "%[4]s" {
				name             = "%[1]s"
				lifecycle_id     = "%[2]s"
				project_group_id = "%[3]s"
				%[5]s
			}`, name, space.LifecycleID, space.ProjectGroupID, localName, projectAttributes)
	}
	extensionSettings := func(suffix string, enabled bool) string {
		return fmt.Sprintf(`
				jira_service_management_extension_settings {
					connection_id             = "jsm-connection-%[1]s"
					is_enabled                = %[2]v
					service_desk_project_name = "desk-%[1]s"
				}

				servicenow_extension_settings {
					connection_id                       = "snow-connection-%[1]s"
					is_enabled                          = %[2]v
					is_state_automatically_transitioned = %[2]v
					standard_change_template_name       = "template-%[1]s"
				}`, suffix, enabled)
	}
	checkOnServer := func(template string, discrete bool, extensionCount int) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			project, err := projects.GetByID(space.Client, space.ID, s.RootModule().Resources[prefix].Primary.ID)
			if err != nil {
				return err
			}
			if project.DeploymentChangesTemplate != template || project.IsDiscreteChannelRelease != discrete || len(project.ExtensionSettings) != extensionCount {
				return fmt.Errorf("project on the server has template %q, discrete %v, %d extension settings",
					project.DeploymentChangesTemplate, project.IsDiscreteChannelRelease, len(project.ExtensionSettings))
			}
			return nil
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config(`
				deployment_changes_template = "first template"
				is_discrete_channel_release = true` + extensionSettings("one", true)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "deployment_changes_template", "first template"),
					resource.TestCheckResourceAttr(prefix, "discrete_channel_release", "true"),
					resource.TestCheckResourceAttr(prefix, "is_discrete_channel_release", "true"),
					resource.TestCheckResourceAttr(prefix, "jira_service_management_extension_settings.#", "1"),
					resource.TestCheckResourceAttr(prefix, "jira_service_management_extension_settings.0.connection_id", "jsm-connection-one"),
					resource.TestCheckResourceAttr(prefix, "jira_service_management_extension_settings.0.is_enabled", "true"),
					resource.TestCheckResourceAttr(prefix, "jira_service_management_extension_settings.0.service_desk_project_name", "desk-one"),
					resource.TestCheckResourceAttr(prefix, "servicenow_extension_settings.#", "1"),
					resource.TestCheckResourceAttr(prefix, "servicenow_extension_settings.0.connection_id", "snow-connection-one"),
					resource.TestCheckResourceAttr(prefix, "servicenow_extension_settings.0.is_enabled", "true"),
					resource.TestCheckResourceAttr(prefix, "servicenow_extension_settings.0.is_state_automatically_transitioned", "true"),
					resource.TestCheckResourceAttr(prefix, "servicenow_extension_settings.0.standard_change_template_name", "template-one"),
					checkOnServer("first template", true, 2),
				),
			},
			{
				Config: config(`
				deployment_changes_template = "second template"
				is_discrete_channel_release = false` + extensionSettings("two", false)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "deployment_changes_template", "second template"),
					resource.TestCheckResourceAttr(prefix, "is_discrete_channel_release", "false"),
					resource.TestCheckResourceAttr(prefix, "discrete_channel_release", "false"),
					resource.TestCheckResourceAttr(prefix, "jira_service_management_extension_settings.0.connection_id", "jsm-connection-two"),
					resource.TestCheckResourceAttr(prefix, "jira_service_management_extension_settings.0.is_enabled", "false"),
					resource.TestCheckResourceAttr(prefix, "servicenow_extension_settings.0.connection_id", "snow-connection-two"),
					resource.TestCheckResourceAttr(prefix, "servicenow_extension_settings.0.is_state_automatically_transitioned", "false"),
					checkOnServer("second template", false, 2),
				),
			},
			{
				ResourceName:      prefix,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: config(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "jira_service_management_extension_settings.#", "0"),
					resource.TestCheckResourceAttr(prefix, "servicenow_extension_settings.#", "0"),
					checkOnServer("second template", false, 0),
				),
			},
		},
	})
}

// Both attributes map to IsDiscreteChannelRelease. Changing one used to leave the other at its old planned
// value, which failed with an inconsistent result after apply.
func TestAccProjectDiscreteChannelRelease(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_project." + localName
	config := func(attribute string) string {
		return space.ProviderConfig() + fmt.Sprintf(`
			resource "octopusdeploy_project" "%s" {
				name             = "%s"
				lifecycle_id     = "%s"
				project_group_id = "%s"
				%s
			}`, localName, localName, space.LifecycleID, space.ProjectGroupID, attribute)
	}
	checks := func(value bool) resource.TestCheckFunc {
		return resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr(prefix, "discrete_channel_release", fmt.Sprint(value)),
			resource.TestCheckResourceAttr(prefix, "is_discrete_channel_release", fmt.Sprint(value)),
			func(s *terraform.State) error {
				project, err := projects.GetByID(space.Client, space.ID, s.RootModule().Resources[prefix].Primary.ID)
				if err != nil {
					return err
				}
				if project.IsDiscreteChannelRelease != value {
					return fmt.Errorf("IsDiscreteChannelRelease on the server = %v, want %v", project.IsDiscreteChannelRelease, value)
				}
				return nil
			},
		)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{Config: config("is_discrete_channel_release = true"), Check: checks(true)},
			{Config: config("is_discrete_channel_release = false"), Check: checks(false)},
			{Config: config("discrete_channel_release = true"), Check: checks(true)},
			{Config: config("discrete_channel_release = false"), Check: checks(false)},
			{Config: config(""), Check: checks(false)},
		},
	})
}

// Ephemeral environment runbooks must belong to the project itself, so the test looks them up with
// data sources to avoid a dependency cycle. The server ignores these fields on create, so they are set
// on an update.
func TestAccProjectProvisioningRunbooksAndClonedFrom(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_project." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	config := func(lookups string, projectAttributes string) string {
		return space.ProviderConfig() + fmt.Sprintf(`
			resource "octopusdeploy_project" "donor" {
				name             = "%[1]s-donor"
				lifecycle_id     = "%[2]s"
				project_group_id = "%[3]s"
			}

			resource "octopusdeploy_project" "%[4]s" {
				name             = "%[1]s"
				lifecycle_id     = "%[2]s"
				project_group_id = "%[3]s"
				%[5]s
			}

			resource "octopusdeploy_runbook" "setup" {
				project_id = octopusdeploy_project.%[4]s.id
				name       = "Setup environment"
			}

			resource "octopusdeploy_runbook" "teardown" {
				project_id = octopusdeploy_project.%[4]s.id
				name       = "Teardown environment"
			}
			%[6]s`, name, space.LifecycleID, space.ProjectGroupID, localName, projectAttributes, lookups)
	}
	lookups := `
			data "octopusdeploy_runbooks" "setup" {
				partial_name = "Setup environment"
			}

			data "octopusdeploy_runbooks" "teardown" {
				partial_name = "Teardown environment"
			}`
	checkOnServer := func(provisioning, deprovisioning, clonedFrom string) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			project, err := projects.GetByID(space.Client, space.ID, s.RootModule().Resources[prefix].Primary.ID)
			if err != nil {
				return err
			}
			attr := func(r, a string) string {
				if r == "" {
					return ""
				}
				return s.RootModule().Resources[r].Primary.Attributes[a]
			}
			want := []string{attr(provisioning, "id"), attr(deprovisioning, "id"), attr(clonedFrom, "id")}
			got := []string{project.ProvisioningRunbookID, project.DeprovisioningRunbookID, project.ClonedFromProjectID}
			for i := range want {
				if got[i] != want[i] {
					return fmt.Errorf("project on the server has provisioning/deprovisioning/cloned from %v, want %v", got, want)
				}
			}
			return nil
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config("", ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(prefix, "provisioning_runbook_id"),
					resource.TestCheckNoResourceAttr(prefix, "cloned_from_project_id"),
				),
			},
			{
				Config: config(lookups, `
				provisioning_runbook_id   = data.octopusdeploy_runbooks.setup.runbooks[0].id
				deprovisioning_runbook_id = data.octopusdeploy_runbooks.teardown.runbooks[0].id
				cloned_from_project_id    = octopusdeploy_project.donor.id`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(prefix, "provisioning_runbook_id", "octopusdeploy_runbook.setup", "id"),
					resource.TestCheckResourceAttrPair(prefix, "deprovisioning_runbook_id", "octopusdeploy_runbook.teardown", "id"),
					resource.TestCheckResourceAttrPair(prefix, "cloned_from_project_id", "octopusdeploy_project.donor", "id"),
					checkOnServer("octopusdeploy_runbook.setup", "octopusdeploy_runbook.teardown", "octopusdeploy_project.donor"),
				),
			},
			{
				Config: config(lookups, `
				provisioning_runbook_id   = data.octopusdeploy_runbooks.teardown.runbooks[0].id
				deprovisioning_runbook_id = data.octopusdeploy_runbooks.setup.runbooks[0].id
				cloned_from_project_id    = octopusdeploy_project.donor.id`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrPair(prefix, "provisioning_runbook_id", "octopusdeploy_runbook.teardown", "id"),
					resource.TestCheckResourceAttrPair(prefix, "deprovisioning_runbook_id", "octopusdeploy_runbook.setup", "id"),
					checkOnServer("octopusdeploy_runbook.teardown", "octopusdeploy_runbook.setup", "octopusdeploy_project.donor"),
				),
			},
			{
				ResourceName:      prefix,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: config(lookups, ""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(prefix, "provisioning_runbook_id"),
					resource.TestCheckNoResourceAttr(prefix, "deprovisioning_runbook_id"),
					resource.TestCheckNoResourceAttr(prefix, "cloned_from_project_id"),
					checkOnServer("", "", ""),
				),
			},
		},
	})
}

func testAccProjectBasic(lifecycleLocalName string, lifecycleName string, projectGroupLocalName string, projectGroupName string, localName string, name string, description string, templateCount int) string {
	projectGroup := internaltest.NewProjectGroupTestOptions()
	projectGroup.LocalName = projectGroupLocalName
	projectGroup.Resource.Name = projectGroupName

	var templates string
	for i := 0; i < templateCount; i++ {
		templates += fmt.Sprintf("\ntemplate {\n\t\t\t\tname          = \"%d\"\n\t\t\t\tdisplay_settings = {\n\t\t\t\t\t\"Octopus.ControlType\": \"SingleLineText\"\n\t\t\t\t}\n\t\t\t}\n", i)
	}

	return fmt.Sprintf(testAccLifecycle(lifecycleLocalName, lifecycleName)+"\n"+
		internaltest.ProjectGroupConfiguration(projectGroup)+"\n"+
		`resource "octopusdeploy_project" "%s" {
			description      = "%s"
			lifecycle_id     = octopusdeploy_lifecycle.%s.id
			name             = "%s"
			project_group_id = octopusdeploy_project_group.%s.id

			%s
			
			versioning_strategy {
				template = "#{Octopus.Version.LastMajor}.#{Octopus.Version.LastMinor}.#{Octopus.Version.LastPatch}.#{Octopus.Version.NextRevision}"
			}

			connectivity_policy {
				allow_deployments_to_no_targets = true
				skip_machine_behavior           = "None"
			}

		}`, localName, description, lifecycleLocalName, name, projectGroupLocalName, templates)
}

func testAccProjectCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_project" {
			continue
		}

		if project, err := projects.GetByID(octoClient, octoClient.GetSpaceID(), rs.Primary.ID); err == nil {
			return fmt.Errorf("project (%s) still exists", project.GetID())
		}
	}

	return nil
}

func testAccProjectCheckExists() resource.TestCheckFunc {
	return func(s *terraform.State) error {

		for _, r := range s.RootModule().Resources {
			if r.Type == "octopusdeploy_project" {
				if _, err := projects.GetByID(octoClient, octoClient.GetSpaceID(), r.Primary.ID); err != nil {
					return fmt.Errorf("error retrieving project with ID %s: %s", r.Primary.ID, err)
				}
			}
		}
		return nil
	}
}

func TestAccProjectWithTags(t *testing.T) {

	lifecycleLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	lifecycleName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectGroupLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectGroupName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	tagSetLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	tagSetName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	tagLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	tagName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_project." + projectLocalName

	resource.Test(t, resource.TestCase{
		CheckDestroy: resource.ComposeTestCheckFunc(
			testAccProjectCheckDestroy,
			testAccProjectGroupCheckDestroy,
			testAccLifecycleCheckDestroy,
		),
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccProjectCheckExists(),
					resource.TestCheckResourceAttr(prefix, "name", projectName),
					resource.TestCheckResourceAttr(prefix, "description", projectDescription),
					resource.TestCheckResourceAttr(prefix, "project_tags.#", "1"),
				),
				Config: testAccProjectWithTags(lifecycleLocalName, lifecycleName, projectGroupLocalName, projectGroupName,
					tagSetLocalName, tagSetName, tagLocalName, tagName, projectLocalName, projectName, projectDescription),
			},
		},
	})
}

func testAccProjectWithTags(lifecycleLocalName, lifecycleName, projectGroupLocalName, projectGroupName,
	tagSetLocalName, tagSetName, tagLocalName, tagName, projectLocalName, projectName, projectDescription string) string {
	projectGroup := internaltest.NewProjectGroupTestOptions()
	projectGroup.LocalName = projectGroupLocalName
	projectGroup.Resource.Name = projectGroupName

	return fmt.Sprintf(testAccLifecycle(lifecycleLocalName, lifecycleName)+"\n"+
		internaltest.ProjectGroupConfiguration(projectGroup)+"\n"+
		`resource "octopusdeploy_tag_set" "%s" {
			name        = "%s"
			description = "Tag set for project testing"
			scopes      = ["Project"]
		}

		resource "octopusdeploy_tag" "%s" {
			name        = "%s"
			color       = "#6e6e6e"
			description = "Test tag for project"
			tag_set_id  = octopusdeploy_tag_set.%s.id
		}

		resource "octopusdeploy_project" "%s" {
			name             = "%s"
			description      = "%s"
			lifecycle_id     = octopusdeploy_lifecycle.%s.id
			project_group_id = octopusdeploy_project_group.%s.id
			project_tags     = [octopusdeploy_tag.%s.canonical_tag_name]
		}`,
		tagSetLocalName, tagSetName,
		tagLocalName, tagName, tagSetLocalName,
		projectLocalName, projectName, projectDescription, lifecycleLocalName, projectGroupLocalName, tagLocalName)
}

func TestProcessPersistenceSettings_GitHubApp(t *testing.T) {
	ctx := context.Background()

	connectionID := "GitHubAppConnections-1"
	repoURL, _ := url.Parse("https://github.com/example/repo")

	project := projects.NewProject("test", "lifecycle-1", "group-1")
	project.PersistenceSettings = projects.NewGitPersistenceSettings(
		".octopus",
		credentials.NewGitHubApp(connectionID),
		"main",
		[]string{},
		repoURL,
	)

	model := &projectResourceModel{}
	diags := processPersistenceSettings(ctx, project, model)

	require.False(t, diags.HasError())
	assert.True(t, model.IsVersionControlled.ValueBool())

	assert.False(t, model.GitGitHubAppPersistenceSettings.IsNull())
	assert.True(t, model.GitLibraryPersistenceSettings.IsNull())
	assert.True(t, model.GitUsernamePasswordPersistenceSettings.IsNull())
	assert.True(t, model.GitAnonymousPersistenceSettings.IsNull())

	var appSettings []gitGitHubAppPersistenceSettingsModel
	diags = model.GitGitHubAppPersistenceSettings.ElementsAs(ctx, &appSettings, false)
	require.False(t, diags.HasError())
	require.Len(t, appSettings, 1)
	assert.Equal(t, connectionID, appSettings[0].GitHubConnectionID.ValueString())
	assert.Equal(t, "https://github.com/example/repo", appSettings[0].URL.ValueString())
	assert.Equal(t, ".octopus", appSettings[0].BasePath.ValueString())
	assert.Equal(t, "main", appSettings[0].DefaultBranch.ValueString())
}

func TestExpandGitGitHubAppPersistenceSettings(t *testing.T) {
	ctx := context.Background()

	connectionID := "GitHubAppConnections-1"

	model := gitGitHubAppPersistenceSettingsModel{
		GitHubConnectionID: types.StringValue(connectionID),
		URL:                types.StringValue("https://github.com/example/repo"),
		BasePath:           types.StringValue(".octopus"),
		DefaultBranch:      types.StringValue("main"),
		ProtectedBranches:  types.SetValueMust(types.StringType, []attr.Value{}),
	}

	settings := expandGitGitHubAppPersistenceSettings(ctx, model)

	assert.Equal(t, ".octopus", settings.BasePath())
	assert.Equal(t, "main", settings.DefaultBranch())
	assert.Equal(t, "https://github.com/example/repo", settings.URL().String())

	cred := settings.Credential()
	require.NotNil(t, cred)
	assert.Equal(t, credentials.GitCredentialTypeGitHubApp, cred.Type())

	gitHubAppCred, ok := cred.(*credentials.GitHubApp)
	require.True(t, ok)
	assert.Equal(t, connectionID, gitHubAppCred.ID)
}

func TestProcessPersistenceSettings_UsernamePassword(t *testing.T) {
	ctx := context.Background()

	repoURL, _ := url.Parse("https://github.com/example/repo")

	project := projects.NewProject("test", "lifecycle-1", "group-1")
	project.PersistenceSettings = projects.NewGitPersistenceSettings(
		".octopus",
		credentials.NewUsernamePassword("git-user", core.NewSensitiveValue("secret")),
		"main",
		[]string{},
		repoURL,
	)

	model := &projectResourceModel{}
	diags := processPersistenceSettings(ctx, project, model)

	require.False(t, diags.HasError())
	assert.True(t, model.IsVersionControlled.ValueBool())

	assert.True(t, model.GitGitHubAppPersistenceSettings.IsNull())
	assert.True(t, model.GitLibraryPersistenceSettings.IsNull())
	assert.False(t, model.GitUsernamePasswordPersistenceSettings.IsNull())
	assert.True(t, model.GitAnonymousPersistenceSettings.IsNull())

	var settings []gitUsernamePasswordPersistenceSettingsModel
	diags = model.GitUsernamePasswordPersistenceSettings.ElementsAs(ctx, &settings, false)
	require.False(t, diags.HasError())
	require.Len(t, settings, 1)
	assert.Equal(t, "git-user", settings[0].Username.ValueString())
	assert.Equal(t, "secret", settings[0].Password.ValueString())
	assert.Equal(t, "https://github.com/example/repo", settings[0].URL.ValueString())
	assert.Equal(t, ".octopus", settings[0].BasePath.ValueString())
	assert.Equal(t, "main", settings[0].DefaultBranch.ValueString())
}

func TestExpandGitUsernamePasswordPersistenceSettings(t *testing.T) {
	ctx := context.Background()

	model := gitUsernamePasswordPersistenceSettingsModel{
		URL:               types.StringValue("https://github.com/example/repo"),
		Username:          types.StringValue("git-user"),
		Password:          types.StringValue("secret"),
		BasePath:          types.StringValue(".octopus"),
		DefaultBranch:     types.StringValue("main"),
		ProtectedBranches: types.SetValueMust(types.StringType, []attr.Value{}),
	}

	settings := expandGitUsernamePasswordPersistenceSettings(ctx, model)

	assert.Equal(t, ".octopus", settings.BasePath())
	assert.Equal(t, "main", settings.DefaultBranch())
	assert.Equal(t, "https://github.com/example/repo", settings.URL().String())

	cred := settings.Credential()
	require.NotNil(t, cred)
	assert.Equal(t, credentials.GitCredentialTypeUsernamePassword, cred.Type())

	upCred, ok := cred.(*credentials.UsernamePassword)
	require.True(t, ok)
	assert.Equal(t, "git-user", upCred.Username)
	require.NotNil(t, upCred.Password)
	require.NotNil(t, upCred.Password.NewValue)
	assert.Equal(t, "secret", *upCred.Password.NewValue)
}

func TestCaCDeploymentSettingsChanged(t *testing.T) {
	connectivityType := types.ObjectType{AttrTypes: getConnectivityPolicyAttrTypes()}
	versioningType := types.ObjectType{AttrTypes: getVersioningStrategyAttrTypes()}
	baseline := projectResourceModel{
		DefaultGuidedFailureMode:        types.StringValue("EnvironmentDefault"),
		DefaultToSkipIfAlreadyInstalled: types.BoolValue(false),
		DeploymentChangesTemplate:       types.StringValue("changes"),
		ReleaseNotesTemplate:            types.StringValue("notes"),
		ConnectivityPolicy:              types.ListNull(connectivityType),
		VersioningStrategy:              types.ListNull(versioningType),
	}

	assert.False(t, caCDeploymentSettingsChanged(baseline, baseline))

	tests := map[string]func(*projectResourceModel){
		"guided failure mode": func(model *projectResourceModel) {
			model.DefaultGuidedFailureMode = types.StringValue("Off")
		},
		"skip if installed": func(model *projectResourceModel) {
			model.DefaultToSkipIfAlreadyInstalled = types.BoolValue(true)
		},
		"deployment changes template": func(model *projectResourceModel) {
			model.DeploymentChangesTemplate = types.StringValue("updated changes")
		},
		"release notes template": func(model *projectResourceModel) {
			model.ReleaseNotesTemplate = types.StringValue("updated notes")
		},
		"connectivity policy": func(model *projectResourceModel) {
			model.ConnectivityPolicy = types.ListValueMust(connectivityType, []attr.Value{})
		},
		"versioning strategy": func(model *projectResourceModel) {
			model.VersioningStrategy = types.ListValueMust(versioningType, []attr.Value{})
		},
	}

	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			plan := baseline
			mutate(&plan)
			assert.True(t, caCDeploymentSettingsChanged(plan, baseline))
		})
	}
}

func TestGitDefaultBranchRequiresConfiguredGitBranch(t *testing.T) {
	repositoryURL, err := url.Parse("https://github.com/example/repository")
	require.NoError(t, err)

	validSettings := projects.NewGitPersistenceSettings(
		".octopus",
		credentials.NewAnonymous(),
		"feature/cac",
		nil,
		repositoryURL,
	)
	emptyBranchSettings := projects.NewGitPersistenceSettings(
		".octopus",
		credentials.NewAnonymous(),
		"",
		nil,
		repositoryURL,
	)

	branch, err := gitDefaultBranch(validSettings)
	require.NoError(t, err)
	assert.Equal(t, "feature/cac", branch)

	for name, settings := range map[string]projects.PersistenceSettings{
		"missing settings":  nil,
		"database settings": projects.NewDatabasePersistenceSettings(),
		"empty branch":      emptyBranchSettings,
	} {
		t.Run(name, func(t *testing.T) {
			branch, err := gitDefaultBranch(settings)
			assert.Error(t, err)
			assert.Empty(t, branch)
		})
	}
}

func TestPreserveGitPasswordDoesNotReplaceRemoteMetadata(t *testing.T) {
	remoteURL, err := url.Parse("https://github.com/example/remote")
	require.NoError(t, err)
	configuredURL, err := url.Parse("https://github.com/example/configured")
	require.NoError(t, err)

	remote := projects.NewGitPersistenceSettings(
		".remote",
		credentials.NewUsernamePassword("remote-user", nil),
		"remote-main",
		[]string{"remote-protected"},
		remoteURL,
	)
	configured := projects.NewGitPersistenceSettings(
		".configured",
		credentials.NewUsernamePassword("configured-user", core.NewSensitiveValue("secret")),
		"configured-main",
		[]string{"configured-protected"},
		configuredURL,
	)

	preserveGitPassword(remote, configured)

	assert.Equal(t, ".remote", remote.BasePath())
	assert.Equal(t, "remote-main", remote.DefaultBranch())
	assert.Equal(t, []string{"remote-protected"}, remote.ProtectedBranchNamePatterns())
	assert.Equal(t, remoteURL.String(), remote.URL().String())

	credential, ok := remote.Credential().(*credentials.UsernamePassword)
	require.True(t, ok)
	assert.Equal(t, "remote-user", credential.Username)
	require.NotNil(t, credential.Password)
	require.NotNil(t, credential.Password.NewValue)
	assert.Equal(t, "secret", *credential.Password.NewValue)
}

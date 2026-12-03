package octopusdeploy_framework

import (
	"fmt"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/actiontemplates"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/packages"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"regexp"
	"testing"
)

type stepTemplatePackagePropsTestData struct {
	extract       string
	purpose       string
	selectionMode string
}

type stepTemplatePackageTestData struct {
	packageID          string
	acquisitonLocation string
	feedID             string
	name               string
	version            string
	properties         stepTemplatePackagePropsTestData
}

type stepTemplateParamTestData struct {
	defaultValue    string
	displaySettings map[string]string
	helpText        string
	label           string
	name            string
	id              string
}

type stepTemplateTestData struct {
	localName     string
	prefix        string
	actionType    string
	name          string
	description   string
	stepPackageID string
	packages      []stepTemplatePackageTestData
	parameters    []stepTemplateParamTestData
	properties    map[string]string
}

func TestAccOctopusStepTemplateBasic(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_step_template." + localName
	data := stepTemplateTestData{
		localName:     localName,
		prefix:        prefix,
		actionType:    "Octopus.Script",
		name:          acctest.RandStringFromCharSet(10, acctest.CharSetAlpha),
		description:   acctest.RandStringFromCharSet(20, acctest.CharSetAlpha),
		stepPackageID: "Octopus.Script",
		packages: []stepTemplatePackageTestData{
			{
				packageID:          "force",
				acquisitonLocation: "Server",
				feedID:             "feeds-builtin",
				name:               "mypackage",
				version:            "1.0.0",
				properties: stepTemplatePackagePropsTestData{
					extract:       "True",
					purpose:       "",
					selectionMode: "immediate",
				},
			},
		},
		parameters: []stepTemplateParamTestData{
			{
				defaultValue: "Hello World",
				displaySettings: map[string]string{
					"Octopus.ControlType": "SingleLineText",
				},
				helpText: acctest.RandStringFromCharSet(10, acctest.CharSetAlpha),
				label:    acctest.RandStringFromCharSet(10, acctest.CharSetAlpha),
				name:     acctest.RandStringFromCharSet(10, acctest.CharSetAlpha),
				id:       "621e1584-cdf3-4b67-9204-fc82430c908c",
			},
			{
				defaultValue: "Hello Earth",
				displaySettings: map[string]string{
					"Octopus.ControlType": "SingleLineText",
				},
				helpText: acctest.RandStringFromCharSet(10, acctest.CharSetAlpha),
				label:    acctest.RandStringFromCharSet(10, acctest.CharSetAlpha),
				name:     acctest.RandStringFromCharSet(10, acctest.CharSetAlpha),
				id:       "cd731d21-669a-42e1-81af-048681fd5c69",
			},
		},
		properties: map[string]string{
			"Octopus.Action.Script.ScriptBody":   "echo 'Hello World'",
			"Octopus.Action.Script.ScriptSource": "Inline",
			"Octopus.Action.Script.Syntax":       "Bash",
		},
	}

	resource.Test(t, resource.TestCase{
		CheckDestroy:             func(s *terraform.State) error { return testStepTemplateDestroy(s, localName) },
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testStepTemplateRunScriptBasic(data),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "name", data.name),
					resource.TestCheckResourceAttr(prefix, "packages.0.version", data.packages[0].version),
				),
			},
			{
				// This step changes the name only, leaving packages untouched. The pinned
				// package version must survive this unrelated apply (see issue #290).
				Config: testStepTemplateRunScriptUpdate(data),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "name", data.name+"-updated"),
					resource.TestCheckResourceAttr(prefix, "packages.0.version", data.packages[0].version),
				),
			},
			{
				ResourceName:      prefix,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccOctopusStepTemplatePreservesExternallyPinnedVersion covers the scenario
// from issue #290: a package version pinned outside Terraform (e.g. via the web
// UI) must survive a `terraform apply` that leaves `version` unset in config and
// only changes an unrelated attribute.
func TestAccOctopusStepTemplatePreservesExternallyPinnedVersion(t *testing.T) {
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_step_template." + localName
	var actionTemplateID string
	const pinnedVersion = "1.2.3"

	data := stepTemplateTestData{
		localName:     localName,
		prefix:        prefix,
		actionType:    "Octopus.Script",
		name:          acctest.RandStringFromCharSet(10, acctest.CharSetAlpha),
		description:   acctest.RandStringFromCharSet(20, acctest.CharSetAlpha),
		stepPackageID: "Octopus.Script",
		packages: []stepTemplatePackageTestData{
			{
				packageID:          "force",
				acquisitonLocation: "Server",
				feedID:             "feeds-builtin",
				name:               "mypackage",
				properties: stepTemplatePackagePropsTestData{
					extract:       "True",
					purpose:       "",
					selectionMode: "immediate",
				},
			},
		},
		parameters: []stepTemplateParamTestData{
			{
				defaultValue: "Hello World",
				displaySettings: map[string]string{
					"Octopus.ControlType": "SingleLineText",
				},
				helpText: acctest.RandStringFromCharSet(10, acctest.CharSetAlpha),
				label:    acctest.RandStringFromCharSet(10, acctest.CharSetAlpha),
				name:     acctest.RandStringFromCharSet(10, acctest.CharSetAlpha),
				id:       "621e1584-cdf3-4b67-9204-fc82430c908c",
			},
			{
				defaultValue: "Hello Earth",
				displaySettings: map[string]string{
					"Octopus.ControlType": "SingleLineText",
				},
				helpText: acctest.RandStringFromCharSet(10, acctest.CharSetAlpha),
				label:    acctest.RandStringFromCharSet(10, acctest.CharSetAlpha),
				name:     acctest.RandStringFromCharSet(10, acctest.CharSetAlpha),
				id:       "cd731d21-669a-42e1-81af-048681fd5c69",
			},
		},
		properties: map[string]string{
			"Octopus.Action.Script.ScriptBody":   "echo 'Hello World'",
			"Octopus.Action.Script.ScriptSource": "Inline",
			"Octopus.Action.Script.Syntax":       "Bash",
		},
	}

	resource.Test(t, resource.TestCase{
		CheckDestroy:             func(s *terraform.State) error { return testStepTemplateDestroy(s, localName) },
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				// version is left unset in config - nothing pinned yet.
				Config: testStepTemplateRunScriptBasic(data),
				Check: resource.ComposeTestCheckFunc(
					testAccCaptureActionTemplateID(prefix, &actionTemplateID),
					resource.TestCheckResourceAttr(prefix, "name", data.name),
					resource.TestCheckResourceAttr(prefix, "packages.0.version", ""),
				),
			},
			{
				// Pin a package version directly via the API between plans,
				// simulating a change made through the web UI. The config still
				// leaves `version` unset - per the schema's own description that
				// should preserve whatever is pinned server-side. It must survive
				// this unrelated apply (name change only).
				PreConfig: func() {
					if actionTemplateID == "" {
						t.Fatal("action template ID was not captured")
					}
					at, err := actiontemplates.GetByID(octoClient, octoClient.GetSpaceID(), actionTemplateID)
					if err != nil {
						t.Fatalf("read action template before external pin: %s", err)
					}
					at.Packages[0].Version = pinnedVersion
					if _, err := actiontemplates.Update(octoClient, at); err != nil {
						t.Fatalf("pin package version outside Terraform: %s", err)
					}
				},
				Config: testStepTemplateRunScriptUpdate(data),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "name", data.name+"-updated"),
					resource.TestCheckResourceAttr(prefix, "packages.0.version", pinnedVersion),
				),
			},
		},
	})
}

func TestAccOctopusStepTemplateGitDependencies(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_step_template." + localName

	config := func(dependencies string) string {
		return space.ProviderConfig() + fmt.Sprintf(`
			resource "octopusdeploy_step_template" "%s" {
				action_type     = "Octopus.Script"
				name            = "Git Dependencies"
				step_package_id = "Octopus.Script"
				packages        = []
				parameters      = []
				properties = {
					"Octopus.Action.Script.ScriptSource" = "Inline"
					"Octopus.Action.Script.Syntax"       = "Bash"
					"Octopus.Action.Script.ScriptBody"   = "echo hello"
				}
				git_dependencies = %s
			}`, localName, dependencies)
	}
	checkOnServer := func(uri, branch string, filters int) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			template, err := actiontemplates.GetByID(space.Client, space.ID, s.RootModule().Resources[prefix].Primary.ID)
			if err != nil {
				return err
			}
			if uri == "" {
				if len(template.GitDependencies) != 0 {
					return fmt.Errorf("git dependencies on the server = %+v, want none", template.GitDependencies)
				}
				return nil
			}
			if len(template.GitDependencies) != 1 || template.GitDependencies[0].RepositoryUri != uri ||
				template.GitDependencies[0].DefaultBranch != branch || len(template.GitDependencies[0].FilePathFilters) != filters {
				return fmt.Errorf("git dependencies on the server = %+v", template.GitDependencies)
			}
			return nil
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config(`[{
					repository_uri      = "https://example.com/first.git"
					default_branch      = "main"
					git_credential_type = "Anonymous"
					file_path_filters   = ["scripts/"]
				}]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "git_dependencies.#", "1"),
					resource.TestCheckResourceAttr(prefix, "git_dependencies.0.repository_uri", "https://example.com/first.git"),
					resource.TestCheckResourceAttr(prefix, "git_dependencies.0.default_branch", "main"),
					resource.TestCheckResourceAttr(prefix, "git_dependencies.0.git_credential_type", "Anonymous"),
					resource.TestCheckResourceAttr(prefix, "git_dependencies.0.file_path_filters.0", "scripts/"),
					checkOnServer("https://example.com/first.git", "main", 1),
				),
			},
			{
				Config: config(`[{
					repository_uri      = "https://example.com/second.git"
					default_branch      = "develop"
					git_credential_type = "Anonymous"
				}]`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "git_dependencies.0.repository_uri", "https://example.com/second.git"),
					resource.TestCheckResourceAttr(prefix, "git_dependencies.0.default_branch", "develop"),
					resource.TestCheckResourceAttr(prefix, "git_dependencies.0.file_path_filters.#", "0"),
					checkOnServer("https://example.com/second.git", "develop", 0),
				),
			},
			{
				ResourceName:      prefix,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: config("[]"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "git_dependencies.#", "0"),
					checkOnServer("", "", 0),
				),
			},
		},
	})
}

// A step template made outside Terraform, here with a package that has no SelectionMode as the server allows,
// must import into a state that its matching config plans no change against.
func TestAccOctopusStepTemplateImportCreatedOutsideTerraform(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_step_template." + localName
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	builtInFeeds, err := feeds.Get(space.Client, space.ID, feeds.FeedsQuery{FeedType: "BuiltIn", Take: 1})
	if err != nil || len(builtInFeeds.Items) == 0 {
		t.Fatalf("find the built-in feed: %v", err)
	}
	feedID := builtInFeeds.Items[0].GetID()

	template := actiontemplates.NewActionTemplate(name, "Octopus.Script")
	template.SpaceID = space.ID
	template.Properties = map[string]core.PropertyValue{
		"Octopus.Action.Script.ScriptSource": core.NewPropertyValue("Inline", false),
		"Octopus.Action.Script.Syntax":       core.NewPropertyValue("Bash", false),
		"Octopus.Action.Script.ScriptBody":   core.NewPropertyValue("echo hello", false),
	}
	template.Packages = []packages.PackageReference{{
		Name:                "pkg",
		PackageID:           "force",
		FeedID:              feedID,
		AcquisitionLocation: "Server",
		Properties:          map[string]string{"Extract": "True", "Purpose": "", "PackageParameterName": ""},
	}}
	template.Parameters = []actiontemplates.ActionTemplateParameter{{
		Name:            "Greeting",
		Label:           "Greeting",
		HelpText:        "",
		DisplaySettings: map[string]string{"Octopus.ControlType": "SingleLineText"},
	}}
	template.Parameters[0].ID = "8a2bb5f5-3a0d-4c3f-9a7e-6d2b3f4e5a61"
	defaultValue := core.NewPropertyValue("hi", false)
	template.Parameters[0].DefaultValue = &defaultValue

	var templateID string
	config := space.ProviderConfig() + fmt.Sprintf(`
		resource "octopusdeploy_step_template" "%s" {
			name            = "%s"
			action_type     = "Octopus.Script"
			step_package_id = "Octopus.Script"
			packages = [{
				name                 = "pkg"
				package_id           = "force"
				feed_id              = "%s"
				acquisition_location = "Server"
				properties = {
					extract                = "True"
					purpose                = ""
					package_parameter_name = ""
					selection_mode         = "immediate"
				}
			}]
			parameters = [{
				id               = "8a2bb5f5-3a0d-4c3f-9a7e-6d2b3f4e5a61"
				name             = "Greeting"
				label            = "Greeting"
				default_value    = "hi"
				display_settings = { "Octopus.ControlType" = "SingleLineText" }
			}]
			properties = {
				"Octopus.Action.Script.ScriptSource" = "Inline"
				"Octopus.Action.Script.Syntax"       = "Bash"
				"Octopus.Action.Script.ScriptBody"   = "echo hello"
			}
		}`, localName, name, feedID)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				PreConfig: func() {
					created, err := actiontemplates.Add(space.Client, template)
					if err != nil {
						t.Fatalf("create step template through the API: %s", err)
					}
					templateID = created.GetID()
				},
				Config:             config,
				ResourceName:       prefix,
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateIdFunc:  func(*terraform.State) (string, error) { return templateID, nil },
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					attrs := states[0].Attributes
					if got := attrs["step_package_id"]; got != "Octopus.Script" {
						return fmt.Errorf("step_package_id = %q, want Octopus.Script", got)
					}
					if got := attrs["packages.0.properties.selection_mode"]; got != "immediate" {
						return fmt.Errorf("packages.0.properties.selection_mode = %q, want immediate", got)
					}
					return nil
				},
			},
			{
				Config:   config,
				PlanOnly: true,
			},
		},
	})
}

// Templates installed from the community library keep the library's empty parameter ids. Such a template must
// import, and an apply that would send the empty ids (which the server replaces) must fail before calling the API.
func TestAccOctopusStepTemplateImportWithEmptyParameterIDs(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_step_template." + localName
	const communityTemplateName = "HTTP - Invoke URL"

	community, err := octoClient.CommunityActionTemplates.GetByName(communityTemplateName)
	if err != nil || community == nil {
		forceCommunityStepTemplateRefresh()
		community, err = octoClient.CommunityActionTemplates.GetByName(communityTemplateName)
	}
	if err != nil || community == nil {
		t.Skipf("community step template %q is not available: %v", communityTemplateName, err)
	}

	// The client validates ActionType, which the library listing does not fill; the server ignores it.
	community.ActionType = "placeholder"
	installed, err := octoClient.CommunityActionTemplates.InstallToSpace(*community, space.ID)
	if err != nil {
		t.Fatalf("install community step template: %s", err)
	}
	template, err := actiontemplates.GetByID(space.Client, space.ID, installed.GetID())
	if err != nil {
		t.Fatalf("read installed step template: %s", err)
	}
	if len(template.Parameters) != 1 || template.Parameters[0].ID != "" {
		t.Fatalf("expected one parameter with an empty id, got %+v", template.Parameters)
	}

	config := space.ProviderConfig() + fmt.Sprintf(`
		resource "octopusdeploy_step_template" "%s" {
			name            = "%s"
			action_type     = "%s"
			step_package_id = "%s"
			packages        = []
			parameters      = [{
				id   = ""
				name = "%s"
			}]
			properties = {}
		}`, localName, template.Name, template.ActionType, template.ActionType, template.Parameters[0].Name)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:             config,
				ResourceName:       prefix,
				ImportState:        true,
				ImportStatePersist: true,
				ImportStateId:      template.GetID(),
				ImportStateCheck: func(states []*terraform.InstanceState) error {
					attrs := states[0].Attributes
					if attrs["parameters.#"] != "1" || attrs["parameters.0.id"] != "" || attrs["parameters.0.name"] != template.Parameters[0].Name {
						return fmt.Errorf("unexpected imported parameters: %v", attrs)
					}
					return nil
				},
			},
			{
				// The config differs from the template, so this applies an update, which must stop before the API.
				Config:      config,
				ExpectError: regexp.MustCompile(`empty id`),
			},
		},
	})
}

func testAccCaptureActionTemplateID(resourceName string, actionTemplateID *string) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		resourceState, ok := state.RootModule().Resources[resourceName]
		if !ok {
			return fmt.Errorf("step template resource %q was not found in Terraform state", resourceName)
		}
		*actionTemplateID = resourceState.Primary.ID
		if *actionTemplateID == "" {
			return fmt.Errorf("step template resource %q has an empty ID", resourceName)
		}
		return nil
	}
}

func testStepTemplateRunScriptBasic(data stepTemplateTestData) string {
	versionAttr := ""
	if data.packages[0].version != "" {
		versionAttr = fmt.Sprintf(`version = "%s"`, data.packages[0].version)
	}

	return fmt.Sprintf(`
		resource "octopusdeploy_step_template" "%s" {
			action_type     = "%s"
			name            = "%s"
			description     = "%s"
		  	step_package_id = "%s"
		  	packages        = [
				{
					package_id = "%s"
					acquisition_location = "%s"
					feed_id = "%s"
					name = "%s"
					%s
					properties = {
						extract = "%s"
						purpose = "%s"
						selection_mode = "%s"
				  	}
				}
			]
		  	parameters = [
				{
			  		default_value = "%s"
			  		display_settings = {
						"Octopus.ControlType" : "%s"
			  		}
			  		help_text = "%s"
			  		label     = "%s"
			  		name      = "%s"
			  		id = "%s"
				},
				{
			  		default_value = "%s"
			  		display_settings = {
						"Octopus.ControlType" : "%s"
			  		}
			  		help_text = "%s"
			  		label     = "%s"
			  		name      = "%s"
			  		id = "%s"
				},
		  	]
		  	properties = {
				"Octopus.Action.Script.ScriptBody" : "%s"
				"Octopus.Action.Script.ScriptSource" : "%s"
				"Octopus.Action.Script.Syntax" : "%s"
		  	}
		}
`,
		data.localName,
		data.actionType,
		data.name,
		data.description,
		data.stepPackageID,
		data.packages[0].packageID,
		data.packages[0].acquisitonLocation,
		data.packages[0].feedID,
		data.packages[0].name,
		versionAttr,
		data.packages[0].properties.extract,
		data.packages[0].properties.purpose,
		data.packages[0].properties.selectionMode,
		data.parameters[0].defaultValue,
		data.parameters[0].displaySettings["Octopus.ControlType"],
		data.parameters[0].helpText,
		data.parameters[0].label,
		data.parameters[0].name,
		data.parameters[0].id,
		data.parameters[1].defaultValue,
		data.parameters[1].displaySettings["Octopus.ControlType"],
		data.parameters[1].helpText,
		data.parameters[1].label,
		data.parameters[1].name,
		data.parameters[1].id,
		data.properties["Octopus.Action.Script.ScriptBody"],
		data.properties["Octopus.Action.Script.ScriptSource"],
		data.properties["Octopus.Action.Script.Syntax"],
	)
}

func testStepTemplateRunScriptUpdate(data stepTemplateTestData) string {
	data.name = data.name + "-updated"

	return testStepTemplateRunScriptBasic(data)
}

func testStepTemplateDestroy(s *terraform.State, localName string) error {
	var actionTemplateID string

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_step_template" {
			continue
		}

		actionTemplateID = rs.Primary.ID
		break
	}
	if actionTemplateID == "" {
		return fmt.Errorf("no octopusdeploy_step_template resource found")
	}

	actionTemplate, err := actiontemplates.GetByID(octoClient, octoClient.GetSpaceID(), actionTemplateID)
	if err == nil {
		if actionTemplate != nil {
			return fmt.Errorf("step template (%s) still exists", actionTemplate.Name)
		}
	}

	return nil
}

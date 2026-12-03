package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/deployments"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Covers the step and action settings shared by the four process step resources: scoping, conditions,
// required/disabled flags, notes, slug, worker pool and container.

type processStepSettingsCase struct {
	resourceType string
	// topLevel steps also have start_trigger and package_requirement and a step level condition;
	// child steps have an action level condition ("Success" or "Variable").
	topLevel bool
	// body returns the resource arguments that are not under test.
	body string
}

func TestAccOctopusDeployProcessStepSettings(t *testing.T) {
	testAccProcessStepSettings(t, processStepSettingsCase{
		resourceType: "octopusdeploy_process_step",
		topLevel:     true,
		body: `
			type       = "Octopus.Script"
			depends_on = [octopusdeploy_process_step.parent]
			execution_properties = {
				"Octopus.Action.RunOnServer"         = "True"
				"Octopus.Action.Script.ScriptSource" = "Inline"
				"Octopus.Action.Script.Syntax"       = "Bash"
				"Octopus.Action.Script.ScriptBody"   = "echo hello"
			}`,
	})
}

func TestAccOctopusDeployProcessChildStepSettings(t *testing.T) {
	testAccProcessStepSettings(t, processStepSettingsCase{
		resourceType: "octopusdeploy_process_child_step",
		body: `
			parent_id = octopusdeploy_process_step.parent.id
			type      = "Octopus.Script"
			execution_properties = {
				"Octopus.Action.ConditionVariableExpression" = "#{RunThisStep}"
				"Octopus.Action.RunOnServer"         = "True"
				"Octopus.Action.Script.ScriptSource" = "Inline"
				"Octopus.Action.Script.Syntax"       = "Bash"
				"Octopus.Action.Script.ScriptBody"   = "echo hello"
			}`,
	})
}

func TestAccOctopusDeployProcessTemplatedStepSettings(t *testing.T) {
	testAccProcessStepSettings(t, processStepSettingsCase{
		resourceType: "octopusdeploy_process_templated_step",
		topLevel:     true,
		body: `
			template_id      = octopusdeploy_step_template.template.id
			template_version = octopusdeploy_step_template.template.version
			depends_on       = [octopusdeploy_process_step.parent]
			execution_properties = {
				"Octopus.Action.RunOnServer" = "True"
			}`,
	})
}

func TestAccOctopusDeployProcessTemplatedChildStepSettings(t *testing.T) {
	testAccProcessStepSettings(t, processStepSettingsCase{
		resourceType: "octopusdeploy_process_templated_child_step",
		body: `
			parent_id        = octopusdeploy_process_step.parent.id
			template_id      = octopusdeploy_step_template.template.id
			template_version = octopusdeploy_step_template.template.version
			execution_properties = {
				"Octopus.Action.ConditionVariableExpression" = "#{RunThisStep}"
				"Octopus.Action.RunOnServer"                 = "True"
			}`,
	})
}

func testAccProcessStepSettings(t *testing.T, c processStepSettingsCase) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := c.resourceType + "." + localName

	config := func(settings string) string {
		return testAccProcessStepSettingsDependencies(space) + fmt.Sprintf(`
			resource "%s" "%s" {
				process_id = octopusdeploy_process.process.id
				name       = "Settings"
				%s
				%s
			}`, c.resourceType, localName, c.body, settings)
	}

	firstSettings := `
				environments   = [octopusdeploy_environment.development.id]
				channels       = [octopusdeploy_channel.beta.id]
				tenant_tags    = [octopusdeploy_tag.east.canonical_tag_name]
				is_required    = true
				is_disabled    = false
				notes          = "first notes"
				slug           = "settings-one"
				worker_pool_id = data.octopusdeploy_worker_pools.default.worker_pools[0].id
				container = {
					feed_id = octopusdeploy_docker_container_registry.docker.id
					image   = "octopusdeploy/worker-tools:6.0.0"
				}`
	secondSettings := `
				excluded_environments = [octopusdeploy_environment.production.id]
				tenant_tags           = [octopusdeploy_tag.west.canonical_tag_name]
				is_required           = false
				is_disabled           = true
				notes                 = "second notes"
				slug                  = "settings-two"
				worker_pool_variable  = "WorkerPool"
				container = {
					feed_id = octopusdeploy_docker_container_registry.docker.id
					image   = "octopusdeploy/worker-tools:6.1.0"
				}`
	if c.topLevel {
		firstSettings += `
				condition           = "Always"
				package_requirement = "AfterPackageAcquisition"`
		secondSettings += `
				condition           = "Failure"
				package_requirement = "LetOctopusDecide"
				start_trigger       = "StartWithPrevious"`
	} else {
		firstSettings += `
				condition = "Variable"`
		secondSettings += `
				condition = "Success"`
	}

	firstChecks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(prefix, "environments.#", "1"),
		resource.TestCheckTypeSetElemAttrPair(prefix, "environments.*", "octopusdeploy_environment.development", "id"),
		resource.TestCheckResourceAttr(prefix, "excluded_environments.#", "0"),
		resource.TestCheckResourceAttr(prefix, "channels.#", "1"),
		resource.TestCheckTypeSetElemAttrPair(prefix, "channels.*", "octopusdeploy_channel.beta", "id"),
		resource.TestCheckResourceAttr(prefix, "tenant_tags.#", "1"),
		resource.TestCheckTypeSetElemAttr(prefix, "tenant_tags.*", "Region/East"),
		resource.TestCheckResourceAttr(prefix, "is_required", "true"),
		resource.TestCheckResourceAttr(prefix, "is_disabled", "false"),
		resource.TestCheckResourceAttr(prefix, "notes", "first notes"),
		resource.TestCheckResourceAttr(prefix, "slug", "settings-one"),
		resource.TestCheckResourceAttrPair(prefix, "worker_pool_id", "data.octopusdeploy_worker_pools.default", "worker_pools.0.id"),
		resource.TestCheckResourceAttr(prefix, "worker_pool_variable", ""),
		resource.TestCheckResourceAttrPair(prefix, "container.feed_id", "octopusdeploy_docker_container_registry.docker", "id"),
		resource.TestCheckResourceAttr(prefix, "container.image", "octopusdeploy/worker-tools:6.0.0"),
		testAccProcessStepSettingsOnServer(space, prefix, func(step *deployments.DeploymentStep, action *deployments.DeploymentAction) error {
			if len(action.Environments) != 1 || len(action.Channels) != 1 || len(action.TenantTags) != 1 || !action.IsRequired ||
				action.IsDisabled || action.Notes != "first notes" || action.Slug != "settings-one" ||
				action.Container == nil || action.Container.Image != "octopusdeploy/worker-tools:6.0.0" {
				return fmt.Errorf("unexpected action on the server: %+v", action)
			}
			return nil
		}),
	}
	secondChecks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(prefix, "environments.#", "0"),
		resource.TestCheckResourceAttr(prefix, "excluded_environments.#", "1"),
		resource.TestCheckTypeSetElemAttrPair(prefix, "excluded_environments.*", "octopusdeploy_environment.production", "id"),
		resource.TestCheckResourceAttr(prefix, "channels.#", "0"),
		resource.TestCheckTypeSetElemAttr(prefix, "tenant_tags.*", "Region/West"),
		resource.TestCheckResourceAttr(prefix, "is_required", "false"),
		resource.TestCheckResourceAttr(prefix, "is_disabled", "true"),
		resource.TestCheckResourceAttr(prefix, "notes", "second notes"),
		resource.TestCheckResourceAttr(prefix, "slug", "settings-two"),
		resource.TestCheckResourceAttr(prefix, "worker_pool_id", ""),
		resource.TestCheckResourceAttr(prefix, "worker_pool_variable", "WorkerPool"),
		resource.TestCheckResourceAttr(prefix, "container.image", "octopusdeploy/worker-tools:6.1.0"),
		testAccProcessStepSettingsOnServer(space, prefix, func(step *deployments.DeploymentStep, action *deployments.DeploymentAction) error {
			if len(action.Environments) != 0 || len(action.ExcludedEnvironments) != 1 || len(action.Channels) != 0 ||
				action.IsRequired || !action.IsDisabled || action.Notes != "second notes" || action.Slug != "settings-two" ||
				action.WorkerPool != "" || action.WorkerPoolVariable != "WorkerPool" {
				return fmt.Errorf("unexpected action on the server: %+v", action)
			}
			return nil
		}),
	}
	removedChecks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(prefix, "excluded_environments.#", "0"),
		resource.TestCheckResourceAttr(prefix, "tenant_tags.#", "0"),
		resource.TestCheckResourceAttr(prefix, "is_disabled", "false"),
		resource.TestCheckResourceAttr(prefix, "notes", ""),
		resource.TestCheckResourceAttr(prefix, "worker_pool_variable", ""),
		resource.TestCheckResourceAttr(prefix, "condition", "Success"),
		// slug is Optional+Computed without a default, so the server value stays.
		resource.TestCheckResourceAttr(prefix, "slug", "settings-two"),
	}

	if c.topLevel {
		firstChecks = append(firstChecks,
			resource.TestCheckResourceAttr(prefix, "condition", "Always"),
			resource.TestCheckResourceAttr(prefix, "package_requirement", "AfterPackageAcquisition"),
			resource.TestCheckResourceAttr(prefix, "start_trigger", "StartAfterPrevious"),
			testAccProcessStepSettingsOnServer(space, prefix, func(step *deployments.DeploymentStep, action *deployments.DeploymentAction) error {
				if step.Condition != "Always" || step.PackageRequirement != "AfterPackageAcquisition" || step.StartTrigger != "StartAfterPrevious" {
					return fmt.Errorf("unexpected step on the server: condition %q, package requirement %q, start trigger %q",
						step.Condition, step.PackageRequirement, step.StartTrigger)
				}
				return nil
			}),
		)
		secondChecks = append(secondChecks,
			resource.TestCheckResourceAttr(prefix, "condition", "Failure"),
			resource.TestCheckResourceAttr(prefix, "package_requirement", "LetOctopusDecide"),
			resource.TestCheckResourceAttr(prefix, "start_trigger", "StartWithPrevious"),
			testAccProcessStepSettingsOnServer(space, prefix, func(step *deployments.DeploymentStep, action *deployments.DeploymentAction) error {
				if step.Condition != "Failure" || step.PackageRequirement != "LetOctopusDecide" || step.StartTrigger != "StartWithPrevious" {
					return fmt.Errorf("unexpected step on the server: condition %q, package requirement %q, start trigger %q",
						step.Condition, step.PackageRequirement, step.StartTrigger)
				}
				return nil
			}),
		)
		removedChecks = append(removedChecks,
			resource.TestCheckResourceAttr(prefix, "package_requirement", "LetOctopusDecide"),
			resource.TestCheckResourceAttr(prefix, "start_trigger", "StartAfterPrevious"),
		)
	} else {
		firstChecks = append(firstChecks,
			resource.TestCheckResourceAttr(prefix, "condition", "Variable"),
			testAccProcessStepSettingsOnServer(space, prefix, func(step *deployments.DeploymentStep, action *deployments.DeploymentAction) error {
				if action.Condition != "Variable" {
					return fmt.Errorf("condition on the server = %q", action.Condition)
				}
				return nil
			}),
		)
		secondChecks = append(secondChecks, resource.TestCheckResourceAttr(prefix, "condition", "Success"))
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{Config: config(firstSettings), Check: resource.ComposeTestCheckFunc(firstChecks...)},
			{Config: config(secondSettings), Check: resource.ComposeTestCheckFunc(secondChecks...)},
			{
				ResourceName:      prefix,
				ImportState:       true,
				ImportStateVerify: true,
				// The server returns RunOnServer as "true"; apply keeps the configured casing.
				ImportStateVerifyIgnore: []string{"execution_properties.Octopus.Action.RunOnServer"},
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs := s.RootModule().Resources[prefix]
					if c.topLevel {
						return rs.Primary.Attributes["process_id"] + ":" + rs.Primary.ID, nil
					}
					return rs.Primary.Attributes["process_id"] + ":" + rs.Primary.Attributes["parent_id"] + ":" + rs.Primary.ID, nil
				},
			},
			{Config: config(""), Check: resource.ComposeTestCheckFunc(removedChecks...)},
		},
	})
}

// testAccProcessStepSettingsOnServer finds the step and action for a step resource and passes them to check.
func testAccProcessStepSettingsOnServer(space *TestSpace, prefix string, check func(*deployments.DeploymentStep, *deployments.DeploymentAction) error) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs := s.RootModule().Resources[prefix]
		process, err := deployments.GetDeploymentProcessByID(space.Client, space.ID, rs.Primary.Attributes["process_id"])
		if err != nil {
			return err
		}
		for _, step := range process.Steps {
			for _, action := range step.Actions {
				if step.GetID() == rs.Primary.ID || action.GetID() == rs.Primary.ID {
					return check(step, action)
				}
			}
		}
		return fmt.Errorf("step %s not found in process %s", rs.Primary.ID, process.GetID())
	}
}

func testAccProcessStepSettingsDependencies(space *TestSpace) string {
	return space.ProviderConfig() + fmt.Sprintf(`
		data "octopusdeploy_worker_pools" "default" {
			partial_name = "Default Worker Pool"
			take         = 1
		}

		resource "octopusdeploy_environment" "development" {
			name = "Development"
		}

		resource "octopusdeploy_environment" "production" {
			name = "Production"
		}

		resource "octopusdeploy_tag_set" "region" {
			name   = "Region"
			scopes = ["Tenant"]
		}

		resource "octopusdeploy_tag" "east" {
			name       = "East"
			color      = "#6e6e6e"
			tag_set_id = octopusdeploy_tag_set.region.id
		}

		resource "octopusdeploy_tag" "west" {
			name       = "West"
			color      = "#6e6e6e"
			tag_set_id = octopusdeploy_tag_set.region.id
		}

		resource "octopusdeploy_docker_container_registry" "docker" {
			name        = "Docker Hub"
			feed_uri    = "https://index.docker.io"
			api_version = "v2"
		}

		resource "octopusdeploy_step_template" "template" {
			action_type     = "Octopus.Script"
			name            = "Settings Template"
			step_package_id = "Octopus.Script"
			packages        = []
			parameters      = []
			properties = {
				"Octopus.Action.Script.ScriptBody"   = "echo template"
				"Octopus.Action.Script.ScriptSource" = "Inline"
				"Octopus.Action.Script.Syntax"       = "Bash"
			}
		}

		resource "octopusdeploy_project" "project" {
			name                              = "Step Settings"
			lifecycle_id                      = "%s"
			project_group_id                  = "%s"
			tenanted_deployment_participation = "TenantedOrUntenanted"
		}

		resource "octopusdeploy_channel" "beta" {
			name       = "Beta"
			project_id = octopusdeploy_project.project.id
		}

		resource "octopusdeploy_process" "process" {
			project_id = octopusdeploy_project.project.id
		}

		resource "octopusdeploy_process_step" "parent" {
			process_id = octopusdeploy_process.process.id
			name       = "Parent"
			type       = "Octopus.Script"
			properties = {
				"Octopus.Action.TargetRoles" = "role-one"
			}
			execution_properties = {
				"Octopus.Action.RunOnServer"         = "True"
				"Octopus.Action.Script.ScriptSource" = "Inline"
				"Octopus.Action.Script.Syntax"       = "Bash"
				"Octopus.Action.Script.ScriptBody"   = "echo parent"
			}
		}
	`, space.LifecycleID, space.ProjectGroupID)
}

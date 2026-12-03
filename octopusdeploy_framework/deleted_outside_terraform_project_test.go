package octopusdeploy_framework

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Project processes, steps, runbooks, variables and triggers deleted outside Terraform, on their own and with their
// project.

func deletedOutsideProcessConfig(space *TestSpace) string {
	return deletedOutsideProjectConfig(space) + `
resource "octopusdeploy_process" "test" {
  project_id = octopusdeploy_project.test.id
}

resource "octopusdeploy_process_step" "one" {
  process_id = octopusdeploy_process.test.id
  name       = "One"
  type       = "Octopus.Script"
  execution_properties = {
    "Octopus.Action.RunOnServer"         = "True"
    "Octopus.Action.Script.ScriptSource" = "Inline"
    "Octopus.Action.Script.Syntax"       = "Bash"
    "Octopus.Action.Script.ScriptBody"   = "echo one"
  }
}
`
}

func deletedOutsideProcessStepsOrderConfig(space *TestSpace) string {
	return deletedOutsideProcessConfig(space) + `
resource "octopusdeploy_process_step" "two" {
  process_id = octopusdeploy_process.test.id
  name       = "Two"
  type       = "Octopus.Script"
  execution_properties = {
    "Octopus.Action.RunOnServer"         = "True"
    "Octopus.Action.Script.ScriptSource" = "Inline"
    "Octopus.Action.Script.Syntax"       = "Bash"
    "Octopus.Action.Script.ScriptBody"   = "echo two"
  }
}

resource "octopusdeploy_process_steps_order" "test" {
  process_id = octopusdeploy_process.test.id
  steps      = [octopusdeploy_process_step.one.id, octopusdeploy_process_step.two.id]
}
`
}

func deletedOutsideProcessChildStepConfig(space *TestSpace) string {
	return deletedOutsideProcessConfig(space) + `
resource "octopusdeploy_process_child_step" "test" {
  process_id = octopusdeploy_process.test.id
  parent_id  = octopusdeploy_process_step.one.id
  name       = "Child"
  type       = "Octopus.Script"
  execution_properties = {
    "Octopus.Action.RunOnServer"         = "True"
    "Octopus.Action.Script.ScriptSource" = "Inline"
    "Octopus.Action.Script.Syntax"       = "Bash"
    "Octopus.Action.Script.ScriptBody"   = "echo child"
  }
}

resource "octopusdeploy_process_child_steps_order" "test" {
  process_id = octopusdeploy_process.test.id
  parent_id  = octopusdeploy_process_step.one.id
  children   = [octopusdeploy_process_child_step.test.id]
}
`
}

func deletedOutsideProcessTemplatedStepConfig(space *TestSpace) string {
	return deletedOutsideProcessConfig(space) + fmt.Sprintf(`
resource "octopusdeploy_step_template" "test" {
  name            = "%s"
  action_type     = "Octopus.Script"
  step_package_id = "Octopus.Script"
  packages        = []
  parameters      = []
  properties = {
    "Octopus.Action.Script.ScriptBody"   = "echo template"
    "Octopus.Action.Script.ScriptSource" = "Inline"
    "Octopus.Action.Script.Syntax"       = "Bash"
  }
}

resource "octopusdeploy_process_templated_step" "test" {
  process_id       = octopusdeploy_process.test.id
  name             = "Templated"
  template_id      = octopusdeploy_step_template.test.id
  template_version = octopusdeploy_step_template.test.version
  execution_properties = {
    "Octopus.Action.RunOnServer" = "True"
  }
}

resource "octopusdeploy_process_templated_child_step" "test" {
  process_id       = octopusdeploy_process.test.id
  parent_id        = octopusdeploy_process_step.one.id
  name             = "Templated child"
  template_id      = octopusdeploy_step_template.test.id
  template_version = octopusdeploy_step_template.test.version
  execution_properties = {
    "Octopus.Action.RunOnServer" = "True"
  }
}
`, deletedOutsideName())
}

func deletedOutsideRunbookConfig(space *TestSpace) string {
	return deletedOutsideProjectConfig(space) + fmt.Sprintf(`
resource "octopusdeploy_runbook" "test" {
  project_id = octopusdeploy_project.test.id
  name       = "%s"
}
`, deletedOutsideName())
}

func deletedOutsideRunbookProcessConfig(space *TestSpace) string {
	return deletedOutsideRunbookConfig(space) + `
resource "octopusdeploy_process" "runbook" {
  project_id = octopusdeploy_project.test.id
  runbook_id = octopusdeploy_runbook.test.id
}

resource "octopusdeploy_process_step" "runbook" {
  process_id = octopusdeploy_process.runbook.id
  name       = "Runbook step"
  type       = "Octopus.Script"
  execution_properties = {
    "Octopus.Action.RunOnServer"         = "True"
    "Octopus.Action.Script.ScriptSource" = "Inline"
    "Octopus.Action.Script.Syntax"       = "Bash"
    "Octopus.Action.Script.ScriptBody"   = "echo runbook"
  }
}
`
}

func deletedOutsideVariableConfig(space *TestSpace) string {
	return deletedOutsideProjectConfig(space) + fmt.Sprintf(`
resource "octopusdeploy_variable" "test" {
  owner_id = octopusdeploy_project.test.id
  name     = "%s"
  type     = "String"
  value    = "value"
}
`, deletedOutsideName())
}

func deletedOutsideVersioningStrategyConfig(space *TestSpace) string {
	return deletedOutsideProjectConfig(space) + `
resource "octopusdeploy_project_versioning_strategy" "test" {
  project_id = octopusdeploy_project.test.id
  template   = "#{Octopus.Version.LastMajor}.#{Octopus.Version.LastMinor}.#{Octopus.Version.NextPatch}"
}
`
}

func deletedOutsideTriggersConfig(space *TestSpace) string {
	return deletedOutsideProjectConfig(space) + fmt.Sprintf(`
data "octopusdeploy_feeds" "built_in" {
  feed_type = "BuiltIn"
  take      = 1
}

resource "octopusdeploy_environment" "test" {
  name = "%[1]s"
}

resource "octopusdeploy_channel" "test" {
  name       = "%[2]s"
  project_id = octopusdeploy_project.test.id
}

resource "octopusdeploy_runbook" "test" {
  project_id = octopusdeploy_project.test.id
  name       = "%[3]s"
}

resource "octopusdeploy_process" "test" {
  project_id = octopusdeploy_project.test.id
}

resource "octopusdeploy_process_step" "package" {
  process_id = octopusdeploy_process.test.id
  name       = "Package"
  slug       = "package"
  type       = "Octopus.Script"
  execution_properties = {
    "Octopus.Action.RunOnServer"         = "True"
    "Octopus.Action.Script.ScriptSource" = "Inline"
    "Octopus.Action.Script.Syntax"       = "Bash"
    "Octopus.Action.Script.ScriptBody"   = "echo package"
  }
  packages = {
    "website" = {
      package_id           = "website"
      feed_id              = data.octopusdeploy_feeds.built_in.feeds[0].id
      acquisition_location = "Server"
    }
  }
}

resource "octopusdeploy_external_feed_create_release_trigger" "test" {
  space_id   = "%[4]s"
  name       = "external"
  project_id = octopusdeploy_project.test.id
  channel_id = octopusdeploy_channel.test.id
  package {
    deployment_action_slug = octopusdeploy_process_step.package.slug
    package_reference      = "website"
  }
}

resource "octopusdeploy_project_deployment_target_trigger" "test" {
  name         = "target"
  project_id   = octopusdeploy_project.test.id
  event_groups = ["Machine"]
}

resource "octopusdeploy_project_scheduled_trigger" "test" {
  space_id   = "%[4]s"
  name       = "scheduled"
  project_id = octopusdeploy_project.test.id
  channel_id = octopusdeploy_channel.test.id
  timezone   = "UTC"
  deploy_latest_release_action {
    source_environment_id      = octopusdeploy_environment.test.id
    destination_environment_id = octopusdeploy_environment.test.id
  }
  cron_expression_schedule {
    cron_expression = "0 0 9 * * Mon"
  }
}

resource "octopusdeploy_webhook_trigger" "test" {
  space_id   = "%[4]s"
  name       = "webhook"
  project_id = octopusdeploy_project.test.id
  secret     = "secret"
  run_runbook_action = {
    runbook_id             = octopusdeploy_runbook.test.id
    target_environment_ids = [octopusdeploy_environment.test.id]
  }
}
`, deletedOutsideName(), deletedOutsideName(), deletedOutsideName(), space.ID)
}

// The server will not delete a project with automatic release creation, so the built-in trigger is only removed
// from the project.
func deletedOutsideBuiltInTriggerConfig(space *TestSpace) string {
	return deletedOutsideTriggersConfig(space) + `
resource "octopusdeploy_built_in_trigger" "test" {
  project_id = octopusdeploy_project.test.id
  channel_id = octopusdeploy_channel.test.id
  release_creation_package = {
    deployment_action = octopusdeploy_process_step.package.name
    package_reference = "website"
  }
}
`
}

func TestAccDeletedOutsideTerraformProcessProjectDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideProcessConfig(space), "octopusdeploy_process.test", deleteFromSpace(space.ID, "octopusdeploy_project.test", "projects"))
}

func TestAccDeletedOutsideTerraformProcessStep(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideProcessConfig(space), "octopusdeploy_process_step.one", removeFromProcess(space.ID, "octopusdeploy_process.test", "octopusdeploy_process_step.one"))
}

func TestAccDeletedOutsideTerraformProcessStepProjectDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideProcessConfig(space), "octopusdeploy_process_step.one", deleteFromSpace(space.ID, "octopusdeploy_project.test", "projects"))
}

func TestAccDeletedOutsideTerraformProcessStepsOrderProjectDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideProcessStepsOrderConfig(space), "octopusdeploy_process_steps_order.test", deleteFromSpace(space.ID, "octopusdeploy_project.test", "projects"))
}

func TestAccDeletedOutsideTerraformProcessChildStep(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideProcessChildStepConfig(space), "octopusdeploy_process_child_step.test", removeFromProcess(space.ID, "octopusdeploy_process.test", "octopusdeploy_process_child_step.test"))
}

func TestAccDeletedOutsideTerraformProcessChildStepParentStepDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideProcessChildStepConfig(space), "octopusdeploy_process_child_step.test", removeFromProcess(space.ID, "octopusdeploy_process.test", "octopusdeploy_process_step.one"))
}

func TestAccDeletedOutsideTerraformProcessChildStepsOrderProjectDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideProcessChildStepConfig(space), "octopusdeploy_process_child_steps_order.test", deleteFromSpace(space.ID, "octopusdeploy_project.test", "projects"))
}

func TestAccDeletedOutsideTerraformProcessTemplatedStep(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideProcessTemplatedStepConfig(space), "octopusdeploy_process_templated_step.test", removeFromProcess(space.ID, "octopusdeploy_process.test", "octopusdeploy_process_templated_step.test"))
}

func TestAccDeletedOutsideTerraformProcessTemplatedChildStep(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideProcessTemplatedStepConfig(space), "octopusdeploy_process_templated_child_step.test", removeFromProcess(space.ID, "octopusdeploy_process.test", "octopusdeploy_process_templated_child_step.test"))
}

func TestAccDeletedOutsideTerraformProcessTemplatedChildStepParentStepDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideProcessTemplatedStepConfig(space), "octopusdeploy_process_templated_child_step.test", removeFromProcess(space.ID, "octopusdeploy_process.test", "octopusdeploy_process_step.one"))
}

func TestAccDeletedOutsideTerraformProcessTemplatedStepProjectDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideProcessTemplatedStepConfig(space), "octopusdeploy_process_templated_step.test", deleteFromSpace(space.ID, "octopusdeploy_project.test", "projects"))
}

func TestAccDeletedOutsideTerraformRunbook(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideRunbookConfig(space), "octopusdeploy_runbook.test", deleteFromSpace(space.ID, "octopusdeploy_runbook.test", "runbooks"))
}

func TestAccDeletedOutsideTerraformRunbookProjectDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideRunbookConfig(space), "octopusdeploy_runbook.test", deleteFromSpace(space.ID, "octopusdeploy_project.test", "projects"))
}

func TestAccDeletedOutsideTerraformRunbookProcessRunbookDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideRunbookProcessConfig(space), "octopusdeploy_process.runbook", deleteFromSpace(space.ID, "octopusdeploy_runbook.test", "runbooks"))
}

func TestAccDeletedOutsideTerraformVariable(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideVariableConfig(space), "octopusdeploy_variable.test", removeProjectVariable(space.ID, "octopusdeploy_project.test", "octopusdeploy_variable.test"))
}

func TestAccDeletedOutsideTerraformVariableProjectDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideVariableConfig(space), "octopusdeploy_variable.test", deleteFromSpace(space.ID, "octopusdeploy_project.test", "projects"))
}

func TestAccDeletedOutsideTerraformProjectVersioningStrategyProjectDeleted(t *testing.T) {
	space := NewTestSpace(t)
	testDeletedOutsideTerraform(t, deletedOutsideVersioningStrategyConfig(space), "octopusdeploy_project_versioning_strategy.test", deleteFromSpace(space.ID, "octopusdeploy_project.test", "projects"))
}

var deletedOutsideTriggers = []string{
	"octopusdeploy_external_feed_create_release_trigger.test",
	"octopusdeploy_project_deployment_target_trigger.test",
	"octopusdeploy_project_scheduled_trigger.test",
	"octopusdeploy_webhook_trigger.test",
}

func TestAccDeletedOutsideTerraformTriggers(t *testing.T) {
	for _, address := range deletedOutsideTriggers {
		t.Run(address, func(t *testing.T) {
			space := NewTestSpace(t)
			testDeletedOutsideTerraform(t, deletedOutsideTriggersConfig(space), address, deleteFromSpace(space.ID, address, "projecttriggers"))
		})
	}
}

func TestAccDeletedOutsideTerraformTriggersProjectDeleted(t *testing.T) {
	for _, address := range deletedOutsideTriggers {
		t.Run(address, func(t *testing.T) {
			space := NewTestSpace(t)
			testDeletedOutsideTerraform(t, deletedOutsideTriggersConfig(space), address, deleteFromSpace(space.ID, "octopusdeploy_project.test", "projects"))
		})
	}
}

func TestAccDeletedOutsideTerraformBuiltInTrigger(t *testing.T) {
	space := NewTestSpace(t)
	removeAutomaticReleaseCreation := func(s *terraform.State) error {
		project, err := stateAttributes(s, "octopusdeploy_project.test")
		if err != nil {
			return err
		}
		return updateAPIJSON(fmt.Sprintf("/api/%s/projects/%s", space.ID, project["id"]), func(body map[string]any) {
			body["AutoCreateRelease"] = false
			body["ReleaseCreationStrategy"] = map[string]any{}
		})
	}
	testDeletedOutsideTerraform(t, deletedOutsideBuiltInTriggerConfig(space), "octopusdeploy_built_in_trigger.test", removeAutomaticReleaseCreation)
}

// removeFromProcess removes the step or child step at stepAddress from the process at processAddress, as deleting
// it in the UI does.
func removeFromProcess(spaceID string, processAddress string, stepAddress string) func(*terraform.State) error {
	return func(s *terraform.State) error {
		process, err := stateAttributes(s, processAddress)
		if err != nil {
			return err
		}
		step, err := stateAttributes(s, stepAddress)
		if err != nil {
			return err
		}

		collection := "deploymentprocesses"
		if strings.HasPrefix(process["id"], "RunbookProcess") {
			collection = "runbookProcesses"
		}
		path := fmt.Sprintf("/api/%s/%s/%s", spaceID, collection, process["id"])

		return updateAPIJSON(path, func(body map[string]any) {
			var steps []any
			for _, raw := range body["Steps"].([]any) {
				s := raw.(map[string]any)
				if s["Id"] == step["id"] {
					continue
				}
				var actions []any
				for _, action := range s["Actions"].([]any) {
					if action.(map[string]any)["Id"] != step["id"] {
						actions = append(actions, action)
					}
				}
				s["Actions"] = actions
				steps = append(steps, s)
			}
			body["Steps"] = steps
		})
	}
}

// removeProjectVariable removes the variable at variableAddress from the project's variable set.
func removeProjectVariable(spaceID string, projectAddress string, variableAddress string) func(*terraform.State) error {
	return func(s *terraform.State) error {
		project, err := stateAttributes(s, projectAddress)
		if err != nil {
			return err
		}
		variable, err := stateAttributes(s, variableAddress)
		if err != nil {
			return err
		}

		path := fmt.Sprintf("/api/%s/variables/variableset-%s", spaceID, project["id"])
		return updateAPIJSON(path, func(body map[string]any) {
			var variables []any
			for _, v := range body["Variables"].([]any) {
				if v.(map[string]any)["Id"] != variable["id"] {
					variables = append(variables, v)
				}
			}
			body["Variables"] = variables
		})
	}
}

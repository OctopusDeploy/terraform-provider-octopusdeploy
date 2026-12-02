package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

func TestProjectScheduledTriggerResource_UpgradeFromSDK_ToPluginFramework(t *testing.T) {
	useRegistryProviders(t)

	space := NewTestSpace(t)
	config := projectScheduledTriggerMigrationConfig(space.ID, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha))

	resource.Test(t, resource.TestCase{
		PreCheck:     func() { TestAccPreCheck(t) },
		CheckDestroy: testAccProjectScheduledTriggerCheckDestroy,
		Steps: []resource.TestStep{
			{
				// 1.22.1 reads by calling d.Set("id"), which fails. With TF_ACC set the SDK panics on that failure;
				// without it, as for customers, the read stops quietly. Unset TF_ACC so 1.22.1 behaves as it does for
				// customers. The configuration avoids days_of_week, which 1.22.1 cannot read either.
				PreConfig:         func() { t.Setenv("TF_ACC", "") },
				ExternalProviders: releasedProvider("1.22.1"),
				Config:            config,
			},
			{
				PreConfig:                func() { t.Setenv("TF_ACC", "1") },
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Config:                   config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					},
				},
			},
			{
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				ResourceName:             "octopusdeploy_project_scheduled_trigger.deploy_latest",
				ImportState:              true,
				ImportStateVerify:        true,
				// channel_id is not returned when reading the trigger.
				ImportStateVerifyIgnore: []string{"channel_id"},
			},
		},
	})
}

func projectScheduledTriggerMigrationConfig(spaceID, name string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
resource "octopusdeploy_lifecycle" "lifecycle" {
  space_id = "%[1]s"
  name     = "%[2]s"
}

resource "octopusdeploy_project_group" "group" {
  space_id = "%[1]s"
  name     = "%[2]s"
}

resource "octopusdeploy_environment" "source" {
  space_id   = "%[1]s"
  name       = "%[2]s source"
  sort_order = 1 # 0 on create makes the server assign its own sort order
}

resource "octopusdeploy_environment" "destination" {
  space_id   = "%[1]s"
  name       = "%[2]s destination"
  sort_order = 2
}

resource "octopusdeploy_project" "project" {
  space_id                          = "%[1]s"
  name                              = "%[2]s"
  lifecycle_id                      = octopusdeploy_lifecycle.lifecycle.id
  project_group_id                  = octopusdeploy_project_group.group.id
  tenanted_deployment_participation = "TenantedOrUntenanted"
}

resource "octopusdeploy_channel" "channel" {
  space_id   = "%[1]s"
  name       = "%[2]s"
  project_id = octopusdeploy_project.project.id
}

resource "octopusdeploy_tenant" "tenant" {
  space_id = "%[1]s"
  name     = "%[2]s"
}

resource "octopusdeploy_tenant_project" "tenant_project" {
  space_id        = "%[1]s"
  tenant_id       = octopusdeploy_tenant.tenant.id
  project_id      = octopusdeploy_project.project.id
  environment_ids = [octopusdeploy_environment.source.id, octopusdeploy_environment.destination.id]
}

resource "octopusdeploy_runbook" "runbook" {
  space_id   = "%[1]s"
  project_id = octopusdeploy_project.project.id
  name       = "%[2]s"
}

resource "octopusdeploy_project_scheduled_trigger" "deploy_latest" {
  name        = "%[2]s latest"
  description = "Deploys the latest release"
  space_id    = "%[1]s"
  project_id  = octopusdeploy_project.project.id
  channel_id  = octopusdeploy_channel.channel.id
  tenant_ids  = [octopusdeploy_tenant.tenant.id]
  is_disabled = true
  timezone    = "Australia/Brisbane"

  deploy_latest_release_action {
    source_environment_id      = octopusdeploy_environment.source.id
    destination_environment_id = octopusdeploy_environment.destination.id
    should_redeploy            = true
  }

  cron_expression_schedule {
    cron_expression = "0 0 6 * * MON-FRI"
  }

  depends_on = [octopusdeploy_tenant_project.tenant_project]
}

# git_reference and date_of_month are left unset to check that the empty values 1.22.1 stored are migrated.
resource "octopusdeploy_project_scheduled_trigger" "deploy_new" {
  name        = "%[2]s new"
  description = "Deploys a new release"
  space_id    = "%[1]s"
  project_id  = octopusdeploy_project.project.id
  is_disabled = false
  timezone    = "UTC"

  deploy_new_release_action {
    destination_environment_id = octopusdeploy_environment.destination.id
  }

  days_per_month_schedule {
    start_time            = "2024-01-01T08:00:00"
    monthly_schedule_type = "DayOfMonth"
    day_number_of_month   = "2"
    day_of_week           = "Tuesday"
  }
}

resource "octopusdeploy_project_scheduled_trigger" "run_runbook" {
  name        = "%[2]s runbook"
  description = "Runs a runbook"
  space_id    = "%[1]s"
  project_id  = octopusdeploy_project.project.id
  is_disabled = false

  run_runbook_action {
    runbook_id             = octopusdeploy_runbook.runbook.id
    target_environment_ids = [octopusdeploy_environment.source.id, octopusdeploy_environment.destination.id]
  }

  days_per_month_schedule {
    start_time            = "2024-01-01T09:30:00"
    monthly_schedule_type = "DateOfMonth"
    date_of_month         = "15"
  }
}
`, spaceID, name)
}

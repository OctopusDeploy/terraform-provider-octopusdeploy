package octopusdeploy_framework

import (
	"fmt"
	"testing"
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/deploymentfreezes"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccOctopusDeployProjectDeploymentFreezeRecurringSchedule(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_project_deployment_freeze." + localName

	config := func(schedule string) string {
		return testAccProjectDeploymentFreezeConfig(space, localName, schedule)
	}
	checkOnServer := func(check func(*deploymentfreezes.RecurringSchedule) error) resource.TestCheckFunc {
		return func(s *terraform.State) error {
			freeze, err := deploymentfreezes.GetById(space.Client, s.RootModule().Resources[prefix].Primary.ID)
			if err != nil {
				return err
			}
			return check(freeze.RecurringSchedule)
		}
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config(`
				recurring_schedule = {
					type         = "Weekly"
					unit         = 1
					end_type     = "Never"
					days_of_week = ["Monday"]
				}`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "recurring_schedule.type", "Weekly"),
					resource.TestCheckResourceAttr(prefix, "recurring_schedule.unit", "1"),
					resource.TestCheckResourceAttr(prefix, "recurring_schedule.end_type", "Never"),
					resource.TestCheckResourceAttr(prefix, "recurring_schedule.days_of_week.#", "1"),
					resource.TestCheckResourceAttr(prefix, "recurring_schedule.days_of_week.0", "Monday"),
					checkOnServer(func(schedule *deploymentfreezes.RecurringSchedule) error {
						if schedule == nil || schedule.Type != "Weekly" || schedule.Unit != 1 || schedule.EndType != "Never" ||
							fmt.Sprint(schedule.DaysOfWeek) != "[Monday]" {
							return fmt.Errorf("recurring schedule on the server = %+v", schedule)
						}
						return nil
					}),
				),
			},
			{
				Config: config(`
				recurring_schedule = {
					type                  = "Weekly"
					unit                  = 2
					end_type              = "AfterOccurrences"
					end_after_occurrences = 5
					days_of_week          = ["Monday", "Friday"]
				}`),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(prefix, "recurring_schedule.unit", "2"),
					resource.TestCheckResourceAttr(prefix, "recurring_schedule.end_type", "AfterOccurrences"),
					resource.TestCheckResourceAttr(prefix, "recurring_schedule.end_after_occurrences", "5"),
					resource.TestCheckResourceAttr(prefix, "recurring_schedule.days_of_week.#", "2"),
					checkOnServer(func(schedule *deploymentfreezes.RecurringSchedule) error {
						if schedule == nil || schedule.Unit != 2 || schedule.EndType != "AfterOccurrences" ||
							schedule.EndAfterOccurrences != 5 || len(schedule.DaysOfWeek) != 2 {
							return fmt.Errorf("recurring schedule on the server = %+v", schedule)
						}
						return nil
					}),
				),
			},
			{
				Config: config(""),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckNoResourceAttr(prefix, "recurring_schedule.type"),
					checkOnServer(func(schedule *deploymentfreezes.RecurringSchedule) error {
						if schedule != nil {
							return fmt.Errorf("recurring schedule on the server = %+v, want none", schedule)
						}
						return nil
					}),
				),
			},
		},
	})
}

func TestAccOctopusDeployProjectDeploymentFreezeRecurringScheduleUtcOffset(t *testing.T) {
	t.Skip("utc_offset_in_minutes = 600 fails with an inconsistent result after apply: the server returns 0")
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccProjectDeploymentFreezeConfig(space, localName, `
				recurring_schedule = {
					type                  = "Weekly"
					unit                  = 1
					end_type              = "Never"
					days_of_week          = ["Monday"]
					utc_offset_in_minutes = 600
				}`),
				Check: resource.TestCheckResourceAttr("octopusdeploy_project_deployment_freeze."+localName, "recurring_schedule.utc_offset_in_minutes", "600"),
			},
		},
	})
}

func testAccProjectDeploymentFreezeConfig(space *TestSpace, localName string, schedule string) string {
	year := time.Now().Year() + 1
	return space.ProviderConfig() + fmt.Sprintf(`
		resource "octopusdeploy_environment" "production" {
			name = "Production"
		}

		resource "octopusdeploy_project" "project" {
			name             = "Freeze Project"
			lifecycle_id     = "%s"
			project_group_id = "%s"
		}

		resource "octopusdeploy_project_deployment_freeze" "%s" {
			owner_id        = octopusdeploy_project.project.id
			name            = "Recurring Freeze"
			start           = "%d-11-21T06:30:00+10:00"
			end             = "%d-11-21T08:30:00+10:00"
			environment_ids = [octopusdeploy_environment.production.id]
			%s
		}`, space.LifecycleID, space.ProjectGroupID, localName, year, year, schedule)
}

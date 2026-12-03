package octopusdeploy_framework

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/filters"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/triggers"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccOctopusDeployProjectScheduledTriggerBasic(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_project_scheduled_trigger." + localName

	lifecycleLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	lifecycleName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectGroupLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectGroupName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environmentLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environmentName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environmentDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	triggerName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	triggerDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccProjectScheduledTriggerCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccProjectScheduledTriggerExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", triggerName),
					resource.TestCheckResourceAttr(prefix, "description", triggerDescription),
					resource.TestCheckResourceAttr(prefix, "space_id", space.ID),
					resource.TestCheckResourceAttrSet(prefix, "project_id"),
					// resource.TestCheckResourceAttr(prefix, "is_disabled", "false"),
					resource.TestCheckResourceAttr(prefix, "timezone", "UTC"),
					resource.TestCheckResourceAttr(prefix, "cron_expression_schedule.#", "1"),
					resource.TestCheckResourceAttr(prefix, "cron_expression_schedule.0.cron_expression", "0 0 6 * * MON-FRI"),
					resource.TestCheckResourceAttr(prefix, "deploy_latest_release_action.#", "1"),
					resource.TestCheckResourceAttrSet(prefix, "deploy_latest_release_action.0.source_environment_id"),
					resource.TestCheckResourceAttrSet(prefix, "deploy_latest_release_action.0.destination_environment_id"),
					resource.TestCheckResourceAttr(prefix, "deploy_latest_release_action.0.should_redeploy", "false"),
				),
				Config: testAccProjectScheduledTriggerBasic(space.ID, localName, lifecycleLocalName, lifecycleName, projectGroupLocalName, projectGroupName, projectLocalName, projectName, projectDescription, environmentLocalName, environmentName, environmentDescription, triggerName, triggerDescription),
			},
		},
	})
}

func TestAccOctopusDeployProjectScheduledTriggerUpdate(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_project_scheduled_trigger." + localName

	lifecycleLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	lifecycleName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectGroupLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectGroupName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environmentLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environmentName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environmentDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	triggerName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	triggerDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	newTriggerName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	newTriggerDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccProjectScheduledTriggerCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccProjectScheduledTriggerExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", triggerName),
					resource.TestCheckResourceAttr(prefix, "description", triggerDescription),
					// resource.TestCheckResourceAttr(prefix, "is_disabled", "false"),
				),
				Config: testAccProjectScheduledTriggerBasic(space.ID, localName, lifecycleLocalName, lifecycleName, projectGroupLocalName, projectGroupName, projectLocalName, projectName, projectDescription, environmentLocalName, environmentName, environmentDescription, triggerName, triggerDescription),
			},
			{
				Check: resource.ComposeTestCheckFunc(
					testAccProjectScheduledTriggerExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", newTriggerName),
					resource.TestCheckResourceAttr(prefix, "description", newTriggerDescription),
					resource.TestCheckResourceAttr(prefix, "is_disabled", "true"),
					resource.TestCheckResourceAttr(prefix, "deploy_latest_release_action.0.should_redeploy", "true"),
				),
				Config: testAccProjectScheduledTriggerUpdate(space.ID, localName, lifecycleLocalName, lifecycleName, projectGroupLocalName, projectGroupName, projectLocalName, projectName, projectDescription, environmentLocalName, environmentName, environmentDescription, newTriggerName, newTriggerDescription),
			},
		},
	})
}

func TestAccOctopusDeployProjectScheduledTriggerOnceDailySchedule(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_project_scheduled_trigger." + localName

	lifecycleLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	lifecycleName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectGroupLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectGroupName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environmentLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environmentName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environmentDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	triggerName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	triggerDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccProjectScheduledTriggerCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Check: resource.ComposeTestCheckFunc(
					testAccProjectScheduledTriggerExists(prefix),
					resource.TestCheckResourceAttr(prefix, "name", triggerName),
					resource.TestCheckResourceAttr(prefix, "once_daily_schedule.#", "1"),
					resource.TestCheckResourceAttr(prefix, "once_daily_schedule.0.start_time", "2024-01-01T08:00:00"),
					resource.TestCheckResourceAttr(prefix, "once_daily_schedule.0.days_of_week.#", "2"),
					resource.TestCheckResourceAttr(prefix, "once_daily_schedule.0.days_of_week.0", "Monday"),
					resource.TestCheckResourceAttr(prefix, "once_daily_schedule.0.days_of_week.1", "Friday"),
				),
				Config: testAccProjectScheduledTriggerOnceDailySchedule(space.ID, localName, lifecycleLocalName, lifecycleName, projectGroupLocalName, projectGroupName, projectLocalName, projectName, projectDescription, environmentLocalName, environmentName, environmentDescription, triggerName, triggerDescription),
			},
		},
	})
}

func TestAccOctopusDeployProjectScheduledTriggerContinuousDailySchedule(t *testing.T) {
	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	dependencies := testAccProjectScheduledTriggerDependencies(space.ID, "lifecycle", name, "group", name, "project", name, name, "environment", name, name)
	hourly := "octopusdeploy_project_scheduled_trigger.hourly"
	everyMinute := "octopusdeploy_project_scheduled_trigger.every_minute"

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccProjectScheduledTriggerCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config:      dependencies + testAccProjectScheduledTriggerConflictingActions(space.ID, name),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`Invalid Attribute Combination`),
			},
			{
				Config: dependencies + testAccProjectScheduledTriggerContinuousDailySchedule(space.ID, name),
				Check: resource.ComposeTestCheckFunc(
					testAccProjectScheduledTriggerExists(hourly),
					resource.TestCheckResourceAttr(hourly, "continuous_daily_schedule.0.interval", "OnceHourly"),
					resource.TestCheckResourceAttr(hourly, "continuous_daily_schedule.0.hour_interval", "3"),
					resource.TestCheckResourceAttr(hourly, "continuous_daily_schedule.0.minute_interval", "0"),
					resource.TestCheckResourceAttr(hourly, "continuous_daily_schedule.0.days_of_week.#", "2"),
					testAccProjectScheduledTriggerExists(everyMinute),
					resource.TestCheckResourceAttr(everyMinute, "continuous_daily_schedule.0.interval", "OnceEveryMinute"),
					resource.TestCheckResourceAttr(everyMinute, "continuous_daily_schedule.0.hour_interval", "0"),
					resource.TestCheckResourceAttr(everyMinute, "continuous_daily_schedule.0.minute_interval", "15"),
				),
			},
			{
				ResourceName:      hourly,
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      everyMinute,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// The schedule validators ignore case, so lowercase values must create the intended schedule and state keeps the
// configured values.
func TestAccOctopusDeployProjectScheduledTriggerLowercaseScheduleValues(t *testing.T) {
	space := NewTestSpace(t)
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	dependencies := testAccProjectScheduledTriggerDependencies(space.ID, "lifecycle", name, "group", name, "project", name, name, "environment", name, name)
	continuous := "octopusdeploy_project_scheduled_trigger.continuous"
	monthly := "octopusdeploy_project_scheduled_trigger.monthly"
	config := dependencies + fmt.Sprintf(`
	resource "octopusdeploy_project_scheduled_trigger" "continuous" {
		name       = "%[1]s continuous"
		space_id   = "%[2]s"
		project_id = octopusdeploy_project.project.id

		deploy_new_release_action {
			destination_environment_id = octopusdeploy_environment.environment.id
		}

		continuous_daily_schedule {
			interval      = "oncehourly"
			hour_interval = 3
			run_after     = "2024-01-01T08:00:00"
			run_until     = "2024-01-01T18:00:00"
			days_of_week  = ["monday", "FRIDAY"]
		}
	}

	resource "octopusdeploy_project_scheduled_trigger" "monthly" {
		name       = "%[1]s monthly"
		space_id   = "%[2]s"
		project_id = octopusdeploy_project.project.id

		deploy_new_release_action {
			destination_environment_id = octopusdeploy_environment.environment.id
		}

		days_per_month_schedule {
			start_time            = "2024-01-01T08:00:00"
			monthly_schedule_type = "dayofmonth"
			day_number_of_month   = "2"
			day_of_week           = "tuesday"
		}
	}`, name, space.ID)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccProjectScheduledTriggerCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(continuous, "continuous_daily_schedule.0.interval", "oncehourly"),
					resource.TestCheckResourceAttr(continuous, "continuous_daily_schedule.0.days_of_week.0", "monday"),
					resource.TestCheckResourceAttr(continuous, "continuous_daily_schedule.0.days_of_week.1", "FRIDAY"),
					resource.TestCheckResourceAttr(monthly, "days_per_month_schedule.0.monthly_schedule_type", "dayofmonth"),
					resource.TestCheckResourceAttr(monthly, "days_per_month_schedule.0.day_of_week", "tuesday"),
					func(s *terraform.State) error {
						trigger, err := triggers.GetById(octoClient, space.ID, s.RootModule().Resources[continuous].Primary.ID)
						if err != nil {
							return err
						}
						filter := trigger.Filter.(*filters.ContinuousDailyScheduledTriggerFilter)
						if filter.Interval == nil || *filter.Interval != filters.OnceHourly {
							return fmt.Errorf("expected interval OnceHourly, got %v", filter.Interval)
						}
						if fmt.Sprint(filter.Days) != fmt.Sprint([]filters.Weekday{filters.Monday, filters.Friday}) {
							return fmt.Errorf("expected days Monday and Friday, got %v", filter.Days)
						}
						return nil
					},
					func(s *terraform.State) error {
						trigger, err := triggers.GetById(octoClient, space.ID, s.RootModule().Resources[monthly].Primary.ID)
						if err != nil {
							return err
						}
						filter := trigger.Filter.(*filters.DaysPerMonthScheduledTriggerFilter)
						if filter.MonthlySchedule != filters.DayOfMonth {
							return fmt.Errorf("expected monthly schedule DayOfMonth, got %v", filter.MonthlySchedule)
						}
						if filter.Day == nil || *filter.Day != filters.Tuesday {
							return fmt.Errorf("expected day Tuesday, got %v", filter.Day)
						}
						return nil
					},
				),
			},
			{
				Config:   config,
				PlanOnly: true,
			},
		},
	})
}

func testAccProjectScheduledTriggerContinuousDailySchedule(spaceID, name string) string {
	return fmt.Sprintf(`
	resource "octopusdeploy_project_scheduled_trigger" "hourly" {
		name       = "%[1]s hourly"
		space_id   = "%[2]s"
		project_id = octopusdeploy_project.project.id

		deploy_new_release_action {
			destination_environment_id = octopusdeploy_environment.environment.id
		}

		continuous_daily_schedule {
			interval      = "OnceHourly"
			hour_interval = 3
			run_after     = "2024-01-01T08:00:00"
			run_until     = "2024-01-01T18:00:00"
			days_of_week  = ["Monday", "Friday"]
		}
	}

	resource "octopusdeploy_project_scheduled_trigger" "every_minute" {
		name       = "%[1]s every minute"
		space_id   = "%[2]s"
		project_id = octopusdeploy_project.project.id

		deploy_latest_release_action {
			source_environment_id      = octopusdeploy_environment.environment.id
			destination_environment_id = octopusdeploy_environment.environment.id
			should_redeploy            = false
		}

		continuous_daily_schedule {
			interval        = "OnceEveryMinute"
			minute_interval = 15
			run_after       = "2024-01-01T08:00:00"
			run_until       = "2024-01-01T18:00:00"
			days_of_week    = ["Tuesday"]
		}
	}`, name, spaceID)
}

func testAccProjectScheduledTriggerConflictingActions(spaceID, name string) string {
	return fmt.Sprintf(`
	resource "octopusdeploy_project_scheduled_trigger" "conflicting" {
		name       = "%[1]s conflicting"
		space_id   = "%[2]s"
		project_id = octopusdeploy_project.project.id

		deploy_new_release_action {
			destination_environment_id = octopusdeploy_environment.environment.id
		}

		deploy_latest_release_action {
			source_environment_id      = octopusdeploy_environment.environment.id
			destination_environment_id = octopusdeploy_environment.environment.id
		}

		cron_expression_schedule {
			cron_expression = "0 0 6 * * MON-FRI"
		}
	}`, name, spaceID)
}

func TestAccOctopusDeployProjectScheduledTriggerImport(t *testing.T) {
	space := NewTestSpace(t)
	localName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	resourceName := "octopusdeploy_project_scheduled_trigger." + localName

	lifecycleLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	lifecycleName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectGroupLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectGroupName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	projectDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environmentLocalName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environmentName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	environmentDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	triggerName := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	triggerDescription := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)

	resource.Test(t, resource.TestCase{
		CheckDestroy:             testAccProjectScheduledTriggerCheckDestroy,
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: testAccProjectScheduledTriggerBasic(space.ID, localName, lifecycleLocalName, lifecycleName, projectGroupLocalName, projectGroupName, projectLocalName, projectName, projectDescription, environmentLocalName, environmentName, environmentDescription, triggerName, triggerDescription),
			},
			{
				ResourceName:            resourceName,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"project_id", "id", "is_disabled"},
				ImportStateIdFunc:       testAccProjectScheduledTriggerImportStateIdFunc(resourceName),
			},
		},
	})
}

func testAccProjectScheduledTriggerBasic(spaceID, localName, lifecycleLocalName, lifecycleName, projectGroupLocalName, projectGroupName, projectLocalName, projectName, projectDescription, environmentLocalName, environmentName, environmentDescription, triggerName, triggerDescription string) string {
	return testAccProjectScheduledTriggerDependencies(spaceID, lifecycleLocalName, lifecycleName, projectGroupLocalName, projectGroupName, projectLocalName, projectName, projectDescription, environmentLocalName, environmentName, environmentDescription) + fmt.Sprintf(`
	resource "octopusdeploy_project_scheduled_trigger" "%s" {
		name        = "%s"
		description = "%s"
		space_id    = "%s"
		project_id  = octopusdeploy_project.%s.id

		deploy_latest_release_action {
			source_environment_id      = octopusdeploy_environment.%s.id
			destination_environment_id = octopusdeploy_environment.%s.id
			should_redeploy           = false
		}

		cron_expression_schedule {
			cron_expression = "0 0 6 * * MON-FRI"
		}

		timezone = "UTC"
	}`, localName, triggerName, triggerDescription, spaceID, projectLocalName, environmentLocalName, environmentLocalName)
}

func testAccProjectScheduledTriggerUpdate(spaceID, localName, lifecycleLocalName, lifecycleName, projectGroupLocalName, projectGroupName, projectLocalName, projectName, projectDescription, environmentLocalName, environmentName, environmentDescription, triggerName, triggerDescription string) string {
	return testAccProjectScheduledTriggerDependencies(spaceID, lifecycleLocalName, lifecycleName, projectGroupLocalName, projectGroupName, projectLocalName, projectName, projectDescription, environmentLocalName, environmentName, environmentDescription) + fmt.Sprintf(`
	resource "octopusdeploy_project_scheduled_trigger" "%s" {
		name        = "%s"
		description = "%s"
		space_id    = "%s"
		project_id  = octopusdeploy_project.%s.id
		is_disabled = true

		deploy_latest_release_action {
			source_environment_id      = octopusdeploy_environment.%s.id
			destination_environment_id = octopusdeploy_environment.%s.id
			should_redeploy           = true
		}

		cron_expression_schedule {
			cron_expression = "0 0 8 * * MON-FRI"
		}

		timezone = "UTC"
	}`, localName, triggerName, triggerDescription, spaceID, projectLocalName, environmentLocalName, environmentLocalName)
}

func testAccProjectScheduledTriggerOnceDailySchedule(spaceID, localName, lifecycleLocalName, lifecycleName, projectGroupLocalName, projectGroupName, projectLocalName, projectName, projectDescription, environmentLocalName, environmentName, environmentDescription, triggerName, triggerDescription string) string {
	return testAccProjectScheduledTriggerDependencies(spaceID, lifecycleLocalName, lifecycleName, projectGroupLocalName, projectGroupName, projectLocalName, projectName, projectDescription, environmentLocalName, environmentName, environmentDescription) + fmt.Sprintf(`
	resource "octopusdeploy_project_scheduled_trigger" "%s" {
		name        = "%s"
		description = "%s"
		space_id    = "%s"
		project_id  = octopusdeploy_project.%s.id

		deploy_latest_release_action {
			source_environment_id      = octopusdeploy_environment.%s.id
			destination_environment_id = octopusdeploy_environment.%s.id
			should_redeploy           = false
		}

		once_daily_schedule {
			start_time    = "2024-01-01T08:00:00"
			days_of_week  = ["Monday", "Friday"]
		}

		timezone = "America/New_York"
	}`, localName, triggerName, triggerDescription, spaceID, projectLocalName, environmentLocalName, environmentLocalName)
}

func testAccProjectScheduledTriggerDependencies(spaceID, lifecycleLocalName, lifecycleName, projectGroupLocalName, projectGroupName, projectLocalName, projectName, projectDescription, environmentLocalName, environmentName, environmentDescription string) string {
	return providerSpaceConfig(spaceID) + fmt.Sprintf(`
	resource "octopusdeploy_lifecycle" "%s" {
		space_id = "%s"
		name = "%s"
	}

	resource "octopusdeploy_project_group" "%s" {
		space_id = "%s"
		name = "%s"
	}

	resource "octopusdeploy_environment" "%s" {
		space_id    = "%s"
		name        = "%s"
		description = "%s"
	}

	resource "octopusdeploy_project" "%s" {
		space_id         = "%s"
		description      = "%s"
		lifecycle_id     = octopusdeploy_lifecycle.%s.id
		name             = "%s"
		project_group_id = octopusdeploy_project_group.%s.id
	}`,
		lifecycleLocalName, spaceID, lifecycleName,
		projectGroupLocalName, spaceID, projectGroupName,
		environmentLocalName, spaceID, environmentName, environmentDescription,
		projectLocalName, spaceID, projectDescription, lifecycleLocalName, projectName, projectGroupLocalName)
}

func testAccProjectScheduledTriggerExists(prefix string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs := s.RootModule().Resources[prefix]
		if _, err := triggers.GetById(octoClient, rs.Primary.Attributes["space_id"], rs.Primary.ID); err != nil {
			return err
		}

		return nil
	}
}

func testAccProjectScheduledTriggerCheckDestroy(s *terraform.State) error {
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "octopusdeploy_project_scheduled_trigger" {
			continue
		}

		if trigger, err := triggers.GetById(octoClient, rs.Primary.Attributes["space_id"], rs.Primary.ID); err == nil && trigger != nil {
			return fmt.Errorf("project scheduled trigger (%s) still exists", trigger.GetID())
		}
	}

	return nil
}

func testAccProjectScheduledTriggerImportStateIdFunc(resourceName string) resource.ImportStateIdFunc {
	return func(s *terraform.State) (string, error) {
		rs, ok := s.RootModule().Resources[resourceName]
		if !ok {
			return "", fmt.Errorf("Not found: %s", resourceName)
		}

		return rs.Primary.ID, nil
	}
}

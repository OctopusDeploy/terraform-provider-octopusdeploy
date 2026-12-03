package octopusdeploy_framework

import (
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/filters"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/projects"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/triggers"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func continuousDailyTriggerModel(interval string, days ...string) *schemas.ProjectScheduledTriggerResourceModel {
	return &schemas.ProjectScheduledTriggerResourceModel{
		ContinuousDailySchedule: []schemas.ScheduledTriggerContinuousDailyModel{{
			Interval:   types.StringValue(interval),
			RunAfter:   types.StringValue("2024-01-01T08:00:00"),
			RunUntil:   types.StringValue("2024-01-01T18:00:00"),
			DaysOfWeek: util.FlattenStringList(days),
		}},
	}
}

// The schema validators ignore case, so lowercase values must map to the intended schedule, and state keeps them.
func TestProjectScheduledTriggerIgnoresScheduleCase(t *testing.T) {
	model := continuousDailyTriggerModel("oncehourly", "monday", "FRIDAY")

	trigger, err := expandProjectScheduledTrigger(model, &projects.Project{})
	require.NoError(t, err)
	filter := trigger.Filter.(*filters.ContinuousDailyScheduledTriggerFilter)
	assert.Equal(t, filters.OnceHourly, *filter.Interval)
	assert.Equal(t, []filters.Weekday{filters.Monday, filters.Friday}, filter.Days)

	prior := model.ContinuousDailySchedule[0]
	flattenProjectScheduledTrigger(&triggers.ProjectTrigger{Filter: filter}, model)
	assert.Equal(t, prior.Interval, model.ContinuousDailySchedule[0].Interval)
	assert.Equal(t, prior.DaysOfWeek, model.ContinuousDailySchedule[0].DaysOfWeek)
}

func TestProjectScheduledTriggerReportsInvalidScheduleValues(t *testing.T) {
	_, err := expandProjectScheduledTrigger(continuousDailyTriggerModel("OnceHourly", "Funday"), &projects.Project{})
	assert.ErrorContains(t, err, `invalid days_of_week "Funday"`)

	_, err = expandProjectScheduledTrigger(continuousDailyTriggerModel("Fortnightly", "Monday"), &projects.Project{})
	assert.ErrorContains(t, err, `invalid interval "Fortnightly"`)
}

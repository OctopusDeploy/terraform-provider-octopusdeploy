package octopusdeploy_framework

import (
	"context"
	goerrors "errors"
	"fmt"
	"strings"
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/actions"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/filters"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/projects"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/triggers"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var errMultipleScheduledTriggerSchedules = goerrors.New("only one of 'once_daily_schedule', 'continuous_daily_schedule', 'days_per_month_schedule', or 'cron_expression_schedule' can be set")

type projectScheduledTriggerResource struct {
	*Config
}

func NewProjectScheduledTriggerResource() resource.Resource {
	return &projectScheduledTriggerResource{}
}

var _ resource.ResourceWithImportState = &projectScheduledTriggerResource{}

func (r *projectScheduledTriggerResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("project_scheduled_trigger")
}

func (r *projectScheduledTriggerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.ProjectScheduledTriggerSchema{}.GetResourceSchema()
}

func (r *projectScheduledTriggerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *projectScheduledTriggerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *projectScheduledTriggerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data schemas.ProjectScheduledTriggerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, fmt.Sprintf("creating project scheduled trigger: %s", data.Name.ValueString()))

	project, err := projects.GetByID(r.Client, data.SpaceID.ValueString(), data.ProjectID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("unable to create project scheduled trigger", err.Error())
		return
	}

	projectTrigger, err := expandProjectScheduledTrigger(&data, project)
	if err != nil {
		resp.Diagnostics.AddError("unable to create project scheduled trigger", err.Error())
		return
	}

	createdTrigger, err := triggers.Add(r.Client, projectTrigger)
	if err != nil {
		resp.Diagnostics.AddError("unable to create project scheduled trigger", err.Error())
		return
	}

	data.ID = types.StringValue(createdTrigger.GetID())

	tflog.Info(ctx, fmt.Sprintf("project scheduled trigger created (%s)", data.ID.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *projectScheduledTriggerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data schemas.ProjectScheduledTriggerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// An imported trigger has no space_id yet; triggers.GetById then uses the provider's space.
	projectTrigger, err := triggers.GetById(r.Client, data.SpaceID.ValueString(), data.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, data, err, "project scheduled trigger"); err != nil {
			resp.Diagnostics.AddError("unable to load project scheduled trigger", err.Error())
		}
		return
	}

	flattenProjectScheduledTrigger(projectTrigger, &data)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *projectScheduledTriggerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state schemas.ProjectScheduledTriggerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, fmt.Sprintf("updating project scheduled trigger (%s)", state.ID.ValueString()))

	project, err := projects.GetByID(r.Client, data.SpaceID.ValueString(), data.ProjectID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("unable to update project scheduled trigger", err.Error())
		return
	}

	projectTrigger, err := expandProjectScheduledTrigger(&data, project)
	if err != nil {
		resp.Diagnostics.AddError("unable to update project scheduled trigger", err.Error())
		return
	}
	projectTrigger.ID = state.ID.ValueString()

	updatedTrigger, err := triggers.Update(r.Client, projectTrigger)
	if err != nil {
		resp.Diagnostics.AddError("unable to update project scheduled trigger", err.Error())
		return
	}

	data.ID = types.StringValue(updatedTrigger.GetID())

	tflog.Info(ctx, fmt.Sprintf("project scheduled trigger updated (%s)", data.ID.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *projectScheduledTriggerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data schemas.ProjectScheduledTriggerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := triggers.DeleteById(r.Client, data.SpaceID.ValueString(), data.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete project scheduled trigger", err.Error())
	}
}

func expandProjectScheduledTrigger(data *schemas.ProjectScheduledTriggerResourceModel, project *projects.Project) (*triggers.ProjectTrigger, error) {
	timezone := data.Timezone.ValueString()
	channelID := data.ChannelID.ValueString()
	tenantIDs := expandStringListNotNil(data.TenantIDs)

	var action actions.ITriggerAction
	var filter filters.ITriggerFilter

	if len(data.DeployLatestReleaseAction) > 0 {
		a := data.DeployLatestReleaseAction[0]
		deploymentAction := actions.NewDeployLatestReleaseAction(
			a.DestinationEnvironmentID.ValueString(),
			a.ShouldRedeploy.ValueBool(),
			[]string{a.SourceEnvironmentID.ValueString()},
			"",
		)
		deploymentAction.Channel = channelID
		deploymentAction.Tenants = tenantIDs
		action = deploymentAction
	}

	if len(data.DeployNewReleaseAction) > 0 {
		a := data.DeployNewReleaseAction[0]
		deploymentAction := actions.NewDeployNewReleaseAction(
			a.DestinationEnvironmentID.ValueString(),
			"",
			&actions.VersionControlReference{GitRef: a.GitReference.ValueString()},
		)
		deploymentAction.Channel = channelID
		deploymentAction.Tenants = tenantIDs
		action = deploymentAction
	}

	if len(data.RunRunbookAction) > 0 {
		a := data.RunRunbookAction[0]
		runbookAction := actions.NewRunRunbookAction()
		runbookAction.Runbook = a.RunbookID.ValueString()
		runbookAction.Environments = expandStringListNotNil(a.TargetEnvironmentIDs)
		runbookAction.Tenants = tenantIDs
		action = runbookAction
	}

	if len(data.OnceDailySchedule) > 0 {
		s := data.OnceDailySchedule[0]
		startTime, err := time.Parse(filters.RFC3339NanoNoZone, s.StartTime.ValueString())
		if err != nil {
			return nil, err
		}

		days, err := expandWeekdays(s.DaysOfWeek)
		if err != nil {
			return nil, err
		}

		onceDailyFilter := filters.NewOnceDailyScheduledTriggerFilter(days, startTime)
		onceDailyFilter.TimeZone = timezone
		filter = onceDailyFilter
	}

	if len(data.ContinuousDailySchedule) > 0 {
		if filter != nil {
			return nil, errMultipleScheduledTriggerSchedules
		}

		s := data.ContinuousDailySchedule[0]
		interval, err := parseEnumIgnoringCase("interval", s.Interval.ValueString(), filters.DailyScheduledIntervalValues())
		if err != nil {
			return nil, err
		}
		days, err := expandWeekdays(s.DaysOfWeek)
		if err != nil {
			return nil, err
		}
		runAfter, err := time.Parse(filters.RFC3339NanoNoZone, s.RunAfter.ValueString())
		if err != nil {
			return nil, err
		}
		runUntil, err := time.Parse(filters.RFC3339NanoNoZone, s.RunUntil.ValueString())
		if err != nil {
			return nil, err
		}

		continuousDailyFilter := filters.NewContinuousDailyScheduledTriggerFilter(days, timezone)
		continuousDailyFilter.Interval = &interval
		continuousDailyFilter.RunAfter = &runAfter
		continuousDailyFilter.RunUntil = &runUntil

		if interval == filters.OnceHourly {
			hourInterval := int16(s.HourInterval.ValueInt64())
			continuousDailyFilter.HourInterval = &hourInterval
		} else if interval == filters.OnceEveryMinute {
			minuteInterval := int16(s.MinuteInterval.ValueInt64())
			continuousDailyFilter.MinuteInterval = &minuteInterval
		}

		filter = continuousDailyFilter
	}

	if len(data.DaysPerMonthSchedule) > 0 {
		if filter != nil {
			return nil, errMultipleScheduledTriggerSchedules
		}

		s := data.DaysPerMonthSchedule[0]
		startTime, _ := time.Parse(filters.RFC3339NanoNoZone, s.StartTime.ValueString())
		monthlyScheduleType, err := parseEnumIgnoringCase("monthly_schedule_type", s.MonthlyScheduleType.ValueString(), filters.MonthlyScheduleValues())
		if err != nil {
			return nil, err
		}
		dayOfWeek, err := parseEnumIgnoringCase("day_of_week", s.DayOfWeek.ValueString(), filters.WeekdayValues())
		if err != nil {
			return nil, err
		}

		daysPerMonthFilter := filters.NewDaysPerMonthScheduledTriggerFilter(monthlyScheduleType, startTime)
		daysPerMonthFilter.DateOfMonth = s.DateOfMonth.ValueString()
		daysPerMonthFilter.DayNumberOfMonth = s.DayNumberOfMonth.ValueString()
		daysPerMonthFilter.Day = &dayOfWeek
		daysPerMonthFilter.TimeZone = timezone
		filter = daysPerMonthFilter
	}

	if len(data.CronExpressionSchedule) > 0 {
		if filter != nil {
			return nil, errMultipleScheduledTriggerSchedules
		}

		filter = filters.NewCronScheduledTriggerFilter(data.CronExpressionSchedule[0].CronExpression.ValueString(), timezone)
	}

	description := data.Description.ValueString()
	projectTrigger := triggers.NewProjectTrigger(data.Name.ValueString(), description, data.IsDisabled.ValueBool(), project, action, filter)
	projectTrigger.Description = description

	return projectTrigger, nil
}

// flattenProjectScheduledTrigger copies the trigger into data, which holds the prior state. Optional attributes without
// defaults keep a null prior value when the API returns the zero value, so an unset attribute does not show a diff.
// should_redeploy has no prior value on import and then takes the API value, as in the SDK resource.
// channel_id is not returned by this mapping and keeps its prior value, as in the SDK resource.
func flattenProjectScheduledTrigger(projectTrigger *triggers.ProjectTrigger, data *schemas.ProjectScheduledTriggerResourceModel) {
	data.ID = types.StringValue(projectTrigger.GetID())
	data.Name = types.StringValue(projectTrigger.Name)
	data.Description = stringOrPriorNull(projectTrigger.Description, data.Description)
	data.ProjectID = types.StringValue(projectTrigger.ProjectID)
	data.SpaceID = types.StringValue(projectTrigger.SpaceID)
	data.IsDisabled = boolOrPriorNull(projectTrigger.IsDisabled, data.IsDisabled)

	switch action := projectTrigger.Action.(type) {
	case *actions.DeployLatestReleaseAction:
		shouldRedeploy := types.BoolValue(action.ShouldRedeploy)
		if len(data.DeployLatestReleaseAction) > 0 {
			shouldRedeploy = boolOrPriorNull(action.ShouldRedeploy, data.DeployLatestReleaseAction[0].ShouldRedeploy)
		}
		sourceEnvironmentID := ""
		if len(action.SourceEnvironments) > 0 {
			sourceEnvironmentID = action.SourceEnvironments[0]
		}
		data.TenantIDs = flattenOptionalStringList(action.Tenants, data.TenantIDs)
		data.DeployLatestReleaseAction = []schemas.ScheduledTriggerDeployLatestReleaseModel{{
			SourceEnvironmentID:      types.StringValue(sourceEnvironmentID),
			DestinationEnvironmentID: types.StringValue(action.DestinationEnvironment),
			ShouldRedeploy:           shouldRedeploy,
		}}
		data.DeployNewReleaseAction = []schemas.ScheduledTriggerDeployNewReleaseModel{}
		data.RunRunbookAction = []schemas.ScheduledTriggerRunRunbookModel{}
	case *actions.DeployNewReleaseAction:
		gitReference := ""
		if action.VersionControlReference != nil {
			gitReference = action.VersionControlReference.GitRef
		}
		data.TenantIDs = flattenOptionalStringList(action.Tenants, data.TenantIDs)
		data.DeployLatestReleaseAction = []schemas.ScheduledTriggerDeployLatestReleaseModel{}
		data.DeployNewReleaseAction = []schemas.ScheduledTriggerDeployNewReleaseModel{{
			DestinationEnvironmentID: types.StringValue(action.Environment),
			GitReference:             util.StringOrNull(gitReference),
		}}
		data.RunRunbookAction = []schemas.ScheduledTriggerRunRunbookModel{}
	case *actions.RunRunbookAction:
		data.TenantIDs = flattenOptionalStringList(action.Tenants, data.TenantIDs)
		data.DeployLatestReleaseAction = []schemas.ScheduledTriggerDeployLatestReleaseModel{}
		data.DeployNewReleaseAction = []schemas.ScheduledTriggerDeployNewReleaseModel{}
		data.RunRunbookAction = []schemas.ScheduledTriggerRunRunbookModel{{
			RunbookID:            types.StringValue(action.Runbook),
			TargetEnvironmentIDs: util.FlattenStringList(action.Environments),
		}}
	}

	// The schedule validators ignore case, so values that only differ in case keep the prior (configured) value.
	var priorOnceDaily schemas.ScheduledTriggerOnceDailyScheduleModel
	if len(data.OnceDailySchedule) > 0 {
		priorOnceDaily = data.OnceDailySchedule[0]
	}
	var priorContinuous schemas.ScheduledTriggerContinuousDailyModel
	if len(data.ContinuousDailySchedule) > 0 {
		priorContinuous = data.ContinuousDailySchedule[0]
	}
	var priorDaysPerMonth schemas.ScheduledTriggerDaysPerMonthModel
	if len(data.DaysPerMonthSchedule) > 0 {
		priorDaysPerMonth = data.DaysPerMonthSchedule[0]
	}

	switch filter := projectTrigger.Filter.(type) {
	case *filters.OnceDailyScheduledTriggerFilter:
		clearScheduledTriggerSchedules(data)
		data.OnceDailySchedule = []schemas.ScheduledTriggerOnceDailyScheduleModel{{
			StartTime:  types.StringValue(filter.Start.Format(filters.RFC3339NanoNoZone)),
			DaysOfWeek: flattenWeekdays(filter.Days, priorOnceDaily.DaysOfWeek),
		}}
		data.Timezone = types.StringValue(filter.TimeZone)
	case *filters.ContinuousDailyScheduledTriggerFilter:
		clearScheduledTriggerSchedules(data)
		data.ContinuousDailySchedule = []schemas.ScheduledTriggerContinuousDailyModel{{
			Interval:       stringKeepingPriorCase(formatInterval(filter.Interval), priorContinuous.Interval),
			HourInterval:   types.Int64Value(int64(int16OrZero(filter.HourInterval))),
			MinuteInterval: types.Int64Value(int64(int16OrZero(filter.MinuteInterval))),
			RunAfter:       types.StringValue(formatScheduleTime(filter.RunAfter)),
			RunUntil:       types.StringValue(formatScheduleTime(filter.RunUntil)),
			DaysOfWeek:     flattenWeekdays(filter.Days, priorContinuous.DaysOfWeek),
		}}
		data.Timezone = types.StringValue(filter.TimeZone)
	case *filters.DaysPerMonthScheduledTriggerFilter:
		clearScheduledTriggerSchedules(data)
		dayOfWeek := filters.Sunday.String()
		if filter.Day != nil {
			dayOfWeek = filter.Day.String()
		}
		data.DaysPerMonthSchedule = []schemas.ScheduledTriggerDaysPerMonthModel{{
			StartTime:           types.StringValue(filter.Start.Format(filters.RFC3339NanoNoZone)),
			MonthlyScheduleType: stringKeepingPriorCase(filter.MonthlySchedule.String(), priorDaysPerMonth.MonthlyScheduleType),
			DateOfMonth:         util.StringOrNull(filter.DateOfMonth),
			DayNumberOfMonth:    util.StringOrNull(filter.DayNumberOfMonth),
			DayOfWeek:           stringKeepingPriorCase(dayOfWeek, priorDaysPerMonth.DayOfWeek),
		}}
		data.Timezone = types.StringValue(filter.TimeZone)
	case *filters.CronScheduledTriggerFilter:
		clearScheduledTriggerSchedules(data)
		data.CronExpressionSchedule = []schemas.ScheduledTriggerCronExpressionModel{{
			CronExpression: types.StringValue(filter.CronExpression),
		}}
		data.Timezone = types.StringValue(filter.TimeZone)
	}
}

func clearScheduledTriggerSchedules(data *schemas.ProjectScheduledTriggerResourceModel) {
	data.OnceDailySchedule = []schemas.ScheduledTriggerOnceDailyScheduleModel{}
	data.ContinuousDailySchedule = []schemas.ScheduledTriggerContinuousDailyModel{}
	data.DaysPerMonthSchedule = []schemas.ScheduledTriggerDaysPerMonthModel{}
	data.CronExpressionSchedule = []schemas.ScheduledTriggerCronExpressionModel{}
}

func expandWeekdays(list types.List) ([]filters.Weekday, error) {
	days := expandStringListNotNil(list)
	parsedDays := make([]filters.Weekday, len(days))
	for i := range days {
		day, err := parseEnumIgnoringCase("days_of_week", days[i], filters.WeekdayValues())
		if err != nil {
			return nil, err
		}
		parsedDays[i] = day
	}
	return parsedDays, nil
}

// flattenWeekdays returns the day names, keeping the prior list when it names the same days in another case.
func flattenWeekdays(days []filters.Weekday, prior types.List) types.List {
	names := make([]string, len(days))
	for i, day := range days {
		names[i] = day.String()
	}
	if !prior.IsNull() && !prior.IsUnknown() {
		priorNames := util.ExpandStringList(prior)
		if len(priorNames) == len(names) {
			same := true
			for i := range names {
				same = same && strings.EqualFold(priorNames[i], names[i])
			}
			if same {
				return prior
			}
		}
	}
	return util.FlattenStringList(names)
}

// parseEnumIgnoringCase returns the value whose name matches s ignoring case, as the schema validators allow.
func parseEnumIgnoringCase[T fmt.Stringer](attribute string, s string, values []T) (T, error) {
	for _, value := range values {
		if strings.EqualFold(value.String(), s) {
			return value, nil
		}
	}
	var zero T
	return zero, fmt.Errorf("invalid %s %q", attribute, s)
}

// stringKeepingPriorCase returns value, or the prior value when it only differs in case.
func stringKeepingPriorCase(value string, prior types.String) types.String {
	if !prior.IsNull() && !prior.IsUnknown() && strings.EqualFold(prior.ValueString(), value) {
		return prior
	}
	return types.StringValue(value)
}

// expandStringListNotNil returns an empty slice for a null list, as the SDK resource sent [] rather than null.
func expandStringListNotNil(list types.List) []string {
	if values := util.ExpandStringList(list); values != nil {
		return values
	}
	return []string{}
}

func stringOrPriorNull(value string, prior types.String) types.String {
	if value == "" && prior.IsNull() {
		return prior
	}
	return types.StringValue(value)
}

func boolOrPriorNull(value bool, prior types.Bool) types.Bool {
	if !value && prior.IsNull() {
		return prior
	}
	return types.BoolValue(value)
}

func formatScheduleTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(filters.RFC3339NanoNoZone)
}

func int16OrZero(v *int16) int16 {
	if v == nil {
		return 0
	}
	return *v
}

func formatInterval(interval *filters.DailyScheduledInterval) string {
	if interval == nil {
		return ""
	}
	return interval.String()
}

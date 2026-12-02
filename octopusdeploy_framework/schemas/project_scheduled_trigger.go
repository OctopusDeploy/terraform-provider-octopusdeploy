package schemas

import (
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas/planmodifiers"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ProjectScheduledTriggerSchema struct{}

var _ EntitySchema = ProjectScheduledTriggerSchema{}

func (p ProjectScheduledTriggerSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "This resource manages a scheduled trigger for a project or runbook in Octopus Deploy.",
		Attributes: map[string]resourceSchema.Attribute{
			"id":   GetIdResourceSchema(),
			"name": GetNameResourceSchema(true),
			"description": resourceSchema.StringAttribute{
				Description: "A description of the trigger.",
				Optional:    true,
			},
			"project_id": resourceSchema.StringAttribute{
				Description:   "The ID of the project to attach the trigger.",
				Required:      true,
				Validators:    []validator.String{NotWhiteSpaceStringValidator()},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"space_id": resourceSchema.StringAttribute{
				Description:   "The space ID where this trigger's project exists.",
				Required:      true,
				Validators:    []validator.String{NotWhiteSpaceStringValidator()},
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"channel_id": resourceSchema.StringAttribute{
				Description: "The channel ID to use when creating the release. Will use the default channel if left blank.",
				Optional:    true,
				Validators:  []validator.String{NotWhiteSpaceStringValidator()},
			},
			"tenant_ids": resourceSchema.ListAttribute{
				Description: "The IDs of the tenants to deploy to.",
				ElementType: types.StringType,
				Optional:    true,
			},
			"is_disabled": resourceSchema.BoolAttribute{
				Description: "Indicates whether the trigger is disabled.",
				Optional:    true,
			},
			"timezone": resourceSchema.StringAttribute{
				Description: "The timezone for the trigger.",
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("UTC"),
			},
		},
		Blocks: map[string]resourceSchema.Block{
			"deploy_latest_release_action": resourceSchema.SetNestedBlock{
				Description: "Configuration for deploying the latest release. Can not be used with 'deploy_new_release_action' or 'run_runbook_action'.",
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"source_environment_id": resourceSchema.StringAttribute{
							Description: "The environment ID to use when selecting the release to deploy from.",
							Required:    true,
							Validators:  []validator.String{NotWhiteSpaceStringValidator()},
						},
						"destination_environment_id": resourceSchema.StringAttribute{
							Description: "The environment ID to deploy the selected release to.",
							Required:    true,
							Validators:  []validator.String{NotWhiteSpaceStringValidator()},
						},
						"should_redeploy": resourceSchema.BoolAttribute{
							Description: "Enable to re-deploy to the deployment targets even if they are already up-to-date with the current deployment.",
							Optional:    true,
						},
					},
				},
				Validators: []validator.Set{
					setvalidator.SizeAtMost(1),
					setvalidator.ConflictsWith(path.MatchRoot("deploy_new_release_action"), path.MatchRoot("run_runbook_action")),
				},
			},
			"deploy_new_release_action": resourceSchema.SetNestedBlock{
				Description: "Configuration for deploying a new release. Can not be used with 'deploy_latest_release_action' or 'run_runbook_action'.",
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"destination_environment_id": resourceSchema.StringAttribute{
							Description: "The environment ID to deploy the selected release to.",
							Required:    true,
							Validators:  []validator.String{NotWhiteSpaceStringValidator()},
						},
						"git_reference": resourceSchema.StringAttribute{
							Description: "The git reference to use when creating the release. Can be a branch, tag, or commit hash.",
							Optional:    true,
						},
					},
				},
				Validators: []validator.Set{
					setvalidator.SizeAtMost(1),
					setvalidator.ConflictsWith(path.MatchRoot("deploy_latest_release_action"), path.MatchRoot("run_runbook_action")),
				},
			},
			"run_runbook_action": resourceSchema.SetNestedBlock{
				Description: "Configuration for running a runbook. Can not be used with 'deploy_latest_release_action' or 'deploy_new_release_action'.",
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"target_environment_ids": resourceSchema.ListAttribute{
							Description: "The IDs of the environments to run the runbook in.",
							ElementType: types.StringType,
							Required:    true,
						},
						"runbook_id": resourceSchema.StringAttribute{
							Description: "The ID of the runbook to run.",
							Required:    true,
							Validators:  []validator.String{NotWhiteSpaceStringValidator()},
						},
					},
				},
				Validators: []validator.Set{
					setvalidator.SizeAtMost(1),
					setvalidator.ConflictsWith(path.MatchRoot("deploy_latest_release_action"), path.MatchRoot("deploy_new_release_action")),
				},
			},
			"once_daily_schedule": resourceSchema.SetNestedBlock{
				Description: "The daily schedule for the trigger.",
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"start_time": resourceSchema.StringAttribute{
							Description: "The time of day to start the trigger.",
							Required:    true,
						},
						"days_of_week": resourceSchema.ListAttribute{
							Description: "The days of the week to run the trigger.",
							ElementType: types.StringType,
							Required:    true,
						},
					},
				},
				Validators: []validator.Set{setvalidator.SizeAtMost(1)},
			},
			"continuous_daily_schedule": resourceSchema.SetNestedBlock{
				Description: "The daily schedule for the trigger.",
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"interval": resourceSchema.StringAttribute{
							Description: "The interval in minutes to run the trigger.",
							Required:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive("OnceDaily", "OnceHourly", "OnceEveryMinute"),
							},
						},
						"hour_interval": resourceSchema.Int64Attribute{
							Description: "How often to run the trigger in hours. Only used when the interval is set to 'OnceHourly'.",
							Optional:    true,
							Computed:    true,
							Validators:  []validator.Int64{int64validator.AtLeast(0)},
						},
						"minute_interval": resourceSchema.Int64Attribute{
							Description: "How often to run the trigger in minutes. Only used when the interval is set to 'OnceEveryMinute'.",
							Optional:    true,
							Computed:    true,
							Validators:  []validator.Int64{int64validator.AtLeast(0)},
						},
						"run_after": resourceSchema.StringAttribute{
							Description: "The time of day to start the trigger.",
							Required:    true,
						},
						"run_until": resourceSchema.StringAttribute{
							Description: "The time of day to end the trigger.",
							Required:    true,
						},
						"days_of_week": resourceSchema.ListAttribute{
							Description: "The days of the week to run the trigger.",
							ElementType: types.StringType,
							Required:    true,
						},
					},
				},
				Validators: []validator.Set{setvalidator.SizeAtMost(1)},
				// hour_interval and minute_interval default to 0. See SingleSetElementInt64Defaults for why these are not
				// attribute defaults.
				PlanModifiers: []planmodifier.Set{
					planmodifiers.SingleSetElementInt64Defaults(map[string]int64{"hour_interval": 0, "minute_interval": 0}),
				},
			},
			"days_per_month_schedule": resourceSchema.SetNestedBlock{
				Description: "The daily schedule for the trigger.",
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"start_time": resourceSchema.StringAttribute{
							Description: "The time of day to start the trigger.",
							Required:    true,
						},
						"monthly_schedule_type": resourceSchema.StringAttribute{
							Description: "The type of monthly schedule to run the trigger",
							Required:    true,
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive("DateOfMonth", "DayOfMonth"),
							},
						},
						"date_of_month": resourceSchema.StringAttribute{
							Description: "Which date of the month to run the trigger. String number between 1 - 31 Incl. or L for the last day of the month.",
							Optional:    true,
						},
						"day_number_of_month": resourceSchema.StringAttribute{
							Description: "Which ordinal day of the week to run the trigger on. String number between 1 - 4 Incl. or L for the last occurrence of day_of_week for the month.",
							Optional:    true,
						},
						"day_of_week": resourceSchema.StringAttribute{
							// API defaults to Sunday which will cause this resource to have a diff if it is not set in state
							Description: "Which day of the week to run the trigger on. Required when monthly_schedule_type is set to 'DayOfMonth'.",
							Optional:    true,
							Computed:    true,
							Default:     stringdefault.StaticString("Sunday"),
							Validators: []validator.String{
								stringvalidator.OneOfCaseInsensitive("Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"),
							},
						},
					},
				},
				Validators: []validator.Set{setvalidator.SizeAtMost(1)},
			},
			"cron_expression_schedule": resourceSchema.SetNestedBlock{
				Description: "The cron expression schedule for the trigger.",
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"cron_expression": resourceSchema.StringAttribute{
							Description: "The cron expression for the schedule.",
							Required:    true,
						},
					},
				},
				Validators: []validator.Set{setvalidator.SizeAtMost(1)},
			},
		},
	}
}

func (p ProjectScheduledTriggerSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}

type ProjectScheduledTriggerResourceModel struct {
	Name                      types.String                               `tfsdk:"name"`
	Description               types.String                               `tfsdk:"description"`
	ProjectID                 types.String                               `tfsdk:"project_id"`
	SpaceID                   types.String                               `tfsdk:"space_id"`
	ChannelID                 types.String                               `tfsdk:"channel_id"`
	TenantIDs                 types.List                                 `tfsdk:"tenant_ids"`
	IsDisabled                types.Bool                                 `tfsdk:"is_disabled"`
	Timezone                  types.String                               `tfsdk:"timezone"`
	DeployLatestReleaseAction []ScheduledTriggerDeployLatestReleaseModel `tfsdk:"deploy_latest_release_action"`
	DeployNewReleaseAction    []ScheduledTriggerDeployNewReleaseModel    `tfsdk:"deploy_new_release_action"`
	RunRunbookAction          []ScheduledTriggerRunRunbookModel          `tfsdk:"run_runbook_action"`
	OnceDailySchedule         []ScheduledTriggerOnceDailyScheduleModel   `tfsdk:"once_daily_schedule"`
	ContinuousDailySchedule   []ScheduledTriggerContinuousDailyModel     `tfsdk:"continuous_daily_schedule"`
	DaysPerMonthSchedule      []ScheduledTriggerDaysPerMonthModel        `tfsdk:"days_per_month_schedule"`
	CronExpressionSchedule    []ScheduledTriggerCronExpressionModel      `tfsdk:"cron_expression_schedule"`

	ResourceModel
}

type ScheduledTriggerDeployLatestReleaseModel struct {
	SourceEnvironmentID      types.String `tfsdk:"source_environment_id"`
	DestinationEnvironmentID types.String `tfsdk:"destination_environment_id"`
	ShouldRedeploy           types.Bool   `tfsdk:"should_redeploy"`
}

type ScheduledTriggerDeployNewReleaseModel struct {
	DestinationEnvironmentID types.String `tfsdk:"destination_environment_id"`
	GitReference             types.String `tfsdk:"git_reference"`
}

type ScheduledTriggerRunRunbookModel struct {
	TargetEnvironmentIDs types.List   `tfsdk:"target_environment_ids"`
	RunbookID            types.String `tfsdk:"runbook_id"`
}

type ScheduledTriggerOnceDailyScheduleModel struct {
	StartTime  types.String `tfsdk:"start_time"`
	DaysOfWeek types.List   `tfsdk:"days_of_week"`
}

type ScheduledTriggerContinuousDailyModel struct {
	Interval       types.String `tfsdk:"interval"`
	HourInterval   types.Int64  `tfsdk:"hour_interval"`
	MinuteInterval types.Int64  `tfsdk:"minute_interval"`
	RunAfter       types.String `tfsdk:"run_after"`
	RunUntil       types.String `tfsdk:"run_until"`
	DaysOfWeek     types.List   `tfsdk:"days_of_week"`
}

type ScheduledTriggerDaysPerMonthModel struct {
	StartTime           types.String `tfsdk:"start_time"`
	MonthlyScheduleType types.String `tfsdk:"monthly_schedule_type"`
	DateOfMonth         types.String `tfsdk:"date_of_month"`
	DayNumberOfMonth    types.String `tfsdk:"day_number_of_month"`
	DayOfWeek           types.String `tfsdk:"day_of_week"`
}

type ScheduledTriggerCronExpressionModel struct {
	CronExpression types.String `tfsdk:"cron_expression"`
}

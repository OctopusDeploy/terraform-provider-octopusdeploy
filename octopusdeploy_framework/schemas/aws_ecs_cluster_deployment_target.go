package schemas

import (
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const AwsEcsClusterDeploymentTargetCommunicationStyle = "AwsEcsCluster"

type AwsEcsClusterDeploymentTargetSchema struct{}

var _ EntitySchema = AwsEcsClusterDeploymentTargetSchema{}

type AwsEcsClusterDeploymentTargetModel struct {
	AccountID                        types.String `tfsdk:"account_id"`
	AssumeRole                       types.Bool   `tfsdk:"assume_role"`
	AssumeRoleExternalID             types.String `tfsdk:"assume_role_external_id"`
	AssumeRoleSessionDurationSeconds types.Int64  `tfsdk:"assume_role_session_duration_seconds"`
	AssumedRoleArn                   types.String `tfsdk:"assumed_role_arn"`
	AssumedRoleSession               types.String `tfsdk:"assumed_role_session"`
	ClusterName                      types.String `tfsdk:"cluster_name"`
	DefaultWorkerPoolID              types.String `tfsdk:"default_worker_pool_id"`
	Region                           types.String `tfsdk:"region"`
	UseInstanceRole                  types.Bool   `tfsdk:"use_instance_role"`

	DeploymentTargetModel
}

type AwsEcsClusterDeploymentTargetsDataSourceModel struct {
	AwsEcsClusterDeploymentTargets types.List `tfsdk:"aws_ecs_cluster_deployment_targets"`

	DeploymentTargetsQueryModel
}

func (s AwsEcsClusterDeploymentTargetSchema) GetResourceSchema() resourceSchema.Schema {
	attributes := GetDeploymentTargetResourceAttributes()
	attributes["account_id"] = resourceSchema.StringAttribute{
		Description: "The ID of the AWS account (access key or OpenID Connect) used to connect to the cluster. Only used, and then required, when `use_instance_role` is false.",
		Optional:    true,
	}
	attributes["assume_role"] = resourceSchema.BoolAttribute{
		Description: "Whether to assume an IAM role, set in `assumed_role_arn`, after authenticating.",
		Optional:    true,
		Computed:    true,
		Default:     booldefault.StaticBool(false),
	}
	attributes["assume_role_external_id"] = resourceSchema.StringAttribute{
		Description: "The external ID to pass when assuming the role.",
		Optional:    true,
	}
	attributes["assume_role_session_duration_seconds"] = resourceSchema.Int64Attribute{
		Description: "How long the assumed role session lasts, in seconds.",
		Optional:    true,
		Validators:  []validator.Int64{int64validator.AtLeast(1)},
	}
	attributes["assumed_role_arn"] = resourceSchema.StringAttribute{
		Description: "The ARN of the IAM role to assume. Required when `assume_role` is true.",
		Optional:    true,
	}
	attributes["assumed_role_session"] = resourceSchema.StringAttribute{
		Description: "The session name to use when assuming the role.",
		Optional:    true,
	}
	attributes["cluster_name"] = resourceSchema.StringAttribute{
		Description: "The name of the ECS cluster.",
		Required:    true,
	}
	attributes["default_worker_pool_id"] = resourceSchema.StringAttribute{
		Description: "The ID of the worker pool that runs steps against this target. Leave unset to use the space's default worker pool.",
		Optional:    true,
	}
	attributes["region"] = resourceSchema.StringAttribute{
		Description: "The AWS region of the cluster, such as `us-east-1`.",
		Required:    true,
	}
	attributes["use_instance_role"] = resourceSchema.BoolAttribute{
		Description: "Whether to authenticate with the credentials of the worker running the step (its EC2 instance role). Defaults to true, as in Octopus Server. Set it to false to authenticate with `account_id`.",
		Optional:    true,
		Computed:    true,
		Default:     booldefault.StaticBool(true),
	}

	return resourceSchema.Schema{
		Description: "This resource manages AWS ECS cluster deployment targets in Octopus Deploy.",
		Attributes:  attributes,
	}
}

func (s AwsEcsClusterDeploymentTargetSchema) GetDatasourceSchema() datasourceSchema.Schema {
	attributes := GetDeploymentTargetsQueryDatasourceAttributes()
	attributes["aws_ecs_cluster_deployment_targets"] = GetDeploymentTargetsResultDatasourceAttribute(
		"A list of AWS ECS cluster deployment targets that match the filter(s).",
		GetAwsEcsClusterDeploymentTargetElementAttributeTypes(),
	)

	return datasourceSchema.Schema{
		Description: "Provides information about existing AWS ECS cluster deployment targets.",
		Attributes:  attributes,
	}
}

func ExpandAwsEcsClusterDeploymentTarget(model AwsEcsClusterDeploymentTargetModel) *machines.DeploymentTarget {
	endpoint := machines.NewAwsEcsClusterEndpoint(model.ClusterName.ValueString(), model.Region.ValueString())
	endpoint.AccountID = model.AccountID.ValueString()
	endpoint.AssumeRole = model.AssumeRole.ValueBool()
	endpoint.AssumeRoleExternalID = model.AssumeRoleExternalID.ValueString()
	endpoint.AssumeRoleSessionDurationSeconds = int(model.AssumeRoleSessionDurationSeconds.ValueInt64())
	endpoint.AssumedRoleARN = model.AssumedRoleArn.ValueString()
	endpoint.AssumedRoleSession = model.AssumedRoleSession.ValueString()
	endpoint.DefaultWorkerPoolID = model.DefaultWorkerPoolID.ValueString()
	endpoint.UseInstanceRole = model.UseInstanceRole.ValueBool()

	return ExpandDeploymentTarget(model.DeploymentTargetModel, endpoint)
}

// awsEcsClusterEndpoint returns the ECS endpoint of a deployment target, or an error for a target of another type,
// such as an import of the wrong ID.
func awsEcsClusterEndpoint(deploymentTarget *machines.DeploymentTarget) (*machines.AwsEcsClusterEndpoint, diag.Diagnostics) {
	var diags diag.Diagnostics
	endpoint, ok := deploymentTarget.Endpoint.(*machines.AwsEcsClusterEndpoint)
	if !ok || endpoint == nil {
		style := ""
		if deploymentTarget.Endpoint != nil {
			style = deploymentTarget.Endpoint.GetCommunicationStyle()
		}
		diags.AddError("unable to load AWS ECS cluster deployment target",
			fmt.Sprintf("deployment target %s is a %s target, not an AWS ECS cluster (%s) target", deploymentTarget.GetID(), style, AwsEcsClusterDeploymentTargetCommunicationStyle))
		return nil, diags
	}
	return endpoint, diags
}

// FlattenAwsEcsClusterDeploymentTarget writes an API ECS cluster target into the model, which holds the plan (refresh
// false) or the prior state (refresh true). See FlattenDeploymentTarget. Empty optional values are null.
func FlattenAwsEcsClusterDeploymentTarget(model *AwsEcsClusterDeploymentTargetModel, deploymentTarget *machines.DeploymentTarget, refresh bool) diag.Diagnostics {
	endpoint, diags := awsEcsClusterEndpoint(deploymentTarget)
	if diags.HasError() {
		return diags
	}

	FlattenDeploymentTarget(&model.DeploymentTargetModel, deploymentTarget, refresh)
	model.AccountID = ValueAfterApply(refresh, model.AccountID, util.StringOrNull(endpoint.AccountID))
	model.AssumeRole = ValueAfterApply(refresh, model.AssumeRole, types.BoolValue(endpoint.AssumeRole))
	model.AssumeRoleExternalID = ValueAfterApply(refresh, model.AssumeRoleExternalID, util.StringOrNull(endpoint.AssumeRoleExternalID))
	model.AssumeRoleSessionDurationSeconds = ValueAfterApply(refresh, model.AssumeRoleSessionDurationSeconds, util.MapOptionalIntValue(endpoint.AssumeRoleSessionDurationSeconds))
	model.AssumedRoleArn = ValueAfterApply(refresh, model.AssumedRoleArn, util.StringOrNull(endpoint.AssumedRoleARN))
	model.AssumedRoleSession = ValueAfterApply(refresh, model.AssumedRoleSession, util.StringOrNull(endpoint.AssumedRoleSession))
	model.ClusterName = ValueAfterApply(refresh, model.ClusterName, types.StringValue(endpoint.ClusterName))
	model.DefaultWorkerPoolID = ValueAfterApply(refresh, model.DefaultWorkerPoolID, util.StringOrNull(endpoint.DefaultWorkerPoolID))
	model.Region = ValueAfterApply(refresh, model.Region, types.StringValue(endpoint.Region))
	model.UseInstanceRole = ValueAfterApply(refresh, model.UseInstanceRole, types.BoolValue(endpoint.UseInstanceRole))
	return diags
}

func GetAwsEcsClusterDeploymentTargetElementAttributeTypes() map[string]attr.Type {
	return mergeAttributeTypes(GetDeploymentTargetElementAttributeTypes(), map[string]attr.Type{
		"account_id":                           types.StringType,
		"assume_role":                          types.BoolType,
		"assume_role_external_id":              types.StringType,
		"assume_role_session_duration_seconds": types.Int64Type,
		"assumed_role_arn":                     types.StringType,
		"assumed_role_session":                 types.StringType,
		"cluster_name":                         types.StringType,
		"default_worker_pool_id":               types.StringType,
		"region":                               types.StringType,
		"use_instance_role":                    types.BoolType,
	})
}

func FlattenAwsEcsClusterDeploymentTargetElement(deploymentTarget *machines.DeploymentTarget) (types.Object, diag.Diagnostics) {
	endpoint, diags := awsEcsClusterEndpoint(deploymentTarget)
	if diags.HasError() {
		return types.ObjectNull(GetAwsEcsClusterDeploymentTargetElementAttributeTypes()), diags
	}

	object, objectDiags := NewDeploymentTargetElement(
		GetAwsEcsClusterDeploymentTargetElementAttributeTypes(),
		FlattenDeploymentTargetElement(deploymentTarget),
		map[string]attr.Value{
			"account_id":                           util.StringOrNull(endpoint.AccountID),
			"assume_role":                          types.BoolValue(endpoint.AssumeRole),
			"assume_role_external_id":              util.StringOrNull(endpoint.AssumeRoleExternalID),
			"assume_role_session_duration_seconds": util.MapOptionalIntValue(endpoint.AssumeRoleSessionDurationSeconds),
			"assumed_role_arn":                     util.StringOrNull(endpoint.AssumedRoleARN),
			"assumed_role_session":                 util.StringOrNull(endpoint.AssumedRoleSession),
			"cluster_name":                         types.StringValue(endpoint.ClusterName),
			"default_worker_pool_id":               util.StringOrNull(endpoint.DefaultWorkerPoolID),
			"region":                               types.StringValue(endpoint.Region),
			"use_instance_role":                    types.BoolValue(endpoint.UseInstanceRole),
		},
	)
	diags.Append(objectDiags...)
	return object, diags
}

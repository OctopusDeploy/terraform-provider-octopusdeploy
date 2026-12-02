package schemas

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const SSHConnectionDeploymentTargetCommunicationStyle = "Ssh"

type SSHConnectionDeploymentTargetSchema struct{}

var _ EntitySchema = SSHConnectionDeploymentTargetSchema{}

type SSHConnectionDeploymentTargetModel struct {
	AccountID          types.String `tfsdk:"account_id"`
	DotNetCorePlatform types.String `tfsdk:"dot_net_core_platform"`
	Endpoint           types.List   `tfsdk:"endpoint"`
	Fingerprint        types.String `tfsdk:"fingerprint"`
	Host               types.String `tfsdk:"host"`
	Port               types.Int64  `tfsdk:"port"`
	ProxyID            types.String `tfsdk:"proxy_id"`

	DeploymentTargetModel
}

// HasSdkFilledBlocks reports whether the blocks hold values the SDK filled in, even in state marked as written by the
// Framework: a refresh with the SDK after a rollback keeps the mark.
func (m *SSHConnectionDeploymentTargetModel) HasSdkFilledBlocks() bool {
	return IsSdkFilledEndpoint(m.Endpoint)
}

// DropSdkBlocks empties the blocks the SDK filled in from the API, for state written by the SDK.
func (m *SSHConnectionDeploymentTargetModel) DropSdkBlocks() {
	m.Endpoint = DropSdkEndpoint()
}

type SSHConnectionDeploymentTargetsDataSourceModel struct {
	SSHConnectionDeploymentTargets types.List `tfsdk:"ssh_connection_deployment_targets"`

	DeploymentTargetsQueryModel
}

func (s SSHConnectionDeploymentTargetSchema) GetResourceSchema() resourceSchema.Schema {
	attributes := GetDeploymentTargetResourceAttributes()
	attributes["account_id"] = resourceSchema.StringAttribute{Required: true}
	attributes["dot_net_core_platform"] = optionalZeroString()
	attributes["fingerprint"] = resourceSchema.StringAttribute{Required: true}
	attributes["host"] = resourceSchema.StringAttribute{Required: true}
	// The SDK attribute was Optional with a default of 22. A Framework default needs the attribute to be Computed too.
	attributes["port"] = resourceSchema.Int64Attribute{
		Computed: true,
		Default:  int64default.StaticInt64(22),
		Optional: true,
	}
	attributes["proxy_id"] = optionalZeroString()

	return resourceSchema.Schema{
		Description: "This resource manages SSH connection deployment targets in Octopus Deploy.",
		Attributes:  attributes,
		Blocks: map[string]resourceSchema.Block{
			"endpoint": GetDeploymentTargetEndpointResourceBlock(),
		},
	}
}

func (s SSHConnectionDeploymentTargetSchema) GetDatasourceSchema() datasourceSchema.Schema {
	attributes := GetDeploymentTargetsQueryDatasourceAttributes()
	attributes["ssh_connection_deployment_targets"] = GetDeploymentTargetsResultDatasourceAttribute(
		"A list of SSH connection deployment targets that match the filter(s).",
		GetSSHConnectionDeploymentTargetElementAttributeTypes(),
	)

	return datasourceSchema.Schema{
		Description: "Provides information about existing SSH connection deployment targets.",
		Attributes:  attributes,
	}
}

func ExpandSSHConnectionDeploymentTarget(model SSHConnectionDeploymentTargetModel) *machines.DeploymentTarget {
	endpoint := machines.NewSSHEndpoint(model.Host.ValueString(), int(model.Port.ValueInt64()), model.Fingerprint.ValueString())
	endpoint.AccountID = model.AccountID.ValueString()
	endpoint.DotNetCorePlatform = model.DotNetCorePlatform.ValueString()
	endpoint.ProxyID = model.ProxyID.ValueString()

	return ExpandDeploymentTarget(model.DeploymentTargetModel, endpoint)
}

// FlattenSSHConnectionDeploymentTarget writes an API SSH target into the model, which holds the plan (refresh false)
// or the prior state (refresh true). See FlattenDeploymentTarget.
func FlattenSSHConnectionDeploymentTarget(ctx context.Context, model *SSHConnectionDeploymentTargetModel, deploymentTarget *machines.DeploymentTarget, refresh bool) diag.Diagnostics {
	var diags diag.Diagnostics
	endpoint, err := machines.ToEndpointResource(deploymentTarget.Endpoint)
	if err != nil {
		diags.AddError("unable to read the SSH connection deployment target endpoint", err.Error())
		return diags
	}

	FlattenDeploymentTarget(&model.DeploymentTargetModel, deploymentTarget, refresh)
	model.AccountID = ValueAfterApply(refresh, model.AccountID, types.StringValue(endpoint.AccountID))
	model.DotNetCorePlatform = ValueAfterApply(refresh, model.DotNetCorePlatform, types.StringValue(endpoint.DotNetCorePlatform))
	model.Endpoint = KeepConfiguredEndpoint(ctx, model.Endpoint)
	model.Fingerprint = ValueAfterApply(refresh, model.Fingerprint, types.StringValue(endpoint.Fingerprint))
	model.Host = ValueAfterApply(refresh, model.Host, types.StringValue(endpoint.Host))
	model.Port = ValueAfterApply(refresh, model.Port, types.Int64Value(int64(endpoint.Port)))
	model.ProxyID = ValueAfterApply(refresh, model.ProxyID, types.StringValue(endpoint.ProxyID))
	return diags
}

func GetSSHConnectionDeploymentTargetElementAttributeTypes() map[string]attr.Type {
	return mergeAttributeTypes(GetDeploymentTargetElementAttributeTypes(), map[string]attr.Type{
		"account_id":            types.StringType,
		"dot_net_core_platform": types.StringType,
		"endpoint":              GetDeploymentTargetEndpointListType(),
		"fingerprint":           types.StringType,
		"host":                  types.StringType,
		"port":                  types.Int64Type,
		"proxy_id":              types.StringType,
	})
}

func FlattenSSHConnectionDeploymentTargetElement(deploymentTarget *machines.DeploymentTarget) (types.Object, diag.Diagnostics) {
	endpointList, diags := FlattenDeploymentTargetEndpointElement(deploymentTarget.Endpoint)
	endpoint, err := machines.ToEndpointResource(deploymentTarget.Endpoint)
	if err != nil {
		diags.AddError("unable to read the SSH connection deployment target endpoint", err.Error())
	}
	if diags.HasError() {
		return types.ObjectNull(GetSSHConnectionDeploymentTargetElementAttributeTypes()), diags
	}

	object, objectDiags := NewDeploymentTargetElement(
		GetSSHConnectionDeploymentTargetElementAttributeTypes(),
		FlattenDeploymentTargetElement(deploymentTarget),
		map[string]attr.Value{
			"account_id":            types.StringValue(endpoint.AccountID),
			"dot_net_core_platform": types.StringValue(endpoint.DotNetCorePlatform),
			"endpoint":              endpointList,
			"fingerprint":           types.StringValue(endpoint.Fingerprint),
			"host":                  types.StringValue(endpoint.Host),
			"port":                  types.Int64Value(int64(endpoint.Port)),
			"proxy_id":              types.StringValue(endpoint.ProxyID),
		},
	)
	diags.Append(objectDiags...)
	return object, diags
}

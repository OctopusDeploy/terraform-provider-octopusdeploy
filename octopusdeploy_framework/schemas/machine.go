package schemas

import (
	"strconv"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// MachineSchema is the schema of the deprecated octopusdeploy_machine data source, which looks a deployment target up
// by name.
type MachineSchema struct{}

type MachineDataSourceModel struct {
	ID                                          types.String `tfsdk:"id"`
	Name                                        types.String `tfsdk:"name"`
	EndpointCommunicationStyle                  types.String `tfsdk:"endpoint_communicationstyle"`
	EndpointID                                  types.String `tfsdk:"endpoint_id"`
	EndpointProxyID                             types.String `tfsdk:"endpoint_proxyid"`
	EndpointThumbprint                          types.String `tfsdk:"endpoint_thumbprint"`
	EndpointURI                                 types.String `tfsdk:"endpoint_uri"`
	EndpointTentacleVersionDetailsUpgradeLocked types.String `tfsdk:"endpoint_tentacleversiondetails_upgradelocked"`
	EndpointTentacleVersionDetailsUpgradeReq    types.String `tfsdk:"endpoint_tentacleversiondetails_upgraderequired"`
	EndpointTentacleVersionDetailsUpgradeSugg   types.String `tfsdk:"endpoint_tentacleversiondetails_upgradesuggested"`
	EndpointTentacleVersionDetailsVersion       types.String `tfsdk:"endpoint_tentacleversiondetails_version"`
	Environments                                types.List   `tfsdk:"environments"`
	HasLatestCalamari                           types.Bool   `tfsdk:"haslatestcalamari"`
	IsDisabled                                  types.Bool   `tfsdk:"isdisabled"`
	IsInProcess                                 types.Bool   `tfsdk:"isinprocess"`
	MachinePolicy                               types.String `tfsdk:"machinepolicy"`
	Roles                                       types.List   `tfsdk:"roles"`
	Status                                      types.String `tfsdk:"status"`
	StatusSummary                               types.String `tfsdk:"statussummary"`
	TenantedDeploymentParticipation             types.String `tfsdk:"tenanteddeploymentparticipation"`
	TenantIDs                                   types.List   `tfsdk:"tenantids"`
	TenantTags                                  types.List   `tfsdk:"tenanttags"`
}

func (s MachineSchema) GetDatasourceSchema() datasourceSchema.Schema {
	computedString := func() datasourceSchema.StringAttribute { return datasourceSchema.StringAttribute{Computed: true} }
	computedBool := func() datasourceSchema.BoolAttribute { return datasourceSchema.BoolAttribute{Computed: true} }
	computedStringList := func() datasourceSchema.ListAttribute {
		return datasourceSchema.ListAttribute{Computed: true, ElementType: types.StringType}
	}

	return datasourceSchema.Schema{
		DeprecationMessage: "use a machine-specific data resource instead",
		Attributes: map[string]datasourceSchema.Attribute{
			"id": datasourceSchema.StringAttribute{
				Computed:    true,
				Description: "The ID of this resource.",
			},
			"name":                        datasourceSchema.StringAttribute{Required: true},
			"endpoint_communicationstyle": computedString(),
			"endpoint_id":                 computedString(),
			"endpoint_proxyid":            computedString(),
			"endpoint_thumbprint":         computedString(),
			"endpoint_uri":                computedString(),
			"endpoint_tentacleversiondetails_upgradelocked":    computedString(),
			"endpoint_tentacleversiondetails_upgraderequired":  computedString(),
			"endpoint_tentacleversiondetails_upgradesuggested": computedString(),
			"endpoint_tentacleversiondetails_version":          computedString(),
			"environments":                    computedStringList(),
			"haslatestcalamari":               computedBool(),
			"isdisabled":                      computedBool(),
			"isinprocess":                     computedBool(),
			"machinepolicy":                   computedString(),
			"roles":                           computedStringList(),
			"status":                          computedString(),
			"statussummary":                   computedString(),
			"tenanteddeploymentparticipation": computedString(),
			"tenantids":                       computedStringList(),
			"tenanttags":                      computedStringList(),
		},
	}
}

// NewMachineDataSourceModel returns the result for a name that matches no machine, which FlattenMachine fills in when
// one does: the name, with every other value null.
func NewMachineDataSourceModel(name types.String) MachineDataSourceModel {
	return MachineDataSourceModel{
		ID:                         types.StringNull(),
		Name:                       name,
		EndpointCommunicationStyle: types.StringNull(),
		EndpointID:                 types.StringNull(),
		EndpointProxyID:            types.StringNull(),
		EndpointThumbprint:         types.StringNull(),
		EndpointURI:                types.StringNull(),
		EndpointTentacleVersionDetailsUpgradeLocked: types.StringNull(),
		EndpointTentacleVersionDetailsUpgradeReq:    types.StringNull(),
		EndpointTentacleVersionDetailsUpgradeSugg:   types.StringNull(),
		EndpointTentacleVersionDetailsVersion:       types.StringNull(),
		Environments:                                types.ListNull(types.StringType),
		HasLatestCalamari:                           types.BoolNull(),
		IsDisabled:                                  types.BoolNull(),
		IsInProcess:                                 types.BoolNull(),
		MachinePolicy:                               types.StringNull(),
		Roles:                                       types.ListNull(types.StringType),
		Status:                                      types.StringNull(),
		StatusSummary:                               types.StringNull(),
		TenantedDeploymentParticipation:             types.StringNull(),
		TenantIDs:                                   types.ListNull(types.StringType),
		TenantTags:                                  types.ListNull(types.StringType),
	}
}

// FlattenMachine writes a found machine into the model. Tentacle version details are only set for endpoints that
// have them, and endpoint_uri only for endpoints with a URI; they stay null otherwise.
func FlattenMachine(model *MachineDataSourceModel, machine *machines.DeploymentTarget) diag.Diagnostics {
	var diags diag.Diagnostics
	endpoint, err := machines.ToEndpointResource(machine.Endpoint)
	if err != nil {
		diags.AddError("unable to read the machine endpoint", err.Error())
		return diags
	}

	model.ID = types.StringValue(machine.GetID())
	model.EndpointCommunicationStyle = types.StringValue(machine.Endpoint.GetCommunicationStyle())
	model.EndpointID = types.StringValue(endpoint.GetID())
	model.EndpointProxyID = types.StringValue(endpoint.ProxyID)
	if details := endpoint.TentacleVersionDetails; details != nil {
		model.EndpointTentacleVersionDetailsUpgradeLocked = types.StringValue(strconv.FormatBool(details.UpgradeLocked))
		model.EndpointTentacleVersionDetailsUpgradeReq = types.StringValue(strconv.FormatBool(details.UpgradeRequired))
		model.EndpointTentacleVersionDetailsUpgradeSugg = types.StringValue(strconv.FormatBool(details.UpgradeSuggested))
		model.EndpointTentacleVersionDetailsVersion = types.StringValue(details.Version)
	}
	model.EndpointThumbprint = types.StringValue(endpoint.Thumbprint)
	if endpoint.URI != nil {
		model.EndpointURI = types.StringValue(endpoint.URI.String())
	}
	model.Environments = util.FlattenStringList(machine.EnvironmentIDs)
	model.HasLatestCalamari = types.BoolValue(machine.HasLatestCalamari)
	model.IsDisabled = types.BoolValue(machine.IsDisabled)
	model.IsInProcess = types.BoolValue(machine.IsInProcess)
	model.MachinePolicy = types.StringValue(machine.MachinePolicyID)
	model.Roles = util.FlattenStringList(machine.Roles)
	model.Status = types.StringValue(machine.Status)
	model.StatusSummary = types.StringValue(machine.StatusSummary)
	model.TenantedDeploymentParticipation = types.StringValue(string(machine.TenantedDeploymentMode))
	model.TenantIDs = util.FlattenStringList(machine.TenantIDs)
	model.TenantTags = util.FlattenStringList(machine.TenantTags)
	return diags
}

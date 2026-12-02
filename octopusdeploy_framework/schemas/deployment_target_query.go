package schemas

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The filters shared by the deployment target data sources (getDeploymentTargetDataSchema in the SDK). A target type
// data source embeds DeploymentTargetsQueryModel in its model, adds its result list, and queries with ToMachinesQuery
// and its communication style.

// DeploymentTargetsQueryModel holds the filters every deployment target data source has, plus its id.
type DeploymentTargetsQueryModel struct {
	ID             types.String `tfsdk:"id"`
	DeploymentID   types.String `tfsdk:"deployment_id"`
	Environments   types.List   `tfsdk:"environments"`
	HealthStatuses types.List   `tfsdk:"health_statuses"`
	IDs            types.List   `tfsdk:"ids"`
	IsDisabled     types.Bool   `tfsdk:"is_disabled"`
	Name           types.String `tfsdk:"name"`
	PartialName    types.String `tfsdk:"partial_name"`
	Roles          types.List   `tfsdk:"roles"`
	ShellNames     types.List   `tfsdk:"shell_names"`
	Skip           types.Int64  `tfsdk:"skip"`
	SpaceID        types.String `tfsdk:"space_id"`
	Take           types.Int64  `tfsdk:"take"`
	Tenants        types.List   `tfsdk:"tenants"`
	TenantTags     types.List   `tfsdk:"tenant_tags"`
	Thumbprint     types.String `tfsdk:"thumbprint"`
}

// ToMachinesQuery returns the API query for the filters, limited to the given communication styles.
func (m DeploymentTargetsQueryModel) ToMachinesQuery(communicationStyles []string) machines.MachinesQuery {
	return machines.MachinesQuery{
		CommunicationStyles: communicationStyles,
		DeploymentID:        m.DeploymentID.ValueString(),
		EnvironmentIDs:      util.ExpandStringList(m.Environments),
		HealthStatuses:      util.ExpandStringList(m.HealthStatuses),
		IDs:                 util.ExpandStringList(m.IDs),
		IsDisabled:          m.IsDisabled.ValueBool(),
		Name:                m.Name.ValueString(),
		PartialName:         m.PartialName.ValueString(),
		Roles:               util.ExpandStringList(m.Roles),
		ShellNames:          util.ExpandStringList(m.ShellNames),
		Skip:                int(m.Skip.ValueInt64()),
		Take:                int(m.Take.ValueInt64()),
		TenantIDs:           util.ExpandStringList(m.Tenants),
		TenantTags:          util.ExpandStringList(m.TenantTags),
		Thumbprint:          m.Thumbprint.ValueString(),
	}
}

// GetDeploymentTargetsQueryDatasourceAttributes returns the filter attributes every deployment target data source
// has, and the auto-generated id the target type data sources use. Callers add their result list attribute.
func GetDeploymentTargetsQueryDatasourceAttributes() map[string]datasourceSchema.Attribute {
	stringList := func(description string) datasourceSchema.ListAttribute {
		return datasourceSchema.ListAttribute{Description: description, ElementType: types.StringType, Optional: true}
	}

	return map[string]datasourceSchema.Attribute{
		"deployment_id": datasourceSchema.StringAttribute{
			Description: "A filter to search by deployment ID.",
			Optional:    true,
		},
		"environments": stringList("A filter to search by a list of environment IDs."),
		"health_statuses": datasourceSchema.ListAttribute{
			Description: "A filter to search by a list of health statuses of resources. Valid health statuses are `HasWarnings`, `Healthy`, `Unavailable`, `Unhealthy`, or `Unknown`.",
			ElementType: types.StringType,
			Optional:    true,
			Validators: []validator.List{
				listvalidator.ValueStringsAre(stringvalidator.OneOf("HasWarnings", "Healthy", "Unavailable", "Unhealthy", "Unknown")),
			},
		},
		"id": datasourceSchema.StringAttribute{
			Computed:    true,
			Description: "An auto-generated identifier that includes the timestamp when this data source was last modified.",
		},
		"ids": stringList("A filter to search by a list of IDs."),
		"is_disabled": datasourceSchema.BoolAttribute{
			Description: "A filter to search by the disabled status of a resource.",
			Optional:    true,
		},
		"name": datasourceSchema.StringAttribute{
			Description: "A filter to search by name.",
			Optional:    true,
		},
		"partial_name": datasourceSchema.StringAttribute{
			Description: "A filter to search by the partial match of a name.",
			Optional:    true,
		},
		"roles":       stringList("A filter to search by a list of role IDs."),
		"shell_names": stringList("A list of shell names to match in the query and/or search"),
		"skip": datasourceSchema.Int64Attribute{
			Description: "A filter to specify the number of items to skip in the response.",
			Optional:    true,
		},
		"space_id": datasourceSchema.StringAttribute{
			Computed:    true,
			Description: "The space ID associated with this resource.",
			Optional:    true,
		},
		"take": datasourceSchema.Int64Attribute{
			Description: "A filter to specify the number of items to take (or return) in the response.",
			Optional:    true,
		},
		"tenants":     stringList("A filter to search by a list of tenant IDs."),
		"tenant_tags": stringList("A filter to search by a list of tenant tags."),
		"thumbprint": datasourceSchema.StringAttribute{
			Description: "The thumbprint of the deployment target to match in the query and/or search",
			Optional:    true,
		},
	}
}

// GetDeploymentTargetsResultDatasourceAttribute returns a data source's computed result list.
func GetDeploymentTargetsResultDatasourceAttribute(description string, elementAttributeTypes map[string]attr.Type) datasourceSchema.ListAttribute {
	return datasourceSchema.ListAttribute{
		Computed:    true,
		Description: description,
		ElementType: types.ObjectType{AttrTypes: elementAttributeTypes},
	}
}

// GetQueryCommunicationStylesDatasourceSchema returns the communication_styles filter of octopusdeploy_deployment_targets.
func GetQueryCommunicationStylesDatasourceSchema() datasourceSchema.ListAttribute {
	return datasourceSchema.ListAttribute{
		Description: "A filter to search by a list of communication styles. Valid communication styles are `AzureCloudService`, `AzureServiceFabricCluster`, `AzureWebApp`, `Ftp`, `Kubernetes`, `None`, `OfflineDrop`, `Ssh`, `TentacleActive`, or `TentaclePassive`.",
		ElementType: types.StringType,
		Optional:    true,
		Validators: []validator.List{
			listvalidator.ValueStringsAre(stringvalidator.OneOf(
				"AzureCloudService",
				"AzureServiceFabricCluster",
				"AzureWebApp",
				"Ftp",
				"Kubernetes",
				"None",
				"OfflineDrop",
				"Ssh",
				"TentacleActive",
				"TentaclePassive",
			)),
		},
	}
}

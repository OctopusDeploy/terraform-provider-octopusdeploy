package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type GcpAccountSchema struct{}

var _ EntitySchema = GcpAccountSchema{}

type GcpAccountResourceModel struct {
	Description                     types.String `tfsdk:"description"`
	Environments                    types.List   `tfsdk:"environments"`
	JsonKey                         types.String `tfsdk:"json_key"`
	Name                            types.String `tfsdk:"name"`
	SpaceID                         types.String `tfsdk:"space_id"`
	TenantedDeploymentParticipation types.String `tfsdk:"tenanted_deployment_participation"`
	Tenants                         types.List   `tfsdk:"tenants"`
	TenantTags                      types.List   `tfsdk:"tenant_tags"`

	ResourceModel
}

func (g GcpAccountSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "This resource manages GCP accounts in Octopus Deploy.",
		Attributes: map[string]resourceSchema.Attribute{
			"description":  getAccountDescriptionResourceSchema("A user-friendly description of this GCP account."),
			"environments": getAccountEnvironmentsResourceSchema(),
			"id":           getAccountImplicitIdResourceSchema(),
			"json_key": resourceSchema.StringAttribute{
				Description: "The JSON key associated with this GCP account.",
				Required:    true,
				Sensitive:   true,
			},
			"name": resourceSchema.StringAttribute{
				Description: "The name of this GCP account.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 200),
				},
			},
			"space_id":                          getAccountSpaceIdResourceSchema(),
			"tenanted_deployment_participation": getAccountTenantedDeploymentParticipationResourceSchema(),
			"tenants":                           getAccountTenantsResourceSchema(),
			"tenant_tags":                       getAccountTenantTagsResourceSchema(),
		},
	}
}

func (g GcpAccountSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}

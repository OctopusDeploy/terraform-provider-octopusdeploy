package schemas

import (
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type TokenAccountSchema struct{}

var _ EntitySchema = TokenAccountSchema{}

type TokenAccountResourceModel struct {
	Description                     types.String `tfsdk:"description"`
	Environments                    types.List   `tfsdk:"environments"`
	Name                            types.String `tfsdk:"name"`
	SpaceID                         types.String `tfsdk:"space_id"`
	TenantedDeploymentParticipation types.String `tfsdk:"tenanted_deployment_participation"`
	Tenants                         types.List   `tfsdk:"tenants"`
	TenantTags                      types.List   `tfsdk:"tenant_tags"`
	Token                           types.String `tfsdk:"token"`

	ResourceModel
}

func (t TokenAccountSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Attributes: map[string]resourceSchema.Attribute{
			"description":                       getAccountDescriptionResourceSchema("The description of this token account."),
			"environments":                      getAccountEnvironmentsResourceSchema(),
			"id":                                GetIdResourceSchema(),
			"name":                              GetNameResourceSchema(true),
			"space_id":                          getAccountSpaceIdResourceSchema(),
			"tenanted_deployment_participation": getAccountTenantedDeploymentParticipationResourceSchema(),
			"tenants":                           getAccountTenantsResourceSchema(),
			"tenant_tags":                       getAccountTenantTagsResourceSchema(),
			"token":                             getAccountRequiredSensitiveResourceSchema("The token of this resource."),
		},
	}
}

func (t TokenAccountSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}

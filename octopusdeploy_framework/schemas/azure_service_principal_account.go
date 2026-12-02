package schemas

import (
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type AzureServicePrincipalAccountSchema struct{}

var _ EntitySchema = AzureServicePrincipalAccountSchema{}

type AzureServicePrincipalAccountResourceModel struct {
	ApplicationID                   types.String `tfsdk:"application_id"`
	AuthenticationEndpoint          types.String `tfsdk:"authentication_endpoint"`
	AzureEnvironment                types.String `tfsdk:"azure_environment"`
	Description                     types.String `tfsdk:"description"`
	Environments                    types.List   `tfsdk:"environments"`
	Name                            types.String `tfsdk:"name"`
	Password                        types.String `tfsdk:"password"`
	ResourceManagerEndpoint         types.String `tfsdk:"resource_manager_endpoint"`
	SpaceID                         types.String `tfsdk:"space_id"`
	SubscriptionID                  types.String `tfsdk:"subscription_id"`
	TenantedDeploymentParticipation types.String `tfsdk:"tenanted_deployment_participation"`
	Tenants                         types.List   `tfsdk:"tenants"`
	TenantID                        types.String `tfsdk:"tenant_id"`
	TenantTags                      types.List   `tfsdk:"tenant_tags"`

	ResourceModel
}

func (a AzureServicePrincipalAccountSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "This resource manages Azure service principal accounts in Octopus Deploy.",
		Attributes: map[string]resourceSchema.Attribute{
			"application_id":                    getAccountApplicationIdResourceSchema(),
			"authentication_endpoint":           getAccountAuthenticationEndpointResourceSchema(),
			"azure_environment":                 getAccountAzureEnvironmentResourceSchema(),
			"description":                       getAccountDescriptionResourceSchema("The description of this Azure service principal account."),
			"environments":                      getAccountEnvironmentsResourceSchema(),
			"id":                                GetIdResourceSchema(),
			"name":                              GetNameResourceSchema(true),
			"password":                          getAccountRequiredSensitiveResourceSchema("The password associated with this resource."),
			"resource_manager_endpoint":         getAccountResourceManagerEndpointResourceSchema(),
			"space_id":                          getAccountSpaceIdResourceSchema(),
			"subscription_id":                   getAccountSubscriptionIdResourceSchema(),
			"tenanted_deployment_participation": getAccountTenantedDeploymentParticipationResourceSchema(),
			"tenants":                           getAccountTenantsResourceSchema(),
			"tenant_id":                         getAccountTenantIdResourceSchema(),
			"tenant_tags":                       getAccountTenantTagsResourceSchema(),
		},
	}
}

func (a AzureServicePrincipalAccountSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}

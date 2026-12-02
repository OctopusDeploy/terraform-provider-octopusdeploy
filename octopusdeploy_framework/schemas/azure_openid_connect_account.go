package schemas

import (
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type AzureOpenIDConnectAccountSchema struct{}

var _ EntitySchema = AzureOpenIDConnectAccountSchema{}

type AzureOpenIDConnectAccountResourceModel struct {
	AccountTestSubjectKeys          types.List   `tfsdk:"account_test_subject_keys"`
	ApplicationID                   types.String `tfsdk:"application_id"`
	Audience                        types.String `tfsdk:"audience"`
	AuthenticationEndpoint          types.String `tfsdk:"authentication_endpoint"`
	AzureEnvironment                types.String `tfsdk:"azure_environment"`
	Description                     types.String `tfsdk:"description"`
	Environments                    types.List   `tfsdk:"environments"`
	ExecutionSubjectKeys            types.List   `tfsdk:"execution_subject_keys"`
	HealthSubjectKeys               types.List   `tfsdk:"health_subject_keys"`
	Name                            types.String `tfsdk:"name"`
	ResourceManagerEndpoint         types.String `tfsdk:"resource_manager_endpoint"`
	SpaceID                         types.String `tfsdk:"space_id"`
	SubscriptionID                  types.String `tfsdk:"subscription_id"`
	TenantedDeploymentParticipation types.String `tfsdk:"tenanted_deployment_participation"`
	Tenants                         types.List   `tfsdk:"tenants"`
	TenantID                        types.String `tfsdk:"tenant_id"`
	TenantTags                      types.List   `tfsdk:"tenant_tags"`

	ResourceModel
}

func (a AzureOpenIDConnectAccountSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "This resource manages Azure OpenID Connect accounts in Octopus Deploy.",
		Attributes: map[string]resourceSchema.Attribute{
			"account_test_subject_keys":         getAccountSubjectKeysResourceSchema(AccountSubjectKeysDescriptionAccountTest),
			"application_id":                    getAccountApplicationIdResourceSchema(),
			"audience":                          getAccountOidcAudienceResourceSchema(),
			"authentication_endpoint":           getAccountAuthenticationEndpointResourceSchema(),
			"azure_environment":                 getAccountAzureEnvironmentResourceSchema(),
			"description":                       getAccountDescriptionResourceSchema("The description of this Azure OpenID Connect account."),
			"environments":                      getAccountEnvironmentsResourceSchema(),
			"execution_subject_keys":            getAccountSubjectKeysResourceSchema(AccountSubjectKeysDescriptionExecution),
			"health_subject_keys":               getAccountSubjectKeysResourceSchema(AccountSubjectKeysDescriptionHealth),
			"id":                                GetIdResourceSchema(),
			"name":                              GetNameResourceSchema(true),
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

func (a AzureOpenIDConnectAccountSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}

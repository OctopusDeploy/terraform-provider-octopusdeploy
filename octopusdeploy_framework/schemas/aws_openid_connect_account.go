package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas/planmodifiers"
)

type AwsOpenIDConnectAccountSchema struct{}

var _ EntitySchema = AwsOpenIDConnectAccountSchema{}

type AwsOpenIDConnectAccountResourceModel struct {
	AccountTestSubjectKeys          types.List   `tfsdk:"account_test_subject_keys"`
	CustomClaims                    types.Map    `tfsdk:"custom_claims"`
	Description                     types.String `tfsdk:"description"`
	Environments                    types.List   `tfsdk:"environments"`
	ExecutionSubjectKeys            types.List   `tfsdk:"execution_subject_keys"`
	HealthSubjectKeys               types.List   `tfsdk:"health_subject_keys"`
	Name                            types.String `tfsdk:"name"`
	Region                          types.String `tfsdk:"region"`
	RoleArn                         types.String `tfsdk:"role_arn"`
	SessionDuration                 types.Int64  `tfsdk:"session_duration"`
	SpaceID                         types.String `tfsdk:"space_id"`
	TenantedDeploymentParticipation types.String `tfsdk:"tenanted_deployment_participation"`
	Tenants                         types.List   `tfsdk:"tenants"`
	TenantTags                      types.List   `tfsdk:"tenant_tags"`

	ResourceModel
}

func (a AwsOpenIDConnectAccountSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "This resource manages AWS OIDC accounts in Octopus Deploy.",
		Attributes: map[string]resourceSchema.Attribute{
			"account_test_subject_keys": getAccountSubjectKeysResourceSchema(AccountSubjectKeysDescriptionAccountTest),
			"custom_claims": resourceSchema.MapAttribute{
				Description:   "Additional custom claims.",
				ElementType:   types.StringType,
				Optional:      true,
				Computed:      true,
				PlanModifiers: []planmodifier.Map{planmodifiers.NullOrEmptyMap()},
			},
			"description":            getAccountDescriptionResourceSchema("A user-friendly description of this AWS OIDC account."),
			"environments":           getAccountEnvironmentsResourceSchema(),
			"execution_subject_keys": getAccountSubjectKeysResourceSchema(AccountSubjectKeysDescriptionExecution),
			"health_subject_keys":    getAccountSubjectKeysResourceSchema(AccountSubjectKeysDescriptionHealth),
			"id":                     getAccountImplicitIdResourceSchema(),
			"name": resourceSchema.StringAttribute{
				Description: "The name of this AWS OIDC account.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.LengthBetween(1, 200),
				},
			},
			"region": getAccountOptionalStringResourceSchema("The AWS region for this account."),
			"role_arn": resourceSchema.StringAttribute{
				Description: "The Amazon Resource Name (ARN) of the role that the caller is assuming.",
				Required:    true,
			},
			"session_duration": resourceSchema.Int64Attribute{
				Description: "The duration, in seconds, of the role session.",
				Optional:    true,
				Computed:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"space_id":                          getAccountSpaceIdResourceSchema(),
			"tenanted_deployment_participation": getAccountTenantedDeploymentParticipationResourceSchema(),
			"tenants":                           getAccountTenantsResourceSchema(),
			"tenant_tags":                       getAccountTenantTagsResourceSchema(),
		},
	}
}

func (a AwsOpenIDConnectAccountSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{}
}

package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type AccountsSchema struct{}

var _ EntitySchema = AccountsSchema{}

type AccountsDataSourceModel struct {
	AccountType types.String `tfsdk:"account_type"`
	Accounts    types.List   `tfsdk:"accounts"`
	ID          types.String `tfsdk:"id"`
	IDs         types.List   `tfsdk:"ids"`
	PartialName types.String `tfsdk:"partial_name"`
	Skip        types.Int64  `tfsdk:"skip"`
	SpaceID     types.String `tfsdk:"space_id"`
	Take        types.Int64  `tfsdk:"take"`
}

// AccountsObjectType is the type of each item in accounts. It holds the attributes of every account type; the
// SDK version of this data source exposed the same set.
func AccountsObjectType() types.ObjectType {
	stringList := types.ListType{ElemType: types.StringType}
	return types.ObjectType{AttrTypes: map[string]attr.Type{
		"access_key":                           types.StringType,
		"account_type":                         types.StringType,
		"active_directory_endpoint_base_uri":   types.StringType,
		"application_id":                       types.StringType,
		"authentication_endpoint":              types.StringType,
		"azure_environment":                    types.StringType,
		"certificate_data":                     types.StringType,
		"certificate_thumbprint":               types.StringType,
		"client_secret":                        types.StringType,
		"description":                          types.StringType,
		"environments":                         stringList,
		"id":                                   types.StringType,
		"name":                                 types.StringType,
		"password":                             types.StringType,
		"private_key_file":                     types.StringType,
		"private_key_passphrase":               types.StringType,
		"resource_manager_endpoint":            types.StringType,
		"secret_key":                           types.StringType,
		"service_management_endpoint_base_uri": types.StringType,
		"service_management_endpoint_suffix":   types.StringType,
		"space_id":                             types.StringType,
		"subscription_id":                      types.StringType,
		"tenant_id":                            types.StringType,
		"tenant_tags":                          stringList,
		"tenanted_deployment_participation":    types.StringType,
		"tenants":                              stringList,
		"token":                                types.StringType,
		"username":                             types.StringType,
	}}
}

func (a AccountsSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{
		Description: "Provides information about existing accounts.",
		Attributes: map[string]datasourceSchema.Attribute{
			"account_type": datasourceSchema.StringAttribute{
				Description: "A filter to search by a list of account types.  Valid account types are `AmazonWebServicesAccount`, `AmazonWebServicesRoleAccount`, `AmazonWebServicesOidcAccount`, `AzureServicePrincipal`, `AzureSubscription`, `GenericOidcAccount`, `GoogleCloudAccount`, `None`, `SshKeyPair`, `Token`, or `UsernamePassword`.",
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOf(
						"AmazonWebServicesAccount",
						"AmazonWebServicesRoleAccount",
						"AmazonWebServicesOidcAccount",
						"AzureServicePrincipal",
						"AzureOIDC",
						"AzureSubscription",
						"GenericOidcAccount",
						"GoogleCloudAccount",
						"None",
						"SshKeyPair",
						"Token",
						"UsernamePassword",
					),
				},
			},
			"accounts": datasourceSchema.ListAttribute{
				Description: "A list of accounts that match the filter(s).",
				Computed:    true,
				ElementType: AccountsObjectType(),
			},
			"id": datasourceSchema.StringAttribute{
				Description: "An auto-generated identifier that includes the timestamp when this data source was last modified.",
				Computed:    true,
			},
			"ids": datasourceSchema.ListAttribute{
				Description: "A filter to search by a list of IDs.",
				ElementType: types.StringType,
				Optional:    true,
			},
			"partial_name": datasourceSchema.StringAttribute{
				Description: "A filter to search by the partial match of a name.",
				Optional:    true,
			},
			"skip": datasourceSchema.Int64Attribute{
				Description: "A filter to specify the number of items to skip in the response.",
				Optional:    true,
			},
			"space_id": datasourceSchema.StringAttribute{
				Description: "A Space ID to filter by. Will revert what is specified on the provider if not set.",
				Optional:    true,
			},
			"take": datasourceSchema.Int64Attribute{
				Description: "A filter to specify the number of items to take (or return) in the response.",
				Optional:    true,
			},
		},
	}
}

func (a AccountsSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{}
}

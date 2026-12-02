package octopusdeploy_framework

import (
	"context"
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/accounts"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type accountsDataSource struct {
	*Config
}

func NewAccountsDataSource() datasource.DataSource {
	return &accountsDataSource{}
}

func (d *accountsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("accounts")
}

func (d *accountsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.AccountsSchema{}.GetDatasourceSchema()
}

func (d *accountsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *accountsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.AccountsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	query := accounts.AccountsQuery{
		AccountType: accounts.AccountType(data.AccountType.ValueString()),
		IDs:         expandStringList(data.IDs),
		PartialName: data.PartialName.ValueString(),
		Skip:        int(data.Skip.ValueInt64()),
		Take:        int(data.Take.ValueInt64()),
	}

	util.DatasourceReading(ctx, "accounts", query)

	existingAccounts, err := accounts.Get(d.Client, data.SpaceID.ValueString(), &query)
	if err != nil {
		resp.Diagnostics.AddError("unable to load accounts", err.Error())
		return
	}

	util.DatasourceResultCount(ctx, "accounts", len(existingAccounts.Items))

	items := make([]attr.Value, 0, len(existingAccounts.Items))
	for _, account := range existingAccounts.Items {
		accountResource, err := accounts.ToAccountResource(account)
		if err != nil {
			resp.Diagnostics.AddError("unable to convert account", err.Error())
			return
		}

		item, diags := types.ObjectValue(schemas.AccountsObjectType().AttrTypes, flattenAccountsDataSourceItem(accountResource))
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		items = append(items, item)
	}

	accountsList, diags := types.ListValue(schemas.AccountsObjectType(), items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.Accounts = accountsList
	data.ID = types.StringValue("Accounts " + time.Now().UTC().String())
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// flattenAccountsDataSourceItem maps an account to an item of accounts with the same values the SDK set. Sensitive
// values and attributes the SDK never set are empty strings, as the SDK returned them.
func flattenAccountsDataSourceItem(account *accounts.AccountResource) map[string]attr.Value {
	return map[string]attr.Value{
		"access_key":                           types.StringValue(account.AccessKey),
		"account_type":                         types.StringValue(string(account.AccountType)),
		"active_directory_endpoint_base_uri":   types.StringValue(""),
		"application_id":                       accountsUUIDOrEmpty(account.ApplicationID),
		"authentication_endpoint":              types.StringValue(account.AuthenticationEndpoint),
		"azure_environment":                    types.StringValue(account.AzureEnvironment),
		"certificate_data":                     types.StringValue(""),
		"certificate_thumbprint":               types.StringValue(account.CertificateThumbprint),
		"client_secret":                        types.StringValue(""),
		"description":                          types.StringValue(account.Description),
		"environments":                         accountsStringList(account.EnvironmentIDs),
		"id":                                   types.StringValue(account.GetID()),
		"name":                                 types.StringValue(account.Name),
		"password":                             types.StringValue(""),
		"private_key_file":                     types.StringValue(""),
		"private_key_passphrase":               types.StringValue(""),
		"resource_manager_endpoint":            types.StringValue(account.ResourceManagerEndpoint),
		"secret_key":                           types.StringValue(""),
		"service_management_endpoint_base_uri": types.StringValue(""),
		"service_management_endpoint_suffix":   types.StringValue(""),
		"space_id":                             types.StringValue(account.SpaceID),
		"subscription_id":                      accountsUUIDOrEmpty(account.SubscriptionID),
		"tenant_id":                            accountsUUIDOrEmpty(account.TenantID),
		"tenant_tags":                          accountsStringList(account.TenantTags),
		"tenanted_deployment_participation":    types.StringValue(string(account.TenantedDeploymentMode)),
		"tenants":                              accountsStringList(account.TenantIDs),
		"token":                                types.StringValue(""),
		"username":                             types.StringValue(account.Username),
	}
}

func accountsUUIDOrEmpty(value *uuid.UUID) types.String {
	if value == nil {
		return types.StringValue("")
	}

	return types.StringValue(value.String())
}

func accountsStringList(values []string) types.List {
	elements := make([]attr.Value, len(values))
	for i, v := range values {
		elements[i] = types.StringValue(v)
	}

	return types.ListValueMust(types.StringType, elements)
}

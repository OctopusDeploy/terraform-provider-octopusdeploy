package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/accounts"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

type azureOpenIDConnectAccountResource struct {
	*Config
}

func NewAzureOpenIDConnectAccountResource() resource.Resource {
	return &azureOpenIDConnectAccountResource{}
}

var _ resource.ResourceWithImportState = &azureOpenIDConnectAccountResource{}

func (r *azureOpenIDConnectAccountResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("azure_openid_connect")
}

func (r *azureOpenIDConnectAccountResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.AzureOpenIDConnectAccountSchema{}.GetResourceSchema()
}

func (r *azureOpenIDConnectAccountResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *azureOpenIDConnectAccountResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.AzureOpenIDConnectAccountResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "creating Azure OpenID Connect account", map[string]interface{}{"name": plan.Name.ValueString()})

	account, err := expandAzureOpenIDConnectAccount(plan)
	if err != nil {
		resp.Diagnostics.AddError("unable to create Azure OpenID Connect account", err.Error())
		return
	}

	createdAccount, err := accounts.Add(r.Client, account)
	if err != nil {
		resp.Diagnostics.AddError("unable to create Azure OpenID Connect account", err.Error())
		return
	}

	typedAccount, ok := accountAs[*accounts.AzureOIDCAccount](createdAccount, &resp.Diagnostics)
	if !ok {
		return
	}
	state := flattenAppliedAzureOpenIDConnectAccount(typedAccount, plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *azureOpenIDConnectAccountResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.AzureOpenIDConnectAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	account, err := accounts.GetByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, state, err, "Azure OpenID Connect account"); err != nil {
			resp.Diagnostics.AddError("unable to load Azure OpenID Connect account", err.Error())
		}
		return
	}

	typedAccount, ok := accountAs[*accounts.AzureOIDCAccount](account, &resp.Diagnostics)
	if !ok {
		return
	}
	newState := flattenAzureOpenIDConnectAccount(typedAccount, state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *azureOpenIDConnectAccountResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan schemas.AzureOpenIDConnectAccountResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "updating Azure OpenID Connect account", map[string]interface{}{"id": plan.ID.ValueString()})

	account, err := expandAzureOpenIDConnectAccount(plan)
	if err != nil {
		resp.Diagnostics.AddError("unable to update Azure OpenID Connect account", err.Error())
		return
	}

	updatedAccount, err := accounts.Update(r.Client, account)
	if err != nil {
		resp.Diagnostics.AddError("unable to update Azure OpenID Connect account", err.Error())
		return
	}

	typedAccount, ok := accountAs[*accounts.AzureOIDCAccount](updatedAccount, &resp.Diagnostics)
	if !ok {
		return
	}
	state := flattenAppliedAzureOpenIDConnectAccount(typedAccount, plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *azureOpenIDConnectAccountResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.AzureOpenIDConnectAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := accounts.DeleteByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete Azure OpenID Connect account", err.Error())
	}
}

func (r *azureOpenIDConnectAccountResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// expandAzureOpenIDConnectAccount maps the model to the API, including the configured audience. Like the SDK, it does
// not send azure_environment.
func expandAzureOpenIDConnectAccount(model schemas.AzureOpenIDConnectAccountResourceModel) (*accounts.AzureOIDCAccount, error) {
	applicationID, tenantID, subscriptionID, err := parseAccountUUIDs(model.ApplicationID, model.TenantID, model.SubscriptionID)
	if err != nil {
		return nil, err
	}

	account, err := accounts.NewAzureOIDCAccount(model.Name.ValueString(), subscriptionID, tenantID, applicationID)
	if err != nil {
		return nil, err
	}

	account.ID = model.ID.ValueString()
	account.AuthenticationEndpoint = model.AuthenticationEndpoint.ValueString()
	account.SetDescription(model.Description.ValueString())
	account.EnvironmentIDs = expandStringList(model.Environments)
	account.ResourceManagerEndpoint = model.ResourceManagerEndpoint.ValueString()
	account.SetSpaceID(model.SpaceID.ValueString())
	account.TenantedDeploymentMode = core.TenantedDeploymentMode(model.TenantedDeploymentParticipation.ValueString())
	account.TenantTags = expandStringList(model.TenantTags)
	account.TenantIDs = expandStringList(model.Tenants)
	account.Audience = model.Audience.ValueString()
	account.DeploymentSubjectKeys = expandStringList(model.ExecutionSubjectKeys)
	account.HealthCheckSubjectKeys = expandStringList(model.HealthSubjectKeys)
	account.AccountTestSubjectKeys = expandStringList(model.AccountTestSubjectKeys)

	return account, nil
}

func flattenAzureOpenIDConnectAccount(account *accounts.AzureOIDCAccount, model schemas.AzureOpenIDConnectAccountResourceModel) schemas.AzureOpenIDConnectAccountResourceModel {
	model.ID = types.StringValue(account.GetID())
	model.AccountTestSubjectKeys = flattenAccountStringList(account.AccountTestSubjectKeys, model.AccountTestSubjectKeys)
	model.ApplicationID = flattenAccountUUID(account.ApplicationID, model.ApplicationID)
	model.Audience = flattenAccountOptionalString(account.Audience, model.Audience)
	model.AuthenticationEndpoint = types.StringValue(account.AuthenticationEndpoint)
	model.AzureEnvironment = flattenAccountAzureEnvironment(account.AzureEnvironment, model.AzureEnvironment)
	model.Description = types.StringValue(account.GetDescription())
	model.Environments = flattenAccountStringList(account.GetEnvironmentIDs(), model.Environments)
	model.ExecutionSubjectKeys = flattenAccountStringList(account.DeploymentSubjectKeys, model.ExecutionSubjectKeys)
	model.HealthSubjectKeys = flattenAccountStringList(account.HealthCheckSubjectKeys, model.HealthSubjectKeys)
	model.Name = types.StringValue(account.GetName())
	model.ResourceManagerEndpoint = types.StringValue(account.ResourceManagerEndpoint)
	model.SpaceID = types.StringValue(account.GetSpaceID())
	model.SubscriptionID = flattenAccountUUID(account.SubscriptionID, model.SubscriptionID)
	model.TenantedDeploymentParticipation = types.StringValue(string(account.GetTenantedDeploymentMode()))
	model.TenantID = flattenAccountUUID(account.TenantID, model.TenantID)
	model.Tenants = flattenAccountStringList(account.GetTenantIDs(), model.Tenants)
	model.TenantTags = flattenAccountStringList(account.TenantTags, model.TenantTags)

	return model
}

// flattenAppliedAzureOpenIDConnectAccount maps the account after a create or update. The server fills in a default
// audience when none or "" is sent; the planned audience is kept here so the apply does not fail with an inconsistent
// result. A later refresh reports the server's audience, as the SDK did.
func flattenAppliedAzureOpenIDConnectAccount(account *accounts.AzureOIDCAccount, plan schemas.AzureOpenIDConnectAccountResourceModel) schemas.AzureOpenIDConnectAccountResourceModel {
	state := flattenAzureOpenIDConnectAccount(account, plan)
	if plan.Audience.IsNull() || plan.Audience.ValueString() == "" {
		state.Audience = plan.Audience
	}

	return state
}

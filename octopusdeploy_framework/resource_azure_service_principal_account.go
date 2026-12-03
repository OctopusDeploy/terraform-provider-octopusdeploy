package octopusdeploy_framework

import (
	"context"
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/accounts"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

type azureServicePrincipalAccountResource struct {
	*Config
}

func NewAzureServicePrincipalAccountResource() resource.Resource {
	return &azureServicePrincipalAccountResource{}
}

var _ resource.ResourceWithImportState = &azureServicePrincipalAccountResource{}

func (r *azureServicePrincipalAccountResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("azure_service_principal")
}

func (r *azureServicePrincipalAccountResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.AzureServicePrincipalAccountSchema{}.GetResourceSchema()
}

func (r *azureServicePrincipalAccountResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *azureServicePrincipalAccountResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.AzureServicePrincipalAccountResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "creating Azure service principal account", map[string]interface{}{"name": plan.Name.ValueString()})

	account, err := expandAzureServicePrincipalAccount(plan)
	if err != nil {
		resp.Diagnostics.AddError("unable to create Azure service principal account", err.Error())
		return
	}

	createdAccount, err := accounts.Add(r.Client, account)
	if err != nil {
		resp.Diagnostics.AddError("unable to create Azure service principal account", err.Error())
		return
	}

	typedAccount, ok := accountAs[*accounts.AzureServicePrincipalAccount](createdAccount, &resp.Diagnostics)
	if !ok {
		return
	}
	state := flattenAzureServicePrincipalAccount(typedAccount, plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *azureServicePrincipalAccountResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.AzureServicePrincipalAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	account, err := accounts.GetByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, state, err, "Azure service principal account"); err != nil {
			resp.Diagnostics.AddError("unable to load Azure service principal account", err.Error())
		}
		return
	}

	typedAccount, ok := accountAs[*accounts.AzureServicePrincipalAccount](account, &resp.Diagnostics)
	if !ok {
		return
	}
	newState := flattenAzureServicePrincipalAccount(typedAccount, state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *azureServicePrincipalAccountResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan schemas.AzureServicePrincipalAccountResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "updating Azure service principal account", map[string]interface{}{"id": plan.ID.ValueString()})

	account, err := expandAzureServicePrincipalAccount(plan)
	if err != nil {
		resp.Diagnostics.AddError("unable to update Azure service principal account", err.Error())
		return
	}

	updatedAccount, err := accounts.Update(r.Client, account)
	if err != nil {
		resp.Diagnostics.AddError("unable to update Azure service principal account", err.Error())
		return
	}

	typedAccount, ok := accountAs[*accounts.AzureServicePrincipalAccount](updatedAccount, &resp.Diagnostics)
	if !ok {
		return
	}
	state := flattenAzureServicePrincipalAccount(typedAccount, plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *azureServicePrincipalAccountResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.AzureServicePrincipalAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := accounts.DeleteByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete Azure service principal account", err.Error())
	}
}

func (r *azureServicePrincipalAccountResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// parseAccountUUIDs parses the application, tenant and subscription IDs of an Azure account.
func parseAccountUUIDs(applicationID types.String, tenantID types.String, subscriptionID types.String) (uuid.UUID, uuid.UUID, uuid.UUID, error) {
	application, err := uuid.Parse(applicationID.ValueString())
	if err != nil {
		return uuid.Nil, uuid.Nil, uuid.Nil, fmt.Errorf("invalid application_id: %w", err)
	}

	tenant, err := uuid.Parse(tenantID.ValueString())
	if err != nil {
		return uuid.Nil, uuid.Nil, uuid.Nil, fmt.Errorf("invalid tenant_id: %w", err)
	}

	subscription, err := uuid.Parse(subscriptionID.ValueString())
	if err != nil {
		return uuid.Nil, uuid.Nil, uuid.Nil, fmt.Errorf("invalid subscription_id: %w", err)
	}

	return application, tenant, subscription, nil
}

// expandAzureServicePrincipalAccount maps the model to the API. Like the SDK, it does not send azure_environment.
func expandAzureServicePrincipalAccount(model schemas.AzureServicePrincipalAccountResourceModel) (*accounts.AzureServicePrincipalAccount, error) {
	applicationID, tenantID, subscriptionID, err := parseAccountUUIDs(model.ApplicationID, model.TenantID, model.SubscriptionID)
	if err != nil {
		return nil, err
	}

	account, err := accounts.NewAzureServicePrincipalAccount(model.Name.ValueString(), subscriptionID, tenantID, applicationID, core.NewSensitiveValue(model.Password.ValueString()))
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

	return account, nil
}

// flattenAzureServicePrincipalAccount maps the account onto the model. The password is never returned by the API, so
// it keeps the model's value.
func flattenAzureServicePrincipalAccount(account *accounts.AzureServicePrincipalAccount, model schemas.AzureServicePrincipalAccountResourceModel) schemas.AzureServicePrincipalAccountResourceModel {
	model.ID = types.StringValue(account.GetID())
	model.ApplicationID = flattenAccountUUID(account.ApplicationID, model.ApplicationID)
	model.AuthenticationEndpoint = types.StringValue(account.AuthenticationEndpoint)
	model.AzureEnvironment = flattenAccountAzureEnvironment(account.AzureEnvironment, model.AzureEnvironment)
	model.Description = types.StringValue(account.GetDescription())
	model.Environments = flattenAccountStringList(account.GetEnvironmentIDs(), model.Environments)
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

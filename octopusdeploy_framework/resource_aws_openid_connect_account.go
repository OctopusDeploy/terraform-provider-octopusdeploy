package octopusdeploy_framework

import (
	"context"
	"strconv"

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

type awsOpenIDConnectAccountResource struct {
	*Config
}

func NewAwsOpenIDConnectAccountResource() resource.Resource {
	return &awsOpenIDConnectAccountResource{}
}

var _ resource.ResourceWithImportState = &awsOpenIDConnectAccountResource{}

func (r *awsOpenIDConnectAccountResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("aws_openid_connect_account")
}

func (r *awsOpenIDConnectAccountResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.AwsOpenIDConnectAccountSchema{}.GetResourceSchema()
}

func (r *awsOpenIDConnectAccountResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *awsOpenIDConnectAccountResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.AwsOpenIDConnectAccountResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "creating AWS OIDC account", map[string]interface{}{"name": plan.Name.ValueString()})

	account, err := expandAwsOpenIDConnectAccount(plan)
	if err != nil {
		resp.Diagnostics.AddError("unable to create AWS OIDC account", err.Error())
		return
	}

	createdAccount, err := accounts.Add(r.Client, account)
	if err != nil {
		resp.Diagnostics.AddError("unable to create AWS OIDC account", err.Error())
		return
	}

	state := flattenAwsOpenIDConnectAccount(createdAccount.(*accounts.AwsOIDCAccount), plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(markAccountStateWrittenByFramework(ctx, resp.Private)...)
}

func (r *awsOpenIDConnectAccountResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.AwsOpenIDConnectAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	account, err := accounts.GetByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, state, err, "AWS OIDC account"); err != nil {
			resp.Diagnostics.AddError("unable to load AWS OIDC account", err.Error())
		}
		return
	}

	writtenBySDK, diags := accountStateWrittenBySDK(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	if writtenBySDK {
		state.AccountTestSubjectKeys = nullIfEmptyList(state.AccountTestSubjectKeys)
		state.CustomClaims = nullIfEmptyMap(state.CustomClaims)
		state.Description = nullIfEmptyString(state.Description)
		state.ExecutionSubjectKeys = nullIfEmptyList(state.ExecutionSubjectKeys)
		state.HealthSubjectKeys = nullIfEmptyList(state.HealthSubjectKeys)
		state.Region = nullIfEmptyString(state.Region)
	}

	newState := flattenAwsOpenIDConnectAccount(account.(*accounts.AwsOIDCAccount), state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
	resp.Diagnostics.Append(markAccountStateWrittenByFramework(ctx, resp.Private)...)
}

func (r *awsOpenIDConnectAccountResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan schemas.AwsOpenIDConnectAccountResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "updating AWS OIDC account", map[string]interface{}{"id": plan.ID.ValueString()})

	account, err := expandAwsOpenIDConnectAccount(plan)
	if err != nil {
		resp.Diagnostics.AddError("unable to update AWS OIDC account", err.Error())
		return
	}

	updatedAccount, err := accounts.Update(r.Client, account)
	if err != nil {
		resp.Diagnostics.AddError("unable to update AWS OIDC account", err.Error())
		return
	}

	state := flattenAwsOpenIDConnectAccount(updatedAccount.(*accounts.AwsOIDCAccount), plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(markAccountStateWrittenByFramework(ctx, resp.Private)...)
}

func (r *awsOpenIDConnectAccountResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.AwsOpenIDConnectAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := accounts.DeleteByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete AWS OIDC account", err.Error())
	}
}

func (r *awsOpenIDConnectAccountResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func expandAwsOpenIDConnectAccount(model schemas.AwsOpenIDConnectAccountResourceModel) (*accounts.AwsOIDCAccount, error) {
	account, err := accounts.NewAwsOIDCAccount(model.Name.ValueString(), model.RoleArn.ValueString())
	if err != nil {
		return nil, err
	}

	account.ID = model.ID.ValueString()
	account.Description = model.Description.ValueString()
	account.EnvironmentIDs = expandStringList(model.Environments)
	account.SpaceID = model.SpaceID.ValueString()
	account.TenantedDeploymentMode = core.TenantedDeploymentMode(model.TenantedDeploymentParticipation.ValueString())
	account.TenantTags = expandStringList(model.TenantTags)
	account.TenantIDs = expandStringList(model.Tenants)
	account.DeploymentSubjectKeys = expandStringList(model.ExecutionSubjectKeys)
	account.HealthCheckSubjectKeys = expandStringList(model.HealthSubjectKeys)
	account.AccountTestSubjectKeys = expandStringList(model.AccountTestSubjectKeys)
	account.Region = model.Region.ValueString()

	// The API models the session duration as a string; zero or unset leaves it to the server's default.
	if sessionDuration := model.SessionDuration.ValueInt64(); sessionDuration != 0 {
		account.SessionDuration = strconv.FormatInt(sessionDuration, 10)
	}

	if !model.CustomClaims.IsNull() && !model.CustomClaims.IsUnknown() && len(model.CustomClaims.Elements()) > 0 {
		account.CustomClaims = util.ConvertAttrStringMapToStringMap(model.CustomClaims.Elements())
	}

	return account, nil
}

func flattenAwsOpenIDConnectAccount(account *accounts.AwsOIDCAccount, model schemas.AwsOpenIDConnectAccountResourceModel) schemas.AwsOpenIDConnectAccountResourceModel {
	model.ID = types.StringValue(account.GetID())
	model.AccountTestSubjectKeys = flattenAccountStringList(account.AccountTestSubjectKeys, model.AccountTestSubjectKeys)
	model.CustomClaims = flattenAccountStringMap(account.CustomClaims, model.CustomClaims)
	model.Description = flattenAccountOptionalString(account.GetDescription(), model.Description)
	model.Environments = flattenAccountStringList(account.GetEnvironmentIDs(), model.Environments)
	model.ExecutionSubjectKeys = flattenAccountStringList(account.DeploymentSubjectKeys, model.ExecutionSubjectKeys)
	model.HealthSubjectKeys = flattenAccountStringList(account.HealthCheckSubjectKeys, model.HealthSubjectKeys)
	model.Name = types.StringValue(account.GetName())
	model.Region = flattenAccountOptionalString(account.Region, model.Region)
	model.RoleArn = types.StringValue(account.RoleArn)
	model.SpaceID = types.StringValue(account.GetSpaceID())
	model.TenantedDeploymentParticipation = types.StringValue(string(account.GetTenantedDeploymentMode()))
	model.Tenants = flattenAccountStringList(account.GetTenantIDs(), model.Tenants)
	model.TenantTags = flattenAccountStringList(account.GetTenantTags(), model.TenantTags)

	// The API models the session duration as a string. Like the SDK, keep the current value if it is not a number.
	if sessionDuration, err := strconv.Atoi(account.SessionDuration); err == nil {
		model.SessionDuration = types.Int64Value(int64(sessionDuration))
	} else if model.SessionDuration.IsUnknown() {
		model.SessionDuration = types.Int64Null()
	}

	return model
}

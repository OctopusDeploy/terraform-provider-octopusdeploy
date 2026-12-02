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

type sshKeyAccountResource struct {
	*Config
}

func NewSSHKeyAccountResource() resource.Resource {
	return &sshKeyAccountResource{}
}

var _ resource.ResourceWithImportState = &sshKeyAccountResource{}

func (r *sshKeyAccountResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("ssh_key_account")
}

func (r *sshKeyAccountResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.SSHKeyAccountSchema{}.GetResourceSchema()
}

func (r *sshKeyAccountResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *sshKeyAccountResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.SSHKeyAccountResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "creating SSH key account", map[string]interface{}{"name": plan.Name.ValueString()})

	account, err := expandSSHKeyAccount(plan)
	if err != nil {
		resp.Diagnostics.AddError("unable to create SSH key account", err.Error())
		return
	}

	createdAccount, err := accounts.Add(r.Client, account)
	if err != nil {
		resp.Diagnostics.AddError("unable to create SSH key account", err.Error())
		return
	}

	state := flattenSSHKeyAccount(createdAccount.(*accounts.SSHKeyAccount), plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(markAccountStateWrittenByFramework(ctx, resp.Private)...)
}

func (r *sshKeyAccountResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.SSHKeyAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	account, err := accounts.GetByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, state, err, "SSH key account"); err != nil {
			resp.Diagnostics.AddError("unable to load SSH key account", err.Error())
		}
		return
	}

	writtenBySDK, diags := accountStateWrittenBySDK(ctx, req.Private)
	resp.Diagnostics.Append(diags...)
	if writtenBySDK {
		state.Description = nullIfEmptyString(state.Description)
		state.PrivateKeyPassphrase = nullIfEmptyString(state.PrivateKeyPassphrase)
	}

	newState := flattenSSHKeyAccount(account.(*accounts.SSHKeyAccount), state)
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
	resp.Diagnostics.Append(markAccountStateWrittenByFramework(ctx, resp.Private)...)
}

func (r *sshKeyAccountResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan schemas.SSHKeyAccountResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, "updating SSH key account", map[string]interface{}{"id": plan.ID.ValueString()})

	account, err := expandSSHKeyAccount(plan)
	if err != nil {
		resp.Diagnostics.AddError("unable to update SSH key account", err.Error())
		return
	}

	updatedAccount, err := accounts.Update(r.Client, account)
	if err != nil {
		resp.Diagnostics.AddError("unable to update SSH key account", err.Error())
		return
	}

	state := flattenSSHKeyAccount(updatedAccount.(*accounts.SSHKeyAccount), plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	resp.Diagnostics.Append(markAccountStateWrittenByFramework(ctx, resp.Private)...)
}

func (r *sshKeyAccountResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.SSHKeyAccountResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := accounts.DeleteByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete SSH key account", err.Error())
	}
}

func (r *sshKeyAccountResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func expandSSHKeyAccount(model schemas.SSHKeyAccountResourceModel) (*accounts.SSHKeyAccount, error) {
	account, err := accounts.NewSSHKeyAccount(model.Name.ValueString(), model.Username.ValueString(), core.NewSensitiveValue(model.PrivateKeyFile.ValueString()))
	if err != nil {
		return nil, err
	}

	account.ID = model.ID.ValueString()
	account.Description = model.Description.ValueString()
	if passphrase := model.PrivateKeyPassphrase.ValueString(); passphrase != "" {
		account.SetPrivateKeyPassphrase(core.NewSensitiveValue(passphrase))
	}
	account.SpaceID = model.SpaceID.ValueString()
	account.TenantedDeploymentMode = core.TenantedDeploymentMode(model.TenantedDeploymentParticipation.ValueString())
	account.TenantTags = expandStringList(model.TenantTags)
	account.TenantIDs = expandStringList(model.Tenants)
	account.EnvironmentIDs = expandStringList(model.Environments)

	return account, nil
}

// flattenSSHKeyAccount maps the account onto the model. The private key and passphrase are never returned by the API,
// so they keep the model's values.
func flattenSSHKeyAccount(account *accounts.SSHKeyAccount, model schemas.SSHKeyAccountResourceModel) schemas.SSHKeyAccountResourceModel {
	model.ID = types.StringValue(account.GetID())
	model.Description = flattenAccountOptionalString(account.GetDescription(), model.Description)
	model.Environments = flattenAccountStringList(account.GetEnvironmentIDs(), model.Environments)
	model.Name = types.StringValue(account.GetName())
	model.SpaceID = types.StringValue(account.GetSpaceID())
	model.TenantedDeploymentParticipation = types.StringValue(string(account.GetTenantedDeploymentMode()))
	model.Tenants = flattenAccountStringList(account.GetTenantIDs(), model.Tenants)
	model.TenantTags = flattenAccountStringList(account.TenantTags, model.TenantTags)
	model.Username = types.StringValue(account.Username)

	return model
}

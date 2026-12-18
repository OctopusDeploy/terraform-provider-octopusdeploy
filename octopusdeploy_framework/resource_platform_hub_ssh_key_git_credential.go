package octopusdeploy_framework

import (
	"context"
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	credentialsv2 "github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/credentials/v2"
	platformhubgitcredentialv2 "github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubgitcredential/v2"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource                = &platformHubSshKeyGitCredentialResource{}
	_ resource.ResourceWithImportState = &platformHubSshKeyGitCredentialResource{}
)

type platformHubSshKeyGitCredentialResource struct {
	*Config
}

type platformHubSshKeyGitCredentialResourceModel struct {
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Username    types.String `tfsdk:"username"`
	PrivateKey  types.String `tfsdk:"private_key"`
	Passphrase  types.String `tfsdk:"passphrase"`
	KeyName     types.String `tfsdk:"key_name"`

	RepositoryRestrictions *gitCredentialRepositoryRestrictionResourceModel `tfsdk:"repository_restrictions"`

	schemas.ResourceModel
}

func NewPlatformHubSshKeyGitCredentialResource() resource.Resource {
	return &platformHubSshKeyGitCredentialResource{}
}

func (p *platformHubSshKeyGitCredentialResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.PlatformHubSshKeyGitCredentialResourceName)
}

func (p *platformHubSshKeyGitCredentialResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.PlatformHubSshKeyGitCredentialSchema{}.GetResourceSchema()
}

func (p *platformHubSshKeyGitCredentialResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	p.Config = ResourceConfiguration(req, resp)

	if p.Config != nil {
		resp.Diagnostics.Append(p.Config.EnsureResourceCompatibilityByVersion(schemas.PlatformHubSshKeyGitCredentialResourceName, "2026.3")...)
	}
}

func (p *platformHubSshKeyGitCredentialResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (p *platformHubSshKeyGitCredentialResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan platformHubSshKeyGitCredentialResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Creating Platform Hub SSH key Git credential", map[string]interface{}{
		"name":        plan.Name.ValueString(),
		"description": plan.Description.ValueString(),
	})

	createdGitCredential, err := platformhubgitcredentialv2.Add(p.Client, expandPlatformHubSshKeyGitCredentialCreateCommand(&plan))
	if err != nil {
		resp.Diagnostics.AddError("Error creating Platform Hub SSH key Git credential", err.Error())
		return
	}

	if createdGitCredential == nil {
		resp.Diagnostics.AddError("Error creating Platform Hub SSH key Git credential", "Created resource is nil")
		return
	}

	resp.Diagnostics.Append(setPlatformHubSshKeyGitCredential(ctx, &plan, createdGitCredential)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Platform Hub SSH key Git credential created", map[string]interface{}{
		"id":   plan.ID.ValueString(),
		"name": plan.Name.ValueString(),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (p *platformHubSshKeyGitCredentialResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state platformHubSshKeyGitCredentialResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gitCredential, err := platformhubgitcredentialv2.GetByID(p.Client, state.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, state, err, "Platform Hub SSH key git credential"); err != nil {
			resp.Diagnostics.AddError("Error reading Platform Hub SSH key Git credential", err.Error())
		}
		return
	}

	resp.Diagnostics.Append(setPlatformHubSshKeyGitCredential(ctx, &state, gitCredential)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (p *platformHubSshKeyGitCredentialResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan platformHubSshKeyGitCredentialResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updatedGitCredential, err := platformhubgitcredentialv2.Update(p.Client, expandPlatformHubSshKeyGitCredentialModifyCommand(&plan))
	if err != nil {
		resp.Diagnostics.AddError("Error updating Platform Hub SSH key Git credential", err.Error())
		return
	}

	resp.Diagnostics.Append(setPlatformHubSshKeyGitCredential(ctx, &plan, updatedGitCredential)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (p *platformHubSshKeyGitCredentialResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state platformHubSshKeyGitCredentialResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := platformhubgitcredentialv2.DeleteByID(p.Client, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error deleting Platform Hub SSH key Git credential", err.Error())
		return
	}
}

func expandPlatformHubSshKeyGitCredentialCreateCommand(model *platformHubSshKeyGitCredentialResourceModel) *platformhubgitcredentialv2.CreateCommand {
	return &platformhubgitcredentialv2.CreateCommand{
		Name:                   model.Name.ValueString(),
		Description:            model.Description.ValueString(),
		Details:                expandPlatformHubSshKeyInput(model),
		RepositoryRestrictions: expandGitCredentialRepositoryRestrictions(model.RepositoryRestrictions),
	}
}

func expandPlatformHubSshKeyGitCredentialModifyCommand(model *platformHubSshKeyGitCredentialResourceModel) *platformhubgitcredentialv2.ModifyCommand {
	return &platformhubgitcredentialv2.ModifyCommand{
		ID:                     model.ID.ValueString(),
		Name:                   model.Name.ValueString(),
		Description:            model.Description.ValueString(),
		Details:                expandPlatformHubSshKeyInput(model),
		RepositoryRestrictions: expandGitCredentialRepositoryRestrictions(model.RepositoryRestrictions),
	}
}

func expandPlatformHubSshKeyInput(model *platformHubSshKeyGitCredentialResourceModel) credentialsv2.SshKeyInput {
	// Always send the key name. An empty key name tells the server to clear the current key name.
	keyName := model.KeyName.ValueString()

	sshKeyInput := credentialsv2.SshKeyInput{
		Username:   model.Username.ValueString(),
		PrivateKey: core.NewSensitiveValue(model.PrivateKey.ValueString()),
		KeyName:    &keyName,
	}
	if !model.Passphrase.IsNull() {
		sshKeyInput.Passphrase = core.NewSensitiveValue(model.Passphrase.ValueString())
	}

	return sshKeyInput
}

func setPlatformHubSshKeyGitCredential(ctx context.Context, model *platformHubSshKeyGitCredentialResourceModel, gitCredential *platformhubgitcredentialv2.GitCredential) diag.Diagnostics {
	diags := diag.Diagnostics{}

	sshKey, ok := gitCredential.Details.(*credentialsv2.SshKeyDetails)
	if !ok || sshKey == nil {
		diags.AddError("Unexpected Git credential type", fmt.Sprintf("The Platform Hub Git credential '%s' is not an SSH key Git credential. Use the 'octopusdeploy_platform_hub_git_credential' resource for other Git credential types.", gitCredential.ID))
		return diags
	}

	model.ID = types.StringValue(gitCredential.ID)
	model.Name = types.StringValue(gitCredential.Name)
	model.Description = types.StringValue(gitCredential.Description)
	// Note: We don't set the private key or the passphrase here as they're sensitive and not returned by the API
	model.Username = util.StringOrNull(sshKey.Username)
	model.KeyName = util.StringOrNull(sshKey.KeyName)
	model.RepositoryRestrictions = flattenGitCredentialRepositoryRestrictions(ctx, gitCredential.RepositoryRestrictions)

	return diags
}

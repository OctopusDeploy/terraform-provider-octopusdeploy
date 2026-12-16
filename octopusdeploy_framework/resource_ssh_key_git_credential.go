package octopusdeploy_framework

import (
	"context"
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/credentials"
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
	_ resource.Resource                = &sshKeyGitCredentialResource{}
	_ resource.ResourceWithImportState = &sshKeyGitCredentialResource{}
)

type sshKeyGitCredentialResource struct {
	*Config
}

type sshKeyGitCredentialResourceModel struct {
	SpaceID     types.String `tfsdk:"space_id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Username    types.String `tfsdk:"username"`
	PrivateKey  types.String `tfsdk:"private_key"`
	Passphrase  types.String `tfsdk:"passphrase"`
	KeyName     types.String `tfsdk:"key_name"`

	RepositoryRestrictions *gitCredentialRepositoryRestrictionResourceModel `tfsdk:"repository_restrictions"`

	schemas.ResourceModel
}

func NewSshKeyGitCredentialResource() resource.Resource {
	return &sshKeyGitCredentialResource{}
}

func (s *sshKeyGitCredentialResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.SshKeyGitCredentialResourceName)
}

func (s *sshKeyGitCredentialResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.SshKeyGitCredentialSchema{}.GetResourceSchema()
}

func (s *sshKeyGitCredentialResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	s.Config = ResourceConfiguration(req, resp)

	if s.Config != nil {
		resp.Diagnostics.Append(s.Config.EnsureResourceCompatibilityByVersion(schemas.SshKeyGitCredentialResourceName, "2026.3")...)
	}
}

func (s *sshKeyGitCredentialResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (s *sshKeyGitCredentialResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan sshKeyGitCredentialResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Creating SSH key Git credential", map[string]interface{}{
		"name":        plan.Name.ValueString(),
		"description": plan.Description.ValueString(),
	})

	createdGitCredential, err := credentials.AddV2(s.Client, expandSshKeyGitCredential(&plan))
	if err != nil {
		resp.Diagnostics.AddError("Error creating SSH key Git credential", err.Error())
		return
	}

	if createdGitCredential == nil {
		resp.Diagnostics.AddError("Error creating SSH key Git credential", "Created resource is nil")
		return
	}

	resp.Diagnostics.Append(setSshKeyGitCredential(ctx, &plan, createdGitCredential)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "SSH key Git credential created", map[string]interface{}{
		"id":   plan.ID.ValueString(),
		"name": plan.Name.ValueString(),
	})

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (s *sshKeyGitCredentialResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state sshKeyGitCredentialResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gitCredential, err := credentials.GetByIDV2(s.Client, state.SpaceID.ValueString(), state.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, state, err, "SSH key git credential"); err != nil {
			resp.Diagnostics.AddError("Error reading SSH key Git credential", err.Error())
		}
		return
	}

	resp.Diagnostics.Append(setSshKeyGitCredential(ctx, &state, gitCredential)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (s *sshKeyGitCredentialResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan sshKeyGitCredentialResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updatedGitCredential, err := credentials.UpdateV2(s.Client, expandSshKeyGitCredential(&plan))
	if err != nil {
		resp.Diagnostics.AddError("Error updating SSH key Git credential", err.Error())
		return
	}

	resp.Diagnostics.Append(setSshKeyGitCredential(ctx, &plan, updatedGitCredential)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (s *sshKeyGitCredentialResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state sshKeyGitCredentialResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := credentials.DeleteByID(s.Client, state.SpaceID.ValueString(), state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error deleting SSH key Git credential", err.Error())
		return
	}
}

func expandSshKeyGitCredential(model *sshKeyGitCredentialResourceModel) *credentials.Resource {
	sshKey := credentials.NewSshKey(core.NewSensitiveValue(model.PrivateKey.ValueString()))
	sshKey.Username = model.Username.ValueString()
	sshKey.KeyName = model.KeyName.ValueString()
	if !model.Passphrase.IsNull() {
		sshKey.Passphrase = core.NewSensitiveValue(model.Passphrase.ValueString())
	}

	gitCredential := credentials.NewResource(model.Name.ValueString(), sshKey)
	gitCredential.ID = model.ID.ValueString()
	gitCredential.Description = model.Description.ValueString()
	gitCredential.SpaceID = model.SpaceID.ValueString()
	gitCredential.RepositoryRestrictions = expandGitCredentialRepositoryRestrictions(model.RepositoryRestrictions)

	return gitCredential
}

func setSshKeyGitCredential(ctx context.Context, model *sshKeyGitCredentialResourceModel, resource *credentials.Resource) diag.Diagnostics {
	diags := diag.Diagnostics{}

	sshKey, ok := resource.Details.(*credentials.SshKey)
	if !ok || sshKey == nil {
		diags.AddError("Unexpected Git credential type", fmt.Sprintf("The Git credential '%s' is not an SSH key Git credential. Use the 'octopusdeploy_git_credential' resource for other Git credential types.", resource.GetID()))
		return diags
	}

	model.ID = types.StringValue(resource.GetID())
	model.SpaceID = types.StringValue(resource.SpaceID)
	model.Name = types.StringValue(resource.GetName())
	model.Description = types.StringValue(resource.Description)
	// Note: We don't set the private key or the passphrase here as they're sensitive and not returned by the API
	model.Username = util.StringOrNull(sshKey.Username)
	model.KeyName = util.StringOrNull(sshKey.KeyName)
	model.RepositoryRestrictions = flattenGitCredentialRepositoryRestrictions(ctx, resource.RepositoryRestrictions)

	return diags
}

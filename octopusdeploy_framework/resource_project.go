package octopusdeploy_framework

import (
	"context"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/path"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/credentials"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/deployments"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/projects"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/services"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &projectResource{}
var _ resource.ResourceWithImportState = &projectResource{}
var _ resource.ResourceWithModifyPlan = &projectResource{}

type projectResource struct {
	*Config
}

func NewProjectResource() resource.Resource {
	return &projectResource{}
}

func (r *projectResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.ProjectResourceName)
}

func (r *projectResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.ProjectSchema{}.GetResourceSchema()
}

func (r *projectResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

// ModifyPlan keeps discrete_channel_release and is_discrete_channel_release in step, since both map to the
// same server field. Without this, UseStateForUnknown kept the stale value of whichever one was not configured.
func (r *projectResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		return
	}

	var configDeprecated, configCurrent, planCurrent types.Bool
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("discrete_channel_release"), &configDeprecated)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("is_discrete_channel_release"), &configCurrent)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("is_discrete_channel_release"), &planCurrent)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !configDeprecated.IsNull() && configCurrent.IsNull() {
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("is_discrete_channel_release"), configDeprecated)...)
	} else if configDeprecated.IsNull() {
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("discrete_channel_release"), planCurrent)...)
	}
}

func (r *projectResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan projectResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	project := expandProject(ctx, plan)
	// PersistenceSettings.Password doesn't return from API so this is work around
	persistenceSettings := project.PersistenceSettings
	createdProject, err := projects.Add(r.Client, project)
	if err != nil {
		resp.Diagnostics.AddError("Error creating project", err.Error())
		return
	}

	if persistenceSettings != nil && persistenceSettings.Type() == projects.PersistenceSettingsTypeVersionControlled {
		_, err := projects.ConvertToVCS(r.Client, createdProject, "Converting project to use VCS", "", persistenceSettings.(projects.GitPersistenceSettings))
		if err != nil {
			resp.Diagnostics.AddError("Error converting project to VCS", err.Error())
			_ = projects.DeleteByID(r.Client, plan.SpaceID.ValueString(), createdProject.GetID())
			return
		}
	}

	createdProject, err = projects.GetByID(r.Client, plan.SpaceID.ValueString(), createdProject.GetID())
	if err != nil {
		resp.Diagnostics.AddError("Error reading created project", err.Error())
		return
	}
	preserveGitPassword(createdProject.PersistenceSettings, persistenceSettings)

	flattenedProject, diags := flattenProject(ctx, createdProject, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(r.applyDeploymentSettings(createdProject, flattenedProject, &plan)...)
	// Saved even when the deployment settings could not be read, so the created project is not left out of state.
	resp.Diagnostics.Append(resp.State.Set(ctx, flattenedProject)...)
}

func (r *projectResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state projectResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	stateProject := expandProject(ctx, state)
	// PersistenceSettings.Password doesn't return from API so this is work around
	persistenceSettings := stateProject.PersistenceSettings

	project, err := projects.GetByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, state, err, "project"); err != nil {
			resp.Diagnostics.AddError("Error reading project", err.Error())
		}
		return
	}
	preserveGitPassword(project.PersistenceSettings, persistenceSettings)

	flattenedProject, diags := flattenProject(ctx, project, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(r.applyDeploymentSettings(project, flattenedProject, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, flattenedProject)...)
}

func (r *projectResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan projectResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state projectResourceModel
	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Serialise with other resources that read-modify-write this project (versioning strategy, auto create release, built-in trigger)
	internal.KeyedMutex.Lock(plan.ID.ValueString())
	defer internal.KeyedMutex.Unlock(plan.ID.ValueString())

	existingProject, err := projects.GetByID(r.Client, plan.SpaceID.ValueString(), plan.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error retrieving project", err.Error())
		return
	}

	updatedProject := expandProject(ctx, plan)
	updatedProject.ID = existingProject.ID
	updatedProject.Links = existingProject.Links
	// PersistenceSettings.Password doesn't return from API so this is work around
	persistenceSettings := updatedProject.PersistenceSettings

	convertedToCaC := false
	if updatedProject.PersistenceSettings != nil && updatedProject.PersistenceSettings.Type() == projects.PersistenceSettingsTypeVersionControlled {
		if existingProject.PersistenceSettings == nil || existingProject.PersistenceSettings.Type() != projects.PersistenceSettingsTypeVersionControlled {
			vcsProject, err := projects.ConvertToVCS(r.Client, existingProject, "Converting project to use VCS", "", updatedProject.PersistenceSettings.(projects.GitPersistenceSettings))
			if err != nil {
				resp.Diagnostics.AddError("Error converting project to VCS", err.Error())
				return
			}
			updatedProject.PersistenceSettings = vcsProject.PersistenceSettings
			convertedToCaC = true
		}
	}

	if updatedProject.AutoCreateRelease == true && updatedProject.ReleaseCreationStrategy == nil {
		// This condition is possible when 'built_in_trigger' resource is used to maintain release creation strategy
		// For this scenario we want to send persisted strategy to the API to avoid an error(missing package for ARC) which practitioner will not be able to escape
		updatedProject.ReleaseCreationStrategy = existingProject.ReleaseCreationStrategy
	}

	// For CaC projects, the server rejects these deployment settings fields on the
	// base project endpoint. Clear them here; they get updated separately via
	// PUT /projects/{id}/{gitRef}/deploymentsettings after the project update.
	// A project converted above is version controlled by the time it is updated below.
	isCaC := convertedToCaC || existingProject.IsVersionControlled ||
		(existingProject.PersistenceSettings != nil && existingProject.PersistenceSettings.Type() == projects.PersistenceSettingsTypeVersionControlled)
	if isCaC {
		updatedProject.DefaultGuidedFailureMode = "EnvironmentDefault"
		updatedProject.DeploymentChangesTemplate = ""
		updatedProject.ReleaseNotesTemplate = ""
		updatedProject.ConnectivityPolicy = nil
		updatedProject.VersioningStrategy = nil
	}

	// A default-branch change is a pointer update on the Project document. Read
	// the target's DeploymentSettings before updating the Project so a missing or
	// invalid OCL configuration cannot partially persist the new pointer.
	// A project converted in this update has just had its OCL written to the planned branch.
	if isCaC && !convertedToCaC {
		currentBranch, err := gitDefaultBranch(existingProject.PersistenceSettings)
		if err != nil {
			resp.Diagnostics.AddError(
				"Error validating Config as Code default branch",
				fmt.Sprintf("Could not determine the project's current default branch; the project was not updated: %s", err),
			)
			return
		}

		plannedBranch, err := gitDefaultBranch(updatedProject.PersistenceSettings)
		if err != nil {
			resp.Diagnostics.AddError(
				"Error validating Config as Code default branch",
				fmt.Sprintf("Could not determine the planned default branch; the project was not updated: %s", err),
			)
			return
		}

		if currentBranch != plannedBranch {
			if _, err := r.Client.Deployments.GetDeploymentSettings(existingProject, plannedBranch); err != nil {
				resp.Diagnostics.AddError(
					"Error validating Config as Code default branch",
					fmt.Sprintf("Config as Code configuration not found or unreadable on target branch %q; the project was not updated: %s", plannedBranch, err),
				)
				return
			}
		}
	}

	updatedProject, err = projects.Update(r.Client, updatedProject)
	if err != nil {
		resp.Diagnostics.AddError("Error updating project", err.Error())
		return
	}

	preserveGitPassword(updatedProject.PersistenceSettings, persistenceSettings)

	if isCaC && caCDeploymentSettingsChanged(plan, state) {
		if err := r.updateDeploymentSettingsForCaC(ctx, updatedProject, plan); err != nil {
			resp.Diagnostics.AddError("Error updating deployment settings for CaC project", err.Error())
			return
		}
	}

	flattenedProject, diags := flattenProject(ctx, updatedProject, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(r.applyDeploymentSettings(updatedProject, flattenedProject, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, flattenedProject)...)
}

func caCDeploymentSettingsChanged(plan, state projectResourceModel) bool {
	return !plan.DefaultGuidedFailureMode.Equal(state.DefaultGuidedFailureMode) ||
		!plan.DefaultToSkipIfAlreadyInstalled.Equal(state.DefaultToSkipIfAlreadyInstalled) ||
		!plan.DeploymentChangesTemplate.Equal(state.DeploymentChangesTemplate) ||
		!plan.ReleaseNotesTemplate.Equal(state.ReleaseNotesTemplate) ||
		!plan.ConnectivityPolicy.Equal(state.ConnectivityPolicy) ||
		!plan.VersioningStrategy.Equal(state.VersioningStrategy)
}

func gitDefaultBranch(settings projects.PersistenceSettings) (string, error) {
	gitSettings, ok := settings.(projects.GitPersistenceSettings)
	if !ok {
		return "", fmt.Errorf("expected Git persistence settings, got %T", settings)
	}

	branch := gitSettings.DefaultBranch()
	if branch == "" {
		return "", fmt.Errorf("Git persistence settings do not specify a default branch")
	}

	return branch, nil
}

func preserveGitPassword(remote, configured projects.PersistenceSettings) {
	remoteGit, remoteIsGit := remote.(projects.GitPersistenceSettings)
	configuredGit, configuredIsGit := configured.(projects.GitPersistenceSettings)
	if !remoteIsGit || !configuredIsGit {
		return
	}

	remoteCredential, remoteIsUsernamePassword := remoteGit.Credential().(*credentials.UsernamePassword)
	configuredCredential, configuredIsUsernamePassword := configuredGit.Credential().(*credentials.UsernamePassword)
	if !remoteIsUsernamePassword || !configuredIsUsernamePassword || configuredCredential.Password == nil {
		return
	}

	remoteCredential.Password = configuredCredential.Password
	remoteGit.SetCredential(remoteCredential)
}

func (r *projectResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state projectResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := projects.DeleteByID(r.Client, state.SpaceID.ValueString(), state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error deleting project", err.Error())
		return
	}

	resp.State.RemoveResource(ctx)
}

func (*projectResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// applyDeploymentSettings reads the project's deployment settings into newState. A version-controlled project keeps
// them in its Git repository, which can be unreachable (for example after its credentials expire). Then the values in
// known are kept and a warning is returned, so the rest of the project still refreshes. Any other failure is an error.
func (r *projectResource) applyDeploymentSettings(project *projects.Project, newState *projectResourceModel, known *projectResourceModel) diag.Diagnostics {
	diags := r.updateStateWithDeploymentSettings(project, newState, known)
	if !diags.HasError() || !project.IsVersionControlled {
		return diags
	}

	keepKnownDeploymentSettings(newState, known)

	var warnings diag.Diagnostics
	for _, d := range diags.Errors() {
		warnings.AddWarning(
			"Unable to read the project's deployment settings from Git",
			fmt.Sprintf("The last known deployment settings of project %s are kept. Check the project's Git repository and credentials can be reached. %s", project.GetID(), d.Detail()),
		)
	}
	return warnings
}

// keepKnownDeploymentSettings copies the deployment settings in known onto newState. On create, known is the plan,
// where unset values are still unknown; those keep the values the API returned.
func keepKnownDeploymentSettings(newState *projectResourceModel, known *projectResourceModel) {
	if !known.ConnectivityPolicy.IsUnknown() {
		newState.ConnectivityPolicy = known.ConnectivityPolicy
	}
	if !known.DefaultGuidedFailureMode.IsUnknown() {
		newState.DefaultGuidedFailureMode = known.DefaultGuidedFailureMode
	}
	if !known.DefaultToSkipIfAlreadyInstalled.IsUnknown() {
		newState.DefaultToSkipIfAlreadyInstalled = known.DefaultToSkipIfAlreadyInstalled
	}
	if !known.DeploymentChangesTemplate.IsUnknown() {
		newState.DeploymentChangesTemplate = known.DeploymentChangesTemplate
	}
	if !known.ReleaseNotesTemplate.IsUnknown() {
		newState.ReleaseNotesTemplate = known.ReleaseNotesTemplate
	}
	if !known.VersioningStrategy.IsUnknown() {
		newState.VersioningStrategy = known.VersioningStrategy
	}
}

func (r *projectResource) updateStateWithDeploymentSettings(project *projects.Project, newState *projectResourceModel, originalState *projectResourceModel) diag.Diagnostics {
	var diags diag.Diagnostics

	var gitRef string
	if project.IsVersionControlled {
		if gitSettings, ok := project.PersistenceSettings.(projects.GitPersistenceSettings); ok {
			gitRef = gitSettings.DefaultBranch()
		}
		if gitRef == "" {
			gitRef = "main"
		}
	}

	deploymentSettings, err := r.Client.Deployments.GetDeploymentSettings(project, gitRef)
	if err != nil {
		diags.AddError("error reading deployment settings", err.Error())
		return diags
	}

	// Update the state with the deployment settings
	if deploymentSettings.ConnectivityPolicy != nil && !originalState.ConnectivityPolicy.IsNull() {
		newState.ConnectivityPolicy = flattenConnectivityPolicy(deploymentSettings.ConnectivityPolicy)
	}
	newState.DefaultGuidedFailureMode = types.StringValue(string(deploymentSettings.DefaultGuidedFailureMode))
	newState.DefaultToSkipIfAlreadyInstalled = types.BoolValue(deploymentSettings.DefaultToSkipIfAlreadyInstalled)
	newState.DeploymentChangesTemplate = types.StringValue(deploymentSettings.DeploymentChangesTemplate)
	newState.ReleaseNotesTemplate = types.StringValue(deploymentSettings.ReleaseNotesTemplate)
	if deploymentSettings.VersioningStrategy != nil && !originalState.VersioningStrategy.IsNull() {
		newState.VersioningStrategy = flattenVersioningStrategy(deploymentSettings.VersioningStrategy)
	}

	return diags
}

func (r *projectResource) updateDeploymentSettingsForCaC(ctx context.Context, project *projects.Project, plan projectResourceModel) error {
	gitRef := ""
	if gitSettings, ok := project.PersistenceSettings.(projects.GitPersistenceSettings); ok {
		gitRef = gitSettings.DefaultBranch()
	}
	if gitRef == "" {
		gitRef = "main"
	}

	existing, err := r.Client.Deployments.GetDeploymentSettings(project, gitRef)
	if err != nil {
		return fmt.Errorf("error reading deployment settings: %w", err)
	}

	existing.DefaultGuidedFailureMode = core.GuidedFailureMode(plan.DefaultGuidedFailureMode.ValueString())
	existing.DefaultToSkipIfAlreadyInstalled = plan.DefaultToSkipIfAlreadyInstalled.ValueBool()
	existing.DeploymentChangesTemplate = plan.DeploymentChangesTemplate.ValueString()
	existing.ReleaseNotesTemplate = plan.ReleaseNotesTemplate.ValueString()

	// Only overwrite complex blocks when present in the plan; when absent,
	// preserve whatever the server already has.
	if !plan.ConnectivityPolicy.IsNull() {
		existing.ConnectivityPolicy = expandConnectivityPolicy(ctx, plan.ConnectivityPolicy)
	}
	if !plan.VersioningStrategy.IsNull() {
		existing.VersioningStrategy = expandVersioningStrategy(ctx, plan.VersioningStrategy)
	}

	_, err = services.ApiUpdate(r.Client.Deployments.GetClient(), existing, new(deployments.DeploymentSettings), existing.Links["Self"])
	if err != nil {
		return fmt.Errorf("error updating deployment settings: %w", err)
	}

	return nil
}

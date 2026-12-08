package octopusdeploy_framework

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/packages"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/projects"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithConfigValidators = &projectVersioningStrategyResource{}

type projectVersioningStrategyResource struct {
	*Config
}

func NewProjectVersioningStrategyResource() resource.Resource {
	return &projectVersioningStrategyResource{}
}

func (r *projectVersioningStrategyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.ProjectVersioningStrategyResourceName)
}

func (r *projectVersioningStrategyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.ProjectVersioningStrategySchema{}.GetResourceSchema()
}

func (r *projectVersioningStrategyResource) ConfigValidators(context.Context) []resource.ConfigValidator {
	return schemas.ProjectVersioningStrategySchema{}.GetResourceConfigValidators()
}

func (r *projectVersioningStrategyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *projectVersioningStrategyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.ProjectVersioningStrategyModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	internal.KeyedMutex.Lock(plan.ProjectID.ValueString())
	defer internal.KeyedMutex.Unlock(plan.ProjectID.ValueString())

	project, err := projects.GetByID(r.Client, plan.SpaceID.ValueString(), plan.ProjectID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to read associated project", err.Error())
		return
	}
	versioningStrategy, mappingDiags := mapStateToProjectVersioningStrategy(ctx, &plan)
	if mappingDiags.HasError() {
		resp.Diagnostics.Append(mappingDiags...)
		return
	}

	project.VersioningStrategy = versioningStrategy

	_, err = projects.Update(r.Client, project)
	if err != nil {
		resp.Diagnostics.AddError("Error updating associated project", err.Error())
		return
	}

	updatedProject, err := projects.GetByID(r.Client, plan.SpaceID.ValueString(), plan.ProjectID.ValueString())
	if err != nil {
		if apiError, ok := err.(*core.APIError); ok {
			if apiError.StatusCode == http.StatusNotFound {
				log.Printf("[INFO] associated project (%s) not found; deleting version strategy from state", plan.ProjectID.ValueString())
				resp.State.RemoveResource(ctx)
			} else {
				resp.Diagnostics.AddError("Failed to read associated project", err.Error())
			}
		} else {
			resp.Diagnostics.AddError("Failed to read associated project", err.Error())
		}
		return
	}

	if updatedProject.VersioningStrategy == nil {
		resp.Diagnostics.AddError("Versioning strategy not available", versioningStrategyMissingDetail(plan.ProjectID.ValueString()))
		return
	}
	mapProjectVersioningStrategyToState(updatedProject.VersioningStrategy, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *projectVersioningStrategyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.ProjectVersioningStrategyModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	project, err := projects.GetByID(r.Client, state.SpaceID.ValueString(), state.ProjectID.ValueString())
	if err != nil {
		if apiError, ok := err.(*core.APIError); ok && apiError.StatusCode == http.StatusNotFound {
			log.Printf("[INFO] associated project (%s) not found; deleting version strategy from state", state.ProjectID.ValueString())
			resp.State.RemoveResource(ctx)
		} else {
			resp.Diagnostics.AddError("Failed to read associated project", err.Error())
		}
		return
	}
	if project.VersioningStrategy == nil {
		// Version-controlled projects store the versioning strategy in Git, so the project resource returns none.
		// Keep the existing state rather than guessing.
		resp.Diagnostics.AddWarning("Versioning strategy not available", fmt.Sprintf("Project %s did not return a versioning strategy. Version-controlled projects store it in their Git repository; manage it with the octopusdeploy_project versioning_strategy attribute instead.", state.ProjectID.ValueString()))
		resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
		return
	}
	mapProjectVersioningStrategyToState(project.VersioningStrategy, &state)

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *projectVersioningStrategyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan schemas.ProjectVersioningStrategyModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	internal.KeyedMutex.Lock(plan.ProjectID.ValueString())
	defer internal.KeyedMutex.Unlock(plan.ProjectID.ValueString())

	existingProject, err := projects.GetByID(r.Client, plan.SpaceID.ValueString(), plan.ProjectID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error retrieving associated project", err.Error())
		return
	}

	versioningStrategy, mappingDiags := mapStateToProjectVersioningStrategy(ctx, &plan)
	if mappingDiags.HasError() {
		resp.Diagnostics.Append(mappingDiags...)
		return
	}
	existingProject.VersioningStrategy = versioningStrategy

	_, err = projects.Update(r.Client, existingProject)
	if err != nil {
		resp.Diagnostics.AddError("Error updating associated project", err.Error())
		return
	}

	updatedProject, err := projects.GetByID(r.Client, plan.SpaceID.ValueString(), plan.ProjectID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error retrieving associated project", err.Error())
		return
	}

	if updatedProject.VersioningStrategy == nil {
		resp.Diagnostics.AddError("Versioning strategy not available", versioningStrategyMissingDetail(plan.ProjectID.ValueString()))
		return
	}
	mapProjectVersioningStrategyToState(updatedProject.VersioningStrategy, &plan)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *projectVersioningStrategyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.ProjectVersioningStrategyModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	internal.KeyedMutex.Lock(state.ProjectID.ValueString())
	defer internal.KeyedMutex.Unlock(state.ProjectID.ValueString())

	project, err := projects.GetByID(r.Client, state.SpaceID.ValueString(), state.ProjectID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error retrieving project", err.Error())
		return
	}

	project.VersioningStrategy = &projects.VersioningStrategy{}
	_, err = projects.Update(r.Client, project)
	if err != nil {
		resp.Diagnostics.AddError("Error updating project to remove versioning strategy", err.Error())
		return
	}

	resp.State.RemoveResource(ctx)
}

func mapStateToProjectVersioningStrategy(ctx context.Context, state *schemas.ProjectVersioningStrategyModel) (*projects.VersioningStrategy, diag.Diagnostics) {
	projectVersioningStrategy := &projects.VersioningStrategy{}
	diags := diag.Diagnostics{}

	if !(state.Template.IsNull()) {
		projectVersioningStrategy.Template = state.Template.ValueString()
	}
	if !(state.DonorPackageStepID.IsNull()) {
		projectVersioningStrategy.DonorPackageStepID = state.DonorPackageStepID.ValueStringPointer()
	}

	if !state.DonorPackage.IsNull() && !state.DonorPackage.IsUnknown() {
		donorPackage := schemas.DonorPackageModel{}
		diags.Append(state.DonorPackage.As(ctx, &donorPackage, basetypes.ObjectAsOptions{})...)
		if diags.HasError() {
			return projectVersioningStrategy, diags
		}

		projectVersioningStrategy.DonorPackage = &packages.DeploymentActionPackage{
			DeploymentAction: donorPackage.DeploymentAction.ValueString(),
			PackageReference: donorPackage.PackageReference.ValueString(),
		}
	}

	return projectVersioningStrategy, diags
}

func mapProjectVersioningStrategyToState(versioningStrategy *projects.VersioningStrategy, state *schemas.ProjectVersioningStrategyModel) {
	if versioningStrategy.DonorPackageStepID != nil {
		state.DonorPackageStepID = types.StringValue(*versioningStrategy.DonorPackageStepID)
	} else {
		state.DonorPackageStepID = types.StringNull()
	}

	// Template and Donor Package are mutually exclusive options. We won't always have DonorPackage information.
	state.Template = types.StringValue(versioningStrategy.Template)

	if versioningStrategy.DonorPackage != nil {
		state.DonorPackage = types.ObjectValueMust(
			schemas.ProjectVersioningStrategyDonorPackageAttributeTypes(),
			map[string]attr.Value{
				"deployment_action": types.StringValue(versioningStrategy.DonorPackage.DeploymentAction),
				"package_reference": types.StringValue(versioningStrategy.DonorPackage.PackageReference),
			},
		)
	} else {
		state.DonorPackage = types.ObjectNull(schemas.ProjectVersioningStrategyDonorPackageAttributeTypes())
	}
}

func versioningStrategyMissingDetail(projectID string) string {
	return fmt.Sprintf("Project %s did not return a versioning strategy after the update. Version-controlled projects store the versioning strategy in their Git repository; manage it with the octopusdeploy_project versioning_strategy attribute instead.", projectID)
}

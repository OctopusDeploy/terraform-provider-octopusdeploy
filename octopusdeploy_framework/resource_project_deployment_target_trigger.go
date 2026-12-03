package octopusdeploy_framework

import (
	"context"
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/actions"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/filters"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/projects"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/triggers"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

type projectDeploymentTargetTriggerResource struct {
	*Config
}

func NewProjectDeploymentTargetTriggerResource() resource.Resource {
	return &projectDeploymentTargetTriggerResource{}
}

var _ resource.ResourceWithImportState = &projectDeploymentTargetTriggerResource{}

func (r *projectDeploymentTargetTriggerResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("project_deployment_target_trigger")
}

func (r *projectDeploymentTargetTriggerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.ProjectDeploymentTargetTriggerSchema{}.GetResourceSchema()
}

func (r *projectDeploymentTargetTriggerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *projectDeploymentTargetTriggerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// The resource has no space_id attribute, so it uses the provider's space, as the SDK resource did.
func (r *projectDeploymentTargetTriggerResource) buildTrigger(data *schemas.ProjectDeploymentTargetTriggerResourceModel) (*triggers.ProjectTrigger, error) {
	action := actions.NewAutoDeployAction(data.ShouldRedeploy.ValueBool())
	filter := filters.NewDeploymentTargetFilter(
		util.ExpandStringList(data.EnvironmentIDs),
		util.ExpandStringList(data.EventCategories),
		util.ExpandStringList(data.EventGroups),
		util.ExpandStringList(data.Roles),
	)

	project, err := projects.GetByID(r.Client, r.Client.GetSpaceID(), data.ProjectID.ValueString())
	if err != nil {
		return nil, err
	}

	return triggers.NewProjectTrigger(data.Name.ValueString(), "", false, project, action, filter), nil
}

func (r *projectDeploymentTargetTriggerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data schemas.ProjectDeploymentTargetTriggerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, fmt.Sprintf("creating project deployment target trigger: %s", data.Name.ValueString()))

	projectTrigger, err := r.buildTrigger(&data)
	if err != nil {
		resp.Diagnostics.AddError("unable to create project deployment target trigger", err.Error())
		return
	}

	createdTrigger, err := triggers.Add(r.Client, projectTrigger)
	if err != nil {
		resp.Diagnostics.AddError("unable to create project deployment target trigger", err.Error())
		return
	}

	data.ID = types.StringValue(createdTrigger.GetID())

	tflog.Info(ctx, fmt.Sprintf("project deployment target trigger created (%s)", data.ID.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *projectDeploymentTargetTriggerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data schemas.ProjectDeploymentTargetTriggerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	projectTrigger, err := triggers.GetById(r.Client, r.Client.GetSpaceID(), data.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, data, err, "project deployment target trigger"); err != nil {
			resp.Diagnostics.AddError("unable to load project deployment target trigger", err.Error())
		}
		return
	}

	action, ok := projectTrigger.Action.(*actions.AutoDeployAction)
	if !ok {
		resp.Diagnostics.AddError("unable to load project deployment target trigger", fmt.Sprintf("trigger %s does not have an auto deploy action", projectTrigger.GetID()))
		return
	}
	filter, ok := projectTrigger.Filter.(*filters.DeploymentTargetFilter)
	if !ok {
		resp.Diagnostics.AddError("unable to load project deployment target trigger", fmt.Sprintf("trigger %s does not have a deployment target filter", projectTrigger.GetID()))
		return
	}

	// project_id accepts a project slug and a trigger cannot move to another project, so a configured value is
	// kept. It is read from the server only when unset, as on import.
	if data.ProjectID.IsNull() || data.ProjectID.IsUnknown() || data.ProjectID.ValueString() == "" {
		data.ProjectID = types.StringValue(projectTrigger.ProjectID)
	}
	data.ID = types.StringValue(projectTrigger.GetID())
	data.Name = types.StringValue(projectTrigger.Name)
	data.ShouldRedeploy = types.BoolValue(action.ShouldRedeploy)
	data.EventGroups = flattenOptionalStringList(filter.EventGroups, data.EventGroups)
	data.EventCategories = flattenOptionalStringList(filter.EventCategories, data.EventCategories)
	data.Roles = flattenOptionalStringList(filter.Roles, data.Roles)
	data.EnvironmentIDs = flattenOptionalStringList(filter.Environments, data.EnvironmentIDs)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *projectDeploymentTargetTriggerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state schemas.ProjectDeploymentTargetTriggerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, fmt.Sprintf("updating project deployment target trigger (%s)", state.ID.ValueString()))

	projectTrigger, err := r.buildTrigger(&data)
	if err != nil {
		resp.Diagnostics.AddError("unable to update project deployment target trigger", err.Error())
		return
	}
	projectTrigger.ID = state.ID.ValueString()

	updatedTrigger, err := triggers.Update(r.Client, projectTrigger)
	if err != nil {
		resp.Diagnostics.AddError("unable to update project deployment target trigger", err.Error())
		return
	}

	data.ID = types.StringValue(updatedTrigger.GetID())

	tflog.Info(ctx, fmt.Sprintf("project deployment target trigger updated (%s)", data.ID.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *projectDeploymentTargetTriggerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data schemas.ProjectDeploymentTargetTriggerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := triggers.DeleteById(r.Client, r.Client.GetSpaceID(), data.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete project deployment target trigger", err.Error())
	}
}

// flattenOptionalStringList maps an API string slice to an optional list attribute. The API does not distinguish an
// empty list from no list, so an empty result stays an empty list only when the prior value was an empty list.
func flattenOptionalStringList(values []string, prior types.List) types.List {
	if len(values) == 0 {
		if !prior.IsNull() && !prior.IsUnknown() && len(prior.Elements()) == 0 {
			return types.ListValueMust(types.StringType, []attr.Value{})
		}
		return types.ListNull(types.StringType)
	}
	return types.ListValueMust(types.StringType, util.ToValueSlice(values))
}

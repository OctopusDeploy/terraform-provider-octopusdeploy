package octopusdeploy_framework

import (
	"context"
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/actions"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/filters"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/packages"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/projects"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/triggers"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

type externalFeedCreateReleaseTriggerResource struct {
	*Config
}

func NewExternalFeedCreateReleaseTriggerResource() resource.Resource {
	return &externalFeedCreateReleaseTriggerResource{}
}

var _ resource.ResourceWithImportState = &externalFeedCreateReleaseTriggerResource{}

func (r *externalFeedCreateReleaseTriggerResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("external_feed_create_release_trigger")
}

func (r *externalFeedCreateReleaseTriggerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.ExternalFeedCreateReleaseTriggerSchema{}.GetResourceSchema()
}

func (r *externalFeedCreateReleaseTriggerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *externalFeedCreateReleaseTriggerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *externalFeedCreateReleaseTriggerResource) buildTrigger(data *schemas.ExternalFeedCreateReleaseTriggerResourceModel) (*triggers.ProjectTrigger, error) {
	feedPackages := []packages.DeploymentActionSlugPackage{}
	for _, p := range data.Package {
		feedPackages = append(feedPackages, packages.DeploymentActionSlugPackage{
			DeploymentActionSlug: p.DeploymentActionSlug.ValueString(),
			PackageReference:     p.PackageReference.ValueString(),
		})
	}
	for _, p := range data.PrimaryPackage {
		feedPackages = append(feedPackages, packages.DeploymentActionSlugPackage{
			DeploymentActionSlug: p.DeploymentActionSlug.ValueString(),
		})
	}

	action := actions.NewCreateReleaseAction(data.ChannelID.ValueString())
	filter := filters.NewFeedTriggerFilter(feedPackages)

	project, err := projects.GetByID(r.Client, data.SpaceID.ValueString(), data.ProjectID.ValueString())
	if err != nil {
		return nil, err
	}

	return triggers.NewProjectTrigger(data.Name.ValueString(), "", data.IsDisabled.ValueBool(), project, action, filter), nil
}

func (r *externalFeedCreateReleaseTriggerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data schemas.ExternalFeedCreateReleaseTriggerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, fmt.Sprintf("creating external feed create release trigger: %s", data.Name.ValueString()))

	projectTrigger, err := r.buildTrigger(&data)
	if err != nil {
		resp.Diagnostics.AddError("unable to create external feed create release trigger", err.Error())
		return
	}

	createdTrigger, err := triggers.Add(r.Client, projectTrigger)
	if err != nil {
		resp.Diagnostics.AddError("unable to create external feed create release trigger", err.Error())
		return
	}

	data.ID = types.StringValue(createdTrigger.GetID())

	tflog.Info(ctx, fmt.Sprintf("external feed create release trigger created (%s)", data.ID.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *externalFeedCreateReleaseTriggerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data schemas.ExternalFeedCreateReleaseTriggerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	projectTrigger, err := triggers.GetById(r.Client, data.SpaceID.ValueString(), data.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, data, err, "external feed create release trigger"); err != nil {
			resp.Diagnostics.AddError("unable to load external feed create release trigger", err.Error())
		}
		return
	}

	action, ok := projectTrigger.Action.(*actions.CreateReleaseAction)
	if !ok {
		resp.Diagnostics.AddError("unable to load external feed create release trigger", fmt.Sprintf("trigger %s does not have a create release action", projectTrigger.GetID()))
		return
	}
	filter, ok := projectTrigger.Filter.(*filters.FeedTriggerFilter)
	if !ok {
		resp.Diagnostics.AddError("unable to load external feed create release trigger", fmt.Sprintf("trigger %s does not have a feed filter", projectTrigger.GetID()))
		return
	}

	data.ID = types.StringValue(projectTrigger.GetID())
	data.Name = types.StringValue(projectTrigger.Name)
	// Like the SDK resource, space_id is read back even when it is not configured.
	data.SpaceID = types.StringValue(projectTrigger.SpaceID)
	data.ProjectID = types.StringValue(projectTrigger.ProjectID)
	data.IsDisabled = types.BoolValue(projectTrigger.IsDisabled)
	data.ChannelID = types.StringValue(action.ChannelID)

	// Packages with a package reference are package blocks, the others are primary_package blocks.
	data.Package = []schemas.ExternalFeedCreateReleaseTriggerPackageModel{}
	data.PrimaryPackage = []schemas.ExternalFeedCreateReleaseTriggerPrimaryPackageModel{}
	for _, p := range filter.Packages {
		if p.PackageReference != "" {
			data.Package = append(data.Package, schemas.ExternalFeedCreateReleaseTriggerPackageModel{
				DeploymentActionSlug: types.StringValue(p.DeploymentActionSlug),
				PackageReference:     types.StringValue(p.PackageReference),
			})
		} else {
			data.PrimaryPackage = append(data.PrimaryPackage, schemas.ExternalFeedCreateReleaseTriggerPrimaryPackageModel{
				DeploymentActionSlug: types.StringValue(p.DeploymentActionSlug),
			})
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *externalFeedCreateReleaseTriggerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, state schemas.ExternalFeedCreateReleaseTriggerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Info(ctx, fmt.Sprintf("updating external feed create release trigger (%s)", state.ID.ValueString()))

	projectTrigger, err := r.buildTrigger(&data)
	if err != nil {
		resp.Diagnostics.AddError("unable to update external feed create release trigger", err.Error())
		return
	}
	projectTrigger.ID = state.ID.ValueString()

	updatedTrigger, err := triggers.Update(r.Client, projectTrigger)
	if err != nil {
		resp.Diagnostics.AddError("unable to update external feed create release trigger", err.Error())
		return
	}

	data.ID = types.StringValue(updatedTrigger.GetID())

	tflog.Info(ctx, fmt.Sprintf("external feed create release trigger updated (%s)", data.ID.ValueString()))
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *externalFeedCreateReleaseTriggerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data schemas.ExternalFeedCreateReleaseTriggerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := triggers.DeleteById(r.Client, data.SpaceID.ValueString(), data.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete external feed create release trigger", err.Error())
	}
}

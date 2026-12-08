package octopusdeploy_framework

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprojecttemplates"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

var _ resource.ResourceWithImportState = &platformHubProjectTemplateLifecycleResource{}

type platformHubProjectTemplateLifecycleResource struct {
	*Config
}

func NewPlatformHubProjectTemplateLifecycleResource() resource.Resource {
	return &platformHubProjectTemplateLifecycleResource{}
}

func (r *platformHubProjectTemplateLifecycleResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.PlatformHubProjectTemplateLifecycleResourceName)
}

func (r *platformHubProjectTemplateLifecycleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.PlatformHubProjectTemplateLifecycleSchema{}.GetResourceSchema()
}

func (r *platformHubProjectTemplateLifecycleResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
	if r.Config != nil {
		resp.Diagnostics.Append(r.Config.EnsureResourceCompatibilityByFeature(schemas.PlatformHubProjectTemplateLifecycleResourceName, schemas.ProjectTemplateLifecyclesFeatureToggle)...)
	}
}

func (r *platformHubProjectTemplateLifecycleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importPlatformHubProjectTemplateChild(ctx, req, resp, "a Platform Hub project template lifecycle")
}

func (r *platformHubProjectTemplateLifecycleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.PlatformHubProjectTemplateLifecycleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	lifecycle, diags := platformHubProjectTemplateLifecycleFromModel(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	defer lockPlatformHubBranch(plan.GitRef.ValueString())()
	created, err := platformhubprojecttemplates.AddLifecycle(r.Client, lifecycle, plan.ChangeDescription.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error creating Platform Hub project template lifecycle", platformHubGitWriteError(plan.GitRef.ValueString(), err))
		return
	}

	resp.Diagnostics.Append(setPlatformHubProjectTemplateLifecycle(&plan, created)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubProjectTemplateLifecycleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.PlatformHubProjectTemplateLifecycleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	lifecycle, err := platformhubprojecttemplates.GetLifecycle(r.Client, state.GitRef.ValueString(), state.TemplateSlug.ValueString(), state.Slug.ValueString())
	if err != nil {
		if !platformHubReadNotFound(ctx, resp, err, fmt.Sprintf("Lifecycle %q of project template %q on %q", state.Slug.ValueString(), state.TemplateSlug.ValueString(), state.GitRef.ValueString())) {
			resp.Diagnostics.AddError("Error reading Platform Hub project template lifecycle", err.Error())
		}
		return
	}

	resp.Diagnostics.Append(setPlatformHubProjectTemplateLifecycle(&state, lifecycle)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *platformHubProjectTemplateLifecycleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.PlatformHubProjectTemplateLifecycleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.Slug = state.Slug
	unchanged := plan
	unchanged.ChangeDescription = state.ChangeDescription
	// Another branch replaces the resource, so git_ref can only differ here in how the same branch is written.
	unchanged.GitRef = state.GitRef
	unchanged.ID = state.ID
	if reflect.DeepEqual(unchanged, state) {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		return
	}

	lifecycle, diags := platformHubProjectTemplateLifecycleFromModel(ctx, plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	defer lockPlatformHubBranch(plan.GitRef.ValueString())()
	updated, err := platformhubprojecttemplates.UpdateLifecycle(r.Client, lifecycle, plan.ChangeDescription.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error updating Platform Hub project template lifecycle", platformHubGitWriteError(plan.GitRef.ValueString(), err))
		return
	}

	resp.Diagnostics.Append(setPlatformHubProjectTemplateLifecycle(&plan, updated)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubProjectTemplateLifecycleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.PlatformHubProjectTemplateLifecycleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gitRef := state.GitRef.ValueString()
	defer lockPlatformHubBranch(gitRef)()
	err := platformhubprojecttemplates.DeleteLifecycle(r.Client, gitRef, state.TemplateSlug.ValueString(), state.Slug.ValueString(), "")
	switch {
	case err == nil || isNotFound(err):
	case strings.Contains(err.Error(), "cannot delete the default lifecycle"):
		// The template refers to the lifecycle, and is destroyed after it, so leave it to go with the template.
		resp.Diagnostics.AddWarning("Platform Hub project template lifecycle removed from Terraform state only",
			fmt.Sprintf("Lifecycle %q is the lifecycle of project template %q, so Octopus will not delete it. It stays on %q until the template's lifecycle_slug "+
				"changes or the template is deleted.\n\n%s", state.Slug.ValueString(), state.TemplateSlug.ValueString(), gitRef, err.Error()))
	default:
		resp.Diagnostics.AddError("Error deleting Platform Hub project template lifecycle", platformHubGitWriteError(gitRef, err))
	}
}

func platformHubProjectTemplateLifecycleFromModel(ctx context.Context, model schemas.PlatformHubProjectTemplateLifecycleModel) (*platformhubprojecttemplates.Lifecycle, diag.Diagnostics) {
	var diags diag.Diagnostics
	lifecycle := &platformhubprojecttemplates.Lifecycle{
		ProjectTemplateSlug: model.TemplateSlug.ValueString(),
		GitRef:              model.GitRef.ValueString(),
		Name:                model.Name.ValueString(),
		Description:         model.Description.ValueString(),
		Phases:              []*platformhubprojecttemplates.Phase{},
	}
	if !model.Slug.IsUnknown() && !model.Slug.IsNull() {
		lifecycle.Slug = model.Slug.ValueString()
	}

	var retentionDiags diag.Diagnostics
	lifecycle.ReleaseRetentionPolicy, retentionDiags = platformHubRetentionPolicyFromModel(ctx, model.ReleaseRetentionPolicy)
	diags.Append(retentionDiags...)
	lifecycle.TentacleRetentionPolicy, retentionDiags = platformHubRetentionPolicyFromModel(ctx, model.TentacleRetentionPolicy)
	diags.Append(retentionDiags...)

	for _, phase := range model.Phases {
		var automatic, manual []string
		diags.Append(phase.AutomaticEnvironments.ElementsAs(ctx, &automatic, false)...)
		diags.Append(phase.ManualEnvironments.ElementsAs(ctx, &manual, false)...)
		lifecycle.Phases = append(lifecycle.Phases, &platformhubprojecttemplates.Phase{
			Name:                               phase.Name.ValueString(),
			AutomaticEnvironments:              automatic,
			ManualEnvironments:                 manual,
			MinimumEnvironmentsBeforePromotion: int32(phase.MinimumEnvironmentsBeforePromotion.ValueInt64()),
			IsOptionalPhase:                    phase.IsOptionalPhase.ValueBool(),
			IsPriorityPhase:                    phase.IsPriorityPhase.ValueBool(),
		})
	}
	return lifecycle, diags
}

func setPlatformHubProjectTemplateLifecycle(model *schemas.PlatformHubProjectTemplateLifecycleModel, lifecycle *platformhubprojecttemplates.Lifecycle) diag.Diagnostics {
	var diags diag.Diagnostics
	if model.GitRef.IsNull() || !platformHubGitRefsEqual(model.GitRef.ValueString(), lifecycle.GitRef) {
		model.GitRef = types.StringValue(lifecycle.GitRef)
	}
	model.Slug = types.StringValue(lifecycle.Slug)
	model.ID = types.StringValue(platformHubGitID(model.GitRef.ValueString(), model.TemplateSlug.ValueString(), lifecycle.Slug))
	model.Name = types.StringValue(lifecycle.Name)
	model.Description = types.StringValue(lifecycle.Description)

	var retentionDiags diag.Diagnostics
	model.ReleaseRetentionPolicy, retentionDiags = platformHubRetentionPolicyToModel(lifecycle.ReleaseRetentionPolicy)
	diags.Append(retentionDiags...)
	model.TentacleRetentionPolicy, retentionDiags = platformHubRetentionPolicyToModel(lifecycle.TentacleRetentionPolicy)
	diags.Append(retentionDiags...)

	// A lifecycle configured without phases reads back an empty list, which is the same.
	if len(lifecycle.Phases) == 0 && model.Phases == nil {
		return diags
	}
	phases := make([]schemas.PlatformHubProjectTemplateLifecyclePhaseModel, 0, len(lifecycle.Phases))
	for _, phase := range lifecycle.Phases {
		if phase == nil {
			continue
		}
		phases = append(phases, schemas.PlatformHubProjectTemplateLifecyclePhaseModel{
			Name:                               types.StringValue(phase.Name),
			AutomaticEnvironments:              util.FlattenStringList(phase.AutomaticEnvironments),
			ManualEnvironments:                 util.FlattenStringList(phase.ManualEnvironments),
			MinimumEnvironmentsBeforePromotion: types.Int64Value(int64(phase.MinimumEnvironmentsBeforePromotion)),
			IsOptionalPhase:                    types.BoolValue(phase.IsOptionalPhase),
			IsPriorityPhase:                    types.BoolValue(phase.IsPriorityPhase),
		})
	}
	model.Phases = phases
	return diags
}

func platformHubRetentionPolicyFromModel(ctx context.Context, value types.Object) (*core.RetentionPeriod, diag.Diagnostics) {
	if value.IsNull() || value.IsUnknown() {
		return nil, nil
	}
	var model schemas.PlatformHubRetentionPolicyModel
	diags := value.As(ctx, &model, basetypes.ObjectAsOptions{})
	return &core.RetentionPeriod{
		ShouldKeepForever: model.ShouldKeepForever.ValueBool(),
		QuantityToKeep:    int32(model.QuantityToKeep.ValueInt64()),
		Unit:              model.Unit.ValueString(),
	}, diags
}

func platformHubRetentionPolicyToModel(period *core.RetentionPeriod) (types.Object, diag.Diagnostics) {
	attributeTypes := schemas.PlatformHubRetentionPolicyAttributeTypes()
	if period == nil {
		return types.ObjectNull(attributeTypes), nil
	}
	unit := period.Unit
	if unit == "" {
		unit = "Items"
	}
	return types.ObjectValue(attributeTypes, map[string]attr.Value{
		"should_keep_forever": types.BoolValue(period.ShouldKeepForever),
		"quantity_to_keep":    types.Int64Value(int64(period.QuantityToKeep)),
		"unit":                types.StringValue(unit),
	})
}

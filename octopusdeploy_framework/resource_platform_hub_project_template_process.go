package octopusdeploy_framework

import (
	"context"
	"fmt"
	"reflect"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprocesstemplates"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprojecttemplates"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &platformHubProjectTemplateProcessResource{}
var _ resource.ResourceWithModifyPlan = &platformHubProjectTemplateProcessResource{}

type platformHubProjectTemplateProcessResource struct {
	*Config
}

func NewPlatformHubProjectTemplateProcessResource() resource.Resource {
	return &platformHubProjectTemplateProcessResource{}
}

func (r *platformHubProjectTemplateProcessResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.PlatformHubProjectTemplateProcessResourceName)
}

func (r *platformHubProjectTemplateProcessResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.PlatformHubProjectTemplateProcessSchema{}.GetResourceSchema()
}

func (r *platformHubProjectTemplateProcessResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *platformHubProjectTemplateProcessResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importPlatformHubProjectTemplatePart(ctx, req, resp, "the deployment process of a Platform Hub project template")
}

// ModifyPlan rejects slots on servers without the feature toggle that lets templates have them.
func (r *platformHubProjectTemplateProcessResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || r.Config == nil || r.Config.FeatureToggleEnabled(schemas.FlexibleProjectTemplatesFeatureToggle) {
		return
	}

	var config schemas.PlatformHubProjectTemplateProcessModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	for i, element := range config.Elements {
		if element.Slot != nil {
			resp.Diagnostics.AddAttributeError(path.Root("elements").AtListIndex(i).AtName("slot"), "Feature toggle needed",
				fmt.Sprintf("Octopus only accepts slots in a project template process when the %q feature toggle is on.", schemas.FlexibleProjectTemplatesFeatureToggle))
		}
	}
}

func (r *platformHubProjectTemplateProcessResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.PlatformHubProjectTemplateProcessModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(r.write(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubProjectTemplateProcessResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.PlatformHubProjectTemplateProcessModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	process, err := platformhubprojecttemplates.GetDeploymentProcess(r.Client, state.GitRef.ValueString(), state.TemplateSlug.ValueString())
	if err != nil {
		if !platformHubReadNotFound(ctx, resp, err, fmt.Sprintf("The deployment process of project template %q on %q", state.TemplateSlug.ValueString(), state.GitRef.ValueString())) {
			resp.Diagnostics.AddError("Error reading the deployment process of Platform Hub project template", err.Error())
		}
		return
	}

	state.ID = types.StringValue(platformHubGitID(state.GitRef.ValueString(), state.TemplateSlug.ValueString()))
	elements, diags := platformHubProjectTemplateElementsToModel(process.Steps, state.Elements)
	resp.Diagnostics.Append(diags...)
	state.Elements = elements
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *platformHubProjectTemplateProcessResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.PlatformHubProjectTemplateProcessModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// A change to change_description alone has nothing to commit.
	unchanged := plan
	unchanged.ChangeDescription = state.ChangeDescription
	// Another branch replaces the resource, so git_ref can only differ here in how the same branch is written.
	unchanged.GitRef = state.GitRef
	unchanged.ID = state.ID
	unchanged.Elements = platformHubProcessElementsWithKnownSlotSlugs(plan.Elements, state.Elements)
	if reflect.DeepEqual(unchanged, state) {
		unchanged.ChangeDescription = plan.ChangeDescription
		unchanged.GitRef = plan.GitRef
		unchanged.ID = plan.ID
		resp.Diagnostics.Append(resp.State.Set(ctx, &unchanged)...)
		return
	}

	resp.Diagnostics.Append(r.write(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubProjectTemplateProcessResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.PlatformHubProjectTemplateProcessModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gitRef := state.GitRef.ValueString()
	defer lockPlatformHubBranch(gitRef)()
	_, err := platformhubprojecttemplates.UpdateDeploymentProcess(r.Client, &platformhubprojecttemplates.DeploymentProcess{
		ProjectTemplateSlug: state.TemplateSlug.ValueString(),
		GitRef:              gitRef,
		Steps:               []*platformhubprojecttemplates.ProcessElement{},
	}, "")
	if err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Error emptying the deployment process of Platform Hub project template", platformHubGitWriteError(gitRef, err))
	}
}

func (r *platformHubProjectTemplateProcessResource) write(ctx context.Context, plan *schemas.PlatformHubProjectTemplateProcessModel) diag.Diagnostics {
	defer lockPlatformHubBranch(plan.GitRef.ValueString())()
	elements, diags := platformHubProjectTemplateElementsFromModel(ctx, plan.Elements)
	if diags.HasError() {
		return diags
	}

	gitRef := plan.GitRef.ValueString()
	process, err := platformhubprojecttemplates.UpdateDeploymentProcess(r.Client, &platformhubprojecttemplates.DeploymentProcess{
		ProjectTemplateSlug: plan.TemplateSlug.ValueString(),
		GitRef:              gitRef,
		Steps:               elements,
	}, plan.ChangeDescription.ValueString())
	if err != nil {
		diags.AddError("Error writing the deployment process of Platform Hub project template", platformHubGitWriteError(gitRef, err))
		return diags
	}

	plan.ID = types.StringValue(platformHubGitID(gitRef, plan.TemplateSlug.ValueString()))
	models, modelDiags := platformHubProjectTemplateElementsToModel(process.Steps, plan.Elements)
	diags.Append(modelDiags...)
	plan.Elements = models
	return diags
}

func platformHubProjectTemplateElementsFromModel(ctx context.Context, models []schemas.PlatformHubProjectTemplateProcessElementModel) ([]*platformhubprojecttemplates.ProcessElement, diag.Diagnostics) {
	var diags diag.Diagnostics
	elements := make([]*platformhubprojecttemplates.ProcessElement, 0, len(models))
	for _, model := range models {
		if model.Slot != nil {
			slug := ""
			if !model.Slot.Slug.IsUnknown() && !model.Slot.Slug.IsNull() {
				slug = model.Slot.Slug.ValueString()
			}
			elements = append(elements, platformhubprojecttemplates.NewSlotElement(model.Slot.Name.ValueString(), slug, model.Slot.Description.ValueString()))
			continue
		}
		if model.Step == nil {
			diags.AddError("Process element without a step or slot", "Each element of elements must set either step or slot.")
			return nil, diags
		}
		steps, stepDiags := platformHubProcessTemplateStepsFromModel(ctx, []schemas.PlatformHubProcessTemplateStepModel{*model.Step})
		diags.Append(stepDiags...)
		if diags.HasError() {
			return nil, diags
		}
		elements = append(elements, platformhubprojecttemplates.NewStepElement(steps[0]))
	}
	return elements, diags
}

// platformHubProjectTemplateElementsToModel maps the server's process. prior supplies the casing of execution properties.
func platformHubProjectTemplateElementsToModel(elements []*platformhubprojecttemplates.ProcessElement, prior []schemas.PlatformHubProjectTemplateProcessElementModel) ([]schemas.PlatformHubProjectTemplateProcessElementModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	priorSteps := make([]schemas.PlatformHubProcessTemplateStepModel, 0, len(prior))
	for _, element := range prior {
		if element.Step != nil {
			priorSteps = append(priorSteps, *element.Step)
		}
	}

	models := make([]schemas.PlatformHubProjectTemplateProcessElementModel, 0, len(elements))
	for _, element := range elements {
		if element == nil {
			continue
		}
		if element.IsSlot() {
			models = append(models, schemas.PlatformHubProjectTemplateProcessElementModel{Slot: &schemas.PlatformHubProjectTemplateSlotModel{
				Name:        types.StringValue(element.Name),
				Slug:        types.StringValue(platformHubSlotSlug(element)),
				Description: types.StringValue(element.Description),
			}})
			continue
		}

		step := element.Step
		steps, stepDiags := platformHubProcessTemplateStepsToModel([]*platformhubprocesstemplates.Step{&step}, priorSteps)
		diags.Append(stepDiags...)
		if len(steps) == 1 {
			models = append(models, schemas.PlatformHubProjectTemplateProcessElementModel{Step: &steps[0]})
		}
	}
	return models, diags
}

// platformHubSlotSlug returns a slot's slug. The server returns it as the slot's ID.
func platformHubSlotSlug(element *platformhubprojecttemplates.ProcessElement) string {
	if element.Slug != "" {
		return element.Slug
	}
	return element.GetID()
}

// importPlatformHubProjectTemplatePart imports a resource identified by <git_ref>:<template_slug>.
func importPlatformHubProjectTemplatePart(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse, what string) {
	parts, ok := splitPlatformHubImportID(req.ID, 2)
	if !ok {
		resp.Diagnostics.AddError("Unexpected import identifier",
			fmt.Sprintf("Import %s with <git_ref>:<template_slug>, such as main:my-template. Got %q.", what, req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("git_ref"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("template_slug"), parts[1])...)
}

// platformHubProcessElementsWithKnownSlotSlugs copies the planned elements, giving a slot whose slug is unknown the slug of
// the slot at the same position in state when the two slots are otherwise the same. Octopus makes a slot's slug from its
// name when it is not set, so the plan cannot know it, but an unchanged slot keeps the slug it has. Without this, every
// plan with a slot whose slug is not set would look like a change to the process.
func platformHubProcessElementsWithKnownSlotSlugs(planned, prior []schemas.PlatformHubProjectTemplateProcessElementModel) []schemas.PlatformHubProjectTemplateProcessElementModel {
	if planned == nil {
		return nil
	}
	elements := make([]schemas.PlatformHubProjectTemplateProcessElementModel, len(planned))
	copy(elements, planned)
	for i, element := range elements {
		if element.Slot == nil || !element.Slot.Slug.IsUnknown() || i >= len(prior) || prior[i].Slot == nil {
			continue
		}
		previous := prior[i].Slot
		if element.Slot.Name.Equal(previous.Name) && element.Slot.Description.Equal(previous.Description) {
			slot := *element.Slot
			slot.Slug = previous.Slug
			elements[i].Slot = &slot
		}
	}
	return elements
}

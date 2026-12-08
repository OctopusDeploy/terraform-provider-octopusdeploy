package octopusdeploy_framework

import (
	"context"
	"fmt"
	"reflect"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprojecttemplates"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &platformHubProjectTemplateParametersResource{}

type platformHubProjectTemplateParametersResource struct {
	*Config
}

func NewPlatformHubProjectTemplateParametersResource() resource.Resource {
	return &platformHubProjectTemplateParametersResource{}
}

func (r *platformHubProjectTemplateParametersResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.PlatformHubProjectTemplateParametersResourceName)
}

func (r *platformHubProjectTemplateParametersResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.PlatformHubProjectTemplateParametersSchema{}.GetResourceSchema()
}

func (r *platformHubProjectTemplateParametersResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *platformHubProjectTemplateParametersResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importPlatformHubProjectTemplatePart(ctx, req, resp, "the parameters of a Platform Hub project template")
}

func (r *platformHubProjectTemplateParametersResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.PlatformHubProjectTemplateParametersModel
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

func (r *platformHubProjectTemplateParametersResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.PlatformHubProjectTemplateParametersModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parameterSet, err := platformhubprojecttemplates.GetParameterSet(r.Client, state.GitRef.ValueString(), state.TemplateSlug.ValueString())
	if err != nil {
		if !platformHubReadNotFound(ctx, resp, err, fmt.Sprintf("The parameters of project template %q on %q", state.TemplateSlug.ValueString(), state.GitRef.ValueString())) {
			resp.Diagnostics.AddError("Error reading the parameters of Platform Hub project template", err.Error())
		}
		return
	}

	state.ID = types.StringValue(platformHubGitID(state.GitRef.ValueString(), state.TemplateSlug.ValueString()))
	parameters, diags := platformHubProjectTemplateParametersToModel(parameterSet.Parameters)
	resp.Diagnostics.Append(diags...)
	state.Parameters = parameters
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *platformHubProjectTemplateParametersResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.PlatformHubProjectTemplateParametersModel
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
	if reflect.DeepEqual(unchanged, state) {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		return
	}

	resp.Diagnostics.Append(r.write(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *platformHubProjectTemplateParametersResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.PlatformHubProjectTemplateParametersModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gitRef := state.GitRef.ValueString()
	defer lockPlatformHubBranch(gitRef)()
	_, err := platformhubprojecttemplates.UpdateParameterSet(r.Client, gitRef, &platformhubprojecttemplates.ParameterSet{
		ProjectTemplateSlug: state.TemplateSlug.ValueString(),
		Parameters:          []*platformhubprojecttemplates.Parameter{},
	}, "")
	if err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Error removing the parameters of Platform Hub project template", platformHubGitWriteError(gitRef, err))
	}
}

func (r *platformHubProjectTemplateParametersResource) write(ctx context.Context, plan *schemas.PlatformHubProjectTemplateParametersModel) diag.Diagnostics {
	defer lockPlatformHubBranch(plan.GitRef.ValueString())()
	parameters, diags := platformHubProjectTemplateParametersFromModel(ctx, plan.Parameters)
	if diags.HasError() {
		return diags
	}

	gitRef := plan.GitRef.ValueString()
	parameterSet, err := platformhubprojecttemplates.UpdateParameterSet(r.Client, gitRef, &platformhubprojecttemplates.ParameterSet{
		ProjectTemplateSlug: plan.TemplateSlug.ValueString(),
		Parameters:          parameters,
	}, plan.ChangeDescription.ValueString())
	if err != nil {
		diags.AddError("Error writing the parameters of Platform Hub project template", platformHubGitWriteError(gitRef, err))
		return diags
	}

	plan.ID = types.StringValue(platformHubGitID(gitRef, plan.TemplateSlug.ValueString()))
	models, modelDiags := platformHubProjectTemplateParametersToModel(parameterSet.Parameters)
	diags.Append(modelDiags...)
	plan.Parameters = models
	return diags
}

func platformHubProjectTemplateParametersFromModel(ctx context.Context, models []schemas.PlatformHubProjectTemplateParameterModel) ([]*platformhubprojecttemplates.Parameter, diag.Diagnostics) {
	var diags diag.Diagnostics
	parameters := make([]*platformhubprojecttemplates.Parameter, 0, len(models))
	for _, model := range models {
		displaySettings := map[string]string{}
		diags.Append(model.DisplaySettings.ElementsAs(ctx, &displaySettings, false)...)

		values := make([]*platformhubprojecttemplates.ParameterValue, 0, len(model.DefaultValues))
		for _, valueModel := range model.DefaultValues {
			scope, scopeDiags := platformHubScopeFromModel(ctx, valueModel.Scope)
			diags.Append(scopeDiags...)
			values = append(values, &platformhubprojecttemplates.ParameterValue{Value: valueModel.Value.ValueString(), Scope: scope})
		}

		parameters = append(parameters, &platformhubprojecttemplates.Parameter{
			Name:            model.Name.ValueString(),
			Label:           model.Label.ValueString(),
			HelpText:        model.HelpText.ValueString(),
			DisplaySettings: displaySettings,
			Values:          values,
		})
	}
	return parameters, diags
}

// platformHubProjectTemplateParametersToModel maps the server's parameters. The server echoes a parameter without
// values as null, which is the same as an empty list.
func platformHubProjectTemplateParametersToModel(parameters []*platformhubprojecttemplates.Parameter) ([]schemas.PlatformHubProjectTemplateParameterModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	models := make([]schemas.PlatformHubProjectTemplateParameterModel, 0, len(parameters))
	for _, parameter := range parameters {
		if parameter == nil {
			continue
		}

		values := make([]schemas.PlatformHubProjectTemplateParameterValueModel, 0, len(parameter.Values))
		for _, value := range parameter.Values {
			if value == nil {
				continue
			}
			scope, scopeDiags := platformHubScopeToModel(value.Scope)
			diags.Append(scopeDiags...)
			values = append(values, schemas.PlatformHubProjectTemplateParameterValueModel{Value: types.StringValue(value.Value), Scope: scope})
		}

		models = append(models, schemas.PlatformHubProjectTemplateParameterModel{
			Name:            types.StringValue(parameter.Name),
			Label:           types.StringValue(parameter.Label),
			HelpText:        types.StringValue(parameter.HelpText),
			DisplaySettings: types.MapValueMust(types.StringType, util.ConvertMapStringToMapAttrValue(parameter.DisplaySettings)),
			DefaultValues:   values,
		})
	}
	return models, diags
}

// platformHubScopeFromModel converts a scope map of string sets.
func platformHubScopeFromModel(ctx context.Context, scope types.Map) (map[string][]string, diag.Diagnostics) {
	result := map[string][]string{}
	if scope.IsNull() || scope.IsUnknown() {
		return result, nil
	}
	diags := scope.ElementsAs(ctx, &result, false)
	return result, diags
}

// platformHubScopeToModel converts a scope to a map of string sets, leaving out fields without values.
func platformHubScopeToModel(scope map[string][]string) (types.Map, diag.Diagnostics) {
	var diags diag.Diagnostics
	elements := make(map[string]attr.Value, len(scope))
	for field, values := range scope {
		if len(values) == 0 {
			continue
		}
		set, setDiags := types.SetValue(types.StringType, util.ToValueSlice(values))
		diags.Append(setDiags...)
		elements[field] = set
	}
	result, mapDiags := types.MapValue(types.SetType{ElemType: types.StringType}, elements)
	diags.Append(mapDiags...)
	return result, diags
}

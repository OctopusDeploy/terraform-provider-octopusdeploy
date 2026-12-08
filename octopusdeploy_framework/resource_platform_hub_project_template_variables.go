package octopusdeploy_framework

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprojecttemplates"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &platformHubProjectTemplateVariablesResource{}

type platformHubProjectTemplateVariablesResource struct {
	*Config
}

func NewPlatformHubProjectTemplateVariablesResource() resource.Resource {
	return &platformHubProjectTemplateVariablesResource{}
}

func (r *platformHubProjectTemplateVariablesResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.PlatformHubProjectTemplateVariablesResourceName)
}

func (r *platformHubProjectTemplateVariablesResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.PlatformHubProjectTemplateVariablesSchema{}.GetResourceSchema()
}

func (r *platformHubProjectTemplateVariablesResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *platformHubProjectTemplateVariablesResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importPlatformHubProjectTemplatePart(ctx, req, resp, "the variables of a Platform Hub project template")
}

func (r *platformHubProjectTemplateVariablesResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.PlatformHubProjectTemplateVariablesModel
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

func (r *platformHubProjectTemplateVariablesResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.PlatformHubProjectTemplateVariablesModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	variableSet, err := platformhubprojecttemplates.GetVariableSet(r.Client, state.GitRef.ValueString(), state.TemplateSlug.ValueString())
	if err != nil {
		if !platformHubReadNotFound(ctx, resp, err, fmt.Sprintf("The variables of project template %q on %q", state.TemplateSlug.ValueString(), state.GitRef.ValueString())) {
			resp.Diagnostics.AddError("Error reading the variables of Platform Hub project template", err.Error())
		}
		return
	}

	state.ID = types.StringValue(platformHubGitID(state.GitRef.ValueString(), state.TemplateSlug.ValueString()))
	variables, diags := platformHubProjectTemplateVariablesToModel(ctx, variableSet.Variables, state.Variables)
	resp.Diagnostics.Append(diags...)
	state.Variables = variables
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *platformHubProjectTemplateVariablesResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.PlatformHubProjectTemplateVariablesModel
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

func (r *platformHubProjectTemplateVariablesResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.PlatformHubProjectTemplateVariablesModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	gitRef := state.GitRef.ValueString()
	defer lockPlatformHubBranch(gitRef)()
	_, err := platformhubprojecttemplates.UpdateVariableSet(r.Client, gitRef, &platformhubprojecttemplates.VariableSet{
		ProjectTemplateSlug: state.TemplateSlug.ValueString(),
		Variables:           []*platformhubprojecttemplates.Variable{},
	}, "")
	if err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Error removing the variables of Platform Hub project template", platformHubGitWriteError(gitRef, err))
	}
}

func (r *platformHubProjectTemplateVariablesResource) write(ctx context.Context, plan *schemas.PlatformHubProjectTemplateVariablesModel) diag.Diagnostics {
	defer lockPlatformHubBranch(plan.GitRef.ValueString())()
	var diags diag.Diagnostics
	variables := make([]*platformhubprojecttemplates.Variable, 0, len(plan.Variables))
	for _, model := range plan.Variables {
		scope, scopeDiags := platformHubScopeFromModel(ctx, model.Scope)
		diags.Append(scopeDiags...)
		variables = append(variables, &platformhubprojecttemplates.Variable{
			Name:        model.Name.ValueString(),
			Value:       model.Value.ValueString(),
			Description: model.Description.ValueString(),
			Type:        model.Type.ValueString(),
			Scope:       scope,
		})
	}
	if diags.HasError() {
		return diags
	}

	gitRef := plan.GitRef.ValueString()
	variableSet, err := platformhubprojecttemplates.UpdateVariableSet(r.Client, gitRef, &platformhubprojecttemplates.VariableSet{
		ProjectTemplateSlug: plan.TemplateSlug.ValueString(),
		Variables:           variables,
	}, plan.ChangeDescription.ValueString())
	if err != nil {
		diags.AddError("Error writing the variables of Platform Hub project template", platformHubGitWriteError(gitRef, err))
		return diags
	}

	plan.ID = types.StringValue(platformHubGitID(gitRef, plan.TemplateSlug.ValueString()))
	models, modelDiags := platformHubProjectTemplateVariablesToModel(ctx, variableSet.Variables, plan.Variables)
	diags.Append(modelDiags...)
	plan.Variables = models
	return diags
}

// platformHubProjectTemplateVariablesToModel maps the server's variables, in the order of prior where they match it, since
// the order means nothing to Octopus. The server changes variable IDs when it reads them back from Git, so they are not kept.
func platformHubProjectTemplateVariablesToModel(ctx context.Context, variables []*platformhubprojecttemplates.Variable, prior []schemas.PlatformHubProjectTemplateVariableModel) ([]schemas.PlatformHubProjectTemplateVariableModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	priorKeys := make([]string, 0, len(prior))
	for _, model := range prior {
		scope, scopeDiags := platformHubScopeFromModel(ctx, model.Scope)
		diags.Append(scopeDiags...)
		priorKeys = append(priorKeys, platformHubVariableKey(model.Name.ValueString(), scope))
	}

	ordered := orderPlatformHubVariables(variables, priorKeys)
	models := make([]schemas.PlatformHubProjectTemplateVariableModel, 0, len(ordered))
	for _, variable := range ordered {
		scope, scopeDiags := platformHubScopeToModel(variable.Scope)
		diags.Append(scopeDiags...)
		variableType := variable.Type
		if variableType == "" {
			variableType = "String"
		}
		models = append(models, schemas.PlatformHubProjectTemplateVariableModel{
			Name:        types.StringValue(variable.Name),
			Value:       types.StringValue(variable.Value),
			Description: types.StringValue(variable.Description),
			Type:        types.StringValue(variableType),
			Scope:       scope,
		})
	}
	return models, diags
}

// orderPlatformHubVariables puts variables that match a prior key (name and scope) in the prior order, followed by the rest
// in the server's order.
func orderPlatformHubVariables(variables []*platformhubprojecttemplates.Variable, priorKeys []string) []*platformhubprojecttemplates.Variable {
	remaining := make([]*platformhubprojecttemplates.Variable, 0, len(variables))
	for _, variable := range variables {
		if variable != nil {
			remaining = append(remaining, variable)
		}
	}

	ordered := make([]*platformhubprojecttemplates.Variable, 0, len(remaining))
	for _, key := range priorKeys {
		index := slices.IndexFunc(remaining, func(v *platformhubprojecttemplates.Variable) bool {
			return platformHubVariableKey(v.Name, v.Scope) == key
		})
		if index >= 0 {
			ordered = append(ordered, remaining[index])
			remaining = slices.Delete(remaining, index, index+1)
		}
	}
	return append(ordered, remaining...)
}

// platformHubVariableKey identifies a variable by its name and scope, ignoring the order of scope values.
func platformHubVariableKey(name string, scope map[string][]string) string {
	normalised := map[string][]string{}
	for field, values := range scope {
		if len(values) == 0 {
			continue
		}
		sorted := slices.Clone(values)
		slices.Sort(sorted)
		normalised[field] = sorted
	}
	raw, _ := json.Marshal(normalised)
	return name + "\x00" + string(raw)
}

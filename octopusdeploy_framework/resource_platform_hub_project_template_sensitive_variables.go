package octopusdeploy_framework

import (
	"context"
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubprojecttemplates"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &platformHubProjectTemplateSensitiveVariablesResource{}

type platformHubProjectTemplateSensitiveVariablesResource struct {
	*Config
}

func NewPlatformHubProjectTemplateSensitiveVariablesResource() resource.Resource {
	return &platformHubProjectTemplateSensitiveVariablesResource{}
}

func (r *platformHubProjectTemplateSensitiveVariablesResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.PlatformHubProjectTemplateSensitiveVariablesResourceName)
}

func (r *platformHubProjectTemplateSensitiveVariablesResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.PlatformHubProjectTemplateSensitiveVariablesSchema{}.GetResourceSchema()
}

func (r *platformHubProjectTemplateSensitiveVariablesResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *platformHubProjectTemplateSensitiveVariablesResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("template_slug"), req.ID)...)
	resp.Diagnostics.AddWarning("Sensitive values not imported",
		"Octopus never returns the values of sensitive variables, so the imported variables have empty values in state. Apply sets them from the configuration.")
}

func (r *platformHubProjectTemplateSensitiveVariablesResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.PlatformHubProjectTemplateSensitiveVariablesModel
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

func (r *platformHubProjectTemplateSensitiveVariablesResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.PlatformHubProjectTemplateSensitiveVariablesModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	variableSet, err := platformhubprojecttemplates.GetSensitiveVariableSet(r.Client, state.TemplateSlug.ValueString())
	if err != nil {
		if !platformHubReadNotFound(ctx, resp, err, fmt.Sprintf("The sensitive variables of project template %q", state.TemplateSlug.ValueString())) {
			resp.Diagnostics.AddError("Error reading the sensitive variables of Platform Hub project template", err.Error())
		}
		return
	}

	state.ID = state.TemplateSlug
	variables, diags := platformHubProjectTemplateSensitiveVariablesToModel(ctx, variableSet.Variables, state.Variables)
	resp.Diagnostics.Append(diags...)
	state.Variables = variables
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *platformHubProjectTemplateSensitiveVariablesResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan schemas.PlatformHubProjectTemplateSensitiveVariablesModel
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

func (r *platformHubProjectTemplateSensitiveVariablesResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.PlatformHubProjectTemplateSensitiveVariablesModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	current, err := platformhubprojecttemplates.GetSensitiveVariableSet(r.Client, state.TemplateSlug.ValueString())
	if isNotFound(err) {
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading the sensitive variables of Platform Hub project template", err.Error())
		return
	}

	current.Variables = []*platformhubprojecttemplates.Variable{}
	if _, err := platformhubprojecttemplates.UpdateSensitiveVariableSet(r.Client, current); err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Error removing the sensitive variables of Platform Hub project template", err.Error())
	}
}

// write replaces the sensitive variables with the planned ones. Octopus stores each value as sent and checks the version
// it last returned, so it reads the version first and sends every value.
func (r *platformHubProjectTemplateSensitiveVariablesResource) write(ctx context.Context, plan *schemas.PlatformHubProjectTemplateSensitiveVariablesModel) diag.Diagnostics {
	var diags diag.Diagnostics
	slug := plan.TemplateSlug.ValueString()
	current, err := platformhubprojecttemplates.GetSensitiveVariableSet(r.Client, slug)
	if err != nil {
		diags.AddError("Error reading the sensitive variables of Platform Hub project template", err.Error())
		return diags
	}

	variables := make([]*platformhubprojecttemplates.Variable, 0, len(plan.Variables))
	for _, model := range plan.Variables {
		scope, scopeDiags := platformHubScopeFromModel(ctx, model.Scope)
		diags.Append(scopeDiags...)
		variables = append(variables, &platformhubprojecttemplates.Variable{
			Name:        model.Name.ValueString(),
			Value:       model.Value.ValueString(),
			Description: model.Description.ValueString(),
			Type:        platformhubprojecttemplates.VariableTypeSensitive,
			Scope:       scope,
		})
	}
	if diags.HasError() {
		return diags
	}

	updated, err := platformhubprojecttemplates.UpdateSensitiveVariableSet(r.Client, &platformhubprojecttemplates.VariableSet{
		ProjectTemplateSlug: slug,
		Version:             current.Version,
		Variables:           variables,
	})
	if err != nil {
		diags.AddError("Error writing the sensitive variables of Platform Hub project template", err.Error())
		return diags
	}

	plan.ID = plan.TemplateSlug
	models, modelDiags := platformHubProjectTemplateSensitiveVariablesToModel(ctx, updated.Variables, plan.Variables)
	diags.Append(modelDiags...)
	plan.Variables = models
	return diags
}

// platformHubProjectTemplateSensitiveVariablesToModel maps the server's sensitive variables, in the order of prior, taking
// each value from the prior variable with the same name and scope since Octopus never returns them.
func platformHubProjectTemplateSensitiveVariablesToModel(ctx context.Context, variables []*platformhubprojecttemplates.Variable, prior []schemas.PlatformHubProjectTemplateSensitiveVariableModel) ([]schemas.PlatformHubProjectTemplateSensitiveVariableModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	priorKeys := make([]string, 0, len(prior))
	priorValues := map[string][]types.String{}
	for _, model := range prior {
		scope, scopeDiags := platformHubScopeFromModel(ctx, model.Scope)
		diags.Append(scopeDiags...)
		key := platformHubVariableKey(model.Name.ValueString(), scope)
		priorKeys = append(priorKeys, key)
		priorValues[key] = append(priorValues[key], model.Value)
	}

	ordered := orderPlatformHubVariables(variables, priorKeys)
	models := make([]schemas.PlatformHubProjectTemplateSensitiveVariableModel, 0, len(ordered))
	for _, variable := range ordered {
		scope, scopeDiags := platformHubScopeToModel(variable.Scope)
		diags.Append(scopeDiags...)

		value := types.StringValue("")
		key := platformHubVariableKey(variable.Name, variable.Scope)
		if values := priorValues[key]; len(values) > 0 {
			value = values[0]
			priorValues[key] = values[1:]
		}

		models = append(models, schemas.PlatformHubProjectTemplateSensitiveVariableModel{
			Name:        types.StringValue(variable.Name),
			Value:       value,
			Description: types.StringValue(variable.Description),
			Scope:       scope,
		})
	}
	return models, diags
}

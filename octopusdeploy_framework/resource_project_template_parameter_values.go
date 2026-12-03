package octopusdeploy_framework

import (
	"context"
	"fmt"
	"strings"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/templatedprojects"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.ResourceWithImportState = &projectTemplateParameterValuesResource{}

type projectTemplateParameterValuesResource struct {
	*Config
}

func NewProjectTemplateParameterValuesResource() resource.Resource {
	return &projectTemplateParameterValuesResource{}
}

func (r *projectTemplateParameterValuesResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.ProjectTemplateParameterValuesResourceName)
}

func (r *projectTemplateParameterValuesResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.ProjectTemplateParameterValuesSchema{}.GetResourceSchema()
}

func (r *projectTemplateParameterValuesResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *projectTemplateParameterValuesResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	projectID := req.ID
	if spaceID, id, found := strings.Cut(req.ID, ":"); found {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("space_id"), spaceID)...)
		projectID = id
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), projectID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("project_id"), projectID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("sensitive_values"), types.MapValueMust(types.StringType, map[string]attr.Value{}))...)
}

func (r *projectTemplateParameterValuesResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.ProjectTemplateParameterValuesModel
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

func (r *projectTemplateParameterValuesResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.ProjectTemplateParameterValuesModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	parameters, err := templatedprojects.GetParameters(r.Client, state.SpaceID.ValueString(), state.ProjectID.ValueString())
	if err != nil {
		if !platformHubReadNotFound(ctx, resp, err, fmt.Sprintf("Project %q", state.ProjectID.ValueString())) {
			resp.Diagnostics.AddError("Error reading the project template parameter values of a project", err.Error())
		}
		return
	}

	resp.Diagnostics.Append(setProjectTemplateParameterValues(ctx, &state, parameters.ParameterValues)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *projectTemplateParameterValuesResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan schemas.ProjectTemplateParameterValuesModel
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

func (r *projectTemplateParameterValuesResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.ProjectTemplateParameterValuesModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := templatedprojects.UpdateParameterValues(r.Client, state.SpaceID.ValueString(), state.ProjectID.ValueString(), []*templatedprojects.ParameterValue{})
	switch {
	case err == nil || isNotFound(err):
	case strings.Contains(err.Error(), "must have a value"):
		// Octopus will not clear the values of parameters without a default, so they stay until the project is deleted.
		resp.Diagnostics.AddWarning("Project template parameter values removed from Terraform state only",
			fmt.Sprintf("Octopus requires project %s to keep values for some of its template parameters, so its values were left as they are.\n\n%s",
				state.ProjectID.ValueString(), err.Error()))
	default:
		resp.Diagnostics.AddError("Error removing the project template parameter values of a project", err.Error())
	}
}

func (r *projectTemplateParameterValuesResource) write(ctx context.Context, plan *schemas.ProjectTemplateParameterValuesModel) diag.Diagnostics {
	var diags diag.Diagnostics
	spaceID := plan.SpaceID.ValueString()
	if plan.SpaceID.IsUnknown() {
		spaceID = ""
	}
	projectID := plan.ProjectID.ValueString()

	// Octopus types a value by its parameter's control type, so read the parameters first.
	current, err := templatedprojects.GetParameters(r.Client, spaceID, projectID)
	if err != nil {
		diags.AddError("Error reading the project template parameters of a project", err.Error())
		return diags
	}
	controlTypes := map[string]string{}
	for _, parameter := range current.Parameters {
		if parameter != nil {
			controlTypes[parameter.Name] = parameter.DisplaySettings["Octopus.ControlType"]
		}
	}

	values := map[string]string{}
	diags.Append(plan.Values.ElementsAs(ctx, &values, false)...)
	sensitiveValues := map[string]string{}
	diags.Append(plan.SensitiveValues.ElementsAs(ctx, &sensitiveValues, false)...)
	packageValues := map[string]schemas.ProjectTemplatePackageValueModel{}
	diags.Append(plan.PackageValues.ElementsAs(ctx, &packageValues, false)...)
	if diags.HasError() {
		return diags
	}

	parameterValues := make([]*templatedprojects.ParameterValue, 0, len(values)+len(sensitiveValues)+len(packageValues))
	for name, value := range values {
		switch controlTypes[name] {
		case "Sensitive":
			diags.AddAttributeError(path.Root("values").AtMapKey(name), "Sensitive parameter in values", fmt.Sprintf("Parameter %q is sensitive; set it in sensitive_values.", name))
		case "Package":
			diags.AddAttributeError(path.Root("values").AtMapKey(name), "Package parameter in values", fmt.Sprintf("Parameter %q is a package; set it in package_values.", name))
		}
		parameterValue := templatedprojects.NewParameterValue(name, value)
		if controlTypes[name] == "Project" {
			parameterValue.Type = templatedprojects.ParameterValueTypeProject
		}
		parameterValues = append(parameterValues, parameterValue)
	}
	for name, value := range sensitiveValues {
		parameterValues = append(parameterValues, templatedprojects.NewSensitiveParameterValue(name, value))
	}
	for name, value := range packageValues {
		parameterValues = append(parameterValues, templatedprojects.NewPackageParameterValue(name, value.PackageID.ValueString(), value.Feed.ValueString(), value.Version.ValueString()))
	}
	if diags.HasError() {
		return diags
	}

	stored, err := templatedprojects.UpdateParameterValues(r.Client, spaceID, projectID, parameterValues)
	if err != nil {
		diags.AddError("Error setting the project template parameter values of a project", err.Error())
		return diags
	}

	if plan.SpaceID.IsUnknown() || plan.SpaceID.IsNull() {
		plan.SpaceID = types.StringValue(r.Client.GetSpaceID())
	}
	diags.Append(setProjectTemplateParameterValues(ctx, plan, stored)...)
	return diags
}

// setProjectTemplateParameterValues sets the model from the server's values, keeping the sensitive values of model since
// Octopus never returns them.
func setProjectTemplateParameterValues(ctx context.Context, model *schemas.ProjectTemplateParameterValuesModel, parameterValues []*templatedprojects.ParameterValue) diag.Diagnostics {
	var diags diag.Diagnostics
	priorSensitive := map[string]string{}
	if !model.SensitiveValues.IsNull() && !model.SensitiveValues.IsUnknown() {
		diags.Append(model.SensitiveValues.ElementsAs(ctx, &priorSensitive, false)...)
	}

	values := map[string]attr.Value{}
	sensitiveValues := map[string]attr.Value{}
	packageValues := map[string]attr.Value{}
	for _, parameterValue := range parameterValues {
		if parameterValue == nil {
			continue
		}
		switch parameterValue.Type {
		case templatedprojects.ParameterValueTypeSensitive:
			sensitiveValues[parameterValue.Name] = types.StringValue(priorSensitive[parameterValue.Name])
		case templatedprojects.ParameterValueTypePackage:
			object, objectDiags := types.ObjectValue(schemas.ProjectTemplatePackageValueAttributeTypes(), map[string]attr.Value{
				"package_id": types.StringValue(parameterValue.PackageID),
				"feed":       types.StringValue(parameterValue.Feed),
				"version":    types.StringValue(parameterValue.Version),
			})
			diags.Append(objectDiags...)
			packageValues[parameterValue.Name] = object
		default:
			value := ""
			if parameterValue.Value != nil {
				value = parameterValue.Value.Value
			}
			values[parameterValue.Name] = types.StringValue(value)
		}
	}

	model.ID = model.ProjectID
	model.Values = types.MapValueMust(types.StringType, values)
	model.SensitiveValues = types.MapValueMust(types.StringType, sensitiveValues)
	model.PackageValues = types.MapValueMust(types.ObjectType{AttrTypes: schemas.ProjectTemplatePackageValueAttributeTypes()}, packageValues)
	return diags
}

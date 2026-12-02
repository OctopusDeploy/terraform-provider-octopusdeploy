package schemas

import (
	"context"
	"fmt"
	"net/url"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const ListeningTentacleDeploymentTargetCommunicationStyle = "TentaclePassive"

type ListeningTentacleDeploymentTargetSchema struct{}

var _ EntitySchema = ListeningTentacleDeploymentTargetSchema{}

type ListeningTentacleDeploymentTargetModel struct {
	CertificateSignatureAlgorithm types.String `tfsdk:"certificate_signature_algorithm"`
	ProxyID                       types.String `tfsdk:"proxy_id"`
	TentacleURL                   types.String `tfsdk:"tentacle_url"`
	TentacleVersionDetails        types.List   `tfsdk:"tentacle_version_details"`

	DeploymentTargetModel
}

// HasSdkFilledBlocks reports whether the blocks hold values the SDK filled in. Nothing tells a refreshed
// tentacle_version_details apart from a configured one, so this is always false.
func (m *ListeningTentacleDeploymentTargetModel) HasSdkFilledBlocks() bool {
	return false
}

// DropSdkBlocks empties the blocks the SDK filled in from the API, for state written by the SDK.
func (m *ListeningTentacleDeploymentTargetModel) DropSdkBlocks() {
	m.TentacleVersionDetails = DropSdkTentacleVersionDetails()
}

type ListeningTentacleDeploymentTargetsDataSourceModel struct {
	ListeningTentacleDeploymentTargets types.List `tfsdk:"listening_tentacle_deployment_targets"`

	DeploymentTargetsQueryModel
}

// GetResourceSchema returns the listening tentacle target schema. Unlike the other target types, the SDK gave it its
// own schema: it has descriptions on most attributes, a settable is_in_process and no endpoint block.
func (s ListeningTentacleDeploymentTargetSchema) GetResourceSchema() resourceSchema.Schema {
	attributes := GetDeploymentTargetResourceAttributes()

	attributes["certificate_signature_algorithm"] = resourceSchema.StringAttribute{
		Computed:      true,
		Optional:      true,
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
	attributes["environments"] = resourceSchema.ListAttribute{
		Description: "A list of environment IDs associated with this listening tentacle.",
		ElementType: types.StringType,
		Required:    true,
		Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
	}
	attributes["is_disabled"] = resourceSchema.BoolAttribute{
		Computed:      true,
		Description:   "Represents the disabled status of this deployment target.",
		Optional:      true,
		PlanModifiers: []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
	}
	attributes["is_in_process"] = resourceSchema.BoolAttribute{
		Computed:    true,
		Description: "Represents the in-process status of this deployment target.",
		Optional:    true,
	}
	attributes["machine_policy_id"] = resourceSchema.StringAttribute{
		Computed:      true,
		Description:   "The machine policy ID that is associated with this deployment target.",
		Optional:      true,
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
	attributes["operating_system"] = resourceSchema.StringAttribute{
		Computed:    true,
		Description: "The operating system that is associated with this deployment target.",
		Optional:    true,
	}
	attributes["proxy_id"] = resourceSchema.StringAttribute{
		Computed:      true,
		Description:   "The proxy ID that is associated with this deployment target.",
		Optional:      true,
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
	}
	attributes["roles"] = resourceSchema.ListAttribute{
		Description: "A list of role IDs that are associated with this deployment target.",
		ElementType: types.StringType,
		Required:    true,
		Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
	}
	attributes["shell_name"] = resourceSchema.StringAttribute{
		Computed:    true,
		Description: "The shell name associated with this deployment target.",
		Optional:    true,
	}
	attributes["shell_version"] = resourceSchema.StringAttribute{
		Computed:    true,
		Description: "The shell version associated with this deployment target.",
		Optional:    true,
	}
	attributes["tentacle_url"] = resourceSchema.StringAttribute{
		Description: "The tenant URL of this deployment target.",
		Required:    true,
		Validators:  []validator.String{urlWithSchemeValidator{schemes: []string{"https"}}},
	}
	attributes["thumbprint"] = resourceSchema.StringAttribute{
		Description: "The thumbprint of this deployment target.",
		Required:    true,
		Validators:  []validator.String{stringvalidator.LengthAtLeast(1)},
	}
	attributes["uri"] = resourceSchema.StringAttribute{
		Computed:    true,
		Description: "The URI of this deployment target.",
		Optional:    true,
	}

	return resourceSchema.Schema{
		Description: "This resource manages listening tentacle deployment targets in Octopus Deploy.",
		Attributes:  attributes,
		Blocks: map[string]resourceSchema.Block{
			"tentacle_version_details": GetTentacleVersionDetailsResourceBlock(),
		},
	}
}

func (s ListeningTentacleDeploymentTargetSchema) GetDatasourceSchema() datasourceSchema.Schema {
	attributes := GetDeploymentTargetsQueryDatasourceAttributes()
	attributes["listening_tentacle_deployment_targets"] = GetDeploymentTargetsResultDatasourceAttribute(
		"A list of listening tentacle deployment targets that match the filter(s).",
		GetListeningTentacleDeploymentTargetElementAttributeTypes(),
	)

	return datasourceSchema.Schema{
		Description: "Provides information about existing listening tentacle deployment targets.",
		Attributes:  attributes,
	}
}

func ExpandListeningTentacleDeploymentTarget(model ListeningTentacleDeploymentTargetModel) *machines.DeploymentTarget {
	tentacleURL, _ := url.Parse(model.TentacleURL.ValueString())
	endpoint := machines.NewListeningTentacleEndpoint(tentacleURL, model.Thumbprint.ValueString())
	endpoint.CertificateSignatureAlgorithm = model.CertificateSignatureAlgorithm.ValueString()
	endpoint.ProxyID = model.ProxyID.ValueString()
	endpoint.TentacleVersionDetails = ExpandTentacleVersionDetails(model.TentacleVersionDetails)

	return ExpandDeploymentTarget(model.DeploymentTargetModel, endpoint)
}

// FlattenListeningTentacleDeploymentTarget writes an API listening tentacle target into the model, which holds the
// plan (refresh false) or the prior state (refresh true). See FlattenDeploymentTarget.
func FlattenListeningTentacleDeploymentTarget(model *ListeningTentacleDeploymentTargetModel, deploymentTarget *machines.DeploymentTarget, refresh bool) diag.Diagnostics {
	var diags diag.Diagnostics
	endpoint, err := machines.ToEndpointResource(deploymentTarget.Endpoint)
	if err != nil {
		diags.AddError("unable to read the listening tentacle deployment target endpoint", err.Error())
		return diags
	}

	priorThumbprint := model.Thumbprint
	FlattenDeploymentTarget(&model.DeploymentTargetModel, deploymentTarget, refresh)
	model.Thumbprint = ValueAfterApply(refresh, priorThumbprint, requiredThumbprintValue(priorThumbprint, deploymentTarget.Thumbprint, endpoint.Thumbprint))
	model.CertificateSignatureAlgorithm = ValueAfterApply(refresh, model.CertificateSignatureAlgorithm, types.StringValue(endpoint.CertificateSignatureAlgorithm))
	model.ProxyID = ValueAfterApply(refresh, model.ProxyID, types.StringValue(endpoint.ProxyID))
	model.TentacleURL = ValueAfterApply(refresh, model.TentacleURL, TentacleURLValue(model.TentacleURL, endpoint.URI))
	model.TentacleVersionDetails = MapTentacleVersionDetails(model.TentacleVersionDetails, endpoint.TentacleVersionDetails, refresh)
	return diags
}

// requiredThumbprintValue returns the thumbprint of a Tentacle target, where thumbprint is required: the machine's
// thumbprint, else the endpoint's, else the prior value.
func requiredThumbprintValue(prior types.String, machineThumbprint string, endpointThumbprint string) types.String {
	if machineThumbprint != "" {
		return types.StringValue(machineThumbprint)
	}
	if endpointThumbprint != "" {
		return types.StringValue(endpointThumbprint)
	}
	return prior
}

func GetListeningTentacleDeploymentTargetElementAttributeTypes() map[string]attr.Type {
	return mergeAttributeTypes(GetDeploymentTargetElementAttributeTypes(), map[string]attr.Type{
		"certificate_signature_algorithm": types.StringType,
		"proxy_id":                        types.StringType,
		"tentacle_url":                    types.StringType,
		"tentacle_version_details":        GetTentacleVersionDetailsListType(),
	})
}

func FlattenListeningTentacleDeploymentTargetElement(deploymentTarget *machines.DeploymentTarget) (types.Object, diag.Diagnostics) {
	var diags diag.Diagnostics
	endpoint, err := machines.ToEndpointResource(deploymentTarget.Endpoint)
	if err != nil {
		diags.AddError("unable to read the listening tentacle deployment target endpoint", err.Error())
		return types.ObjectNull(GetListeningTentacleDeploymentTargetElementAttributeTypes()), diags
	}

	tentacleURL := ""
	if endpoint.URI != nil {
		tentacleURL = endpoint.URI.String()
	}

	return NewDeploymentTargetElement(
		GetListeningTentacleDeploymentTargetElementAttributeTypes(),
		FlattenDeploymentTargetElement(deploymentTarget),
		map[string]attr.Value{
			"certificate_signature_algorithm": types.StringValue(endpoint.CertificateSignatureAlgorithm),
			"proxy_id":                        types.StringValue(endpoint.ProxyID),
			"tentacle_url":                    types.StringValue(tentacleURL),
			"tentacle_version_details":        FlattenTentacleVersionDetailsElement(endpoint.TentacleVersionDetails),
		},
	)
}

// urlWithSchemeValidator ports the SDK's validation.IsURLWithScheme.
type urlWithSchemeValidator struct {
	schemes []string
}

func (v urlWithSchemeValidator) Description(_ context.Context) string {
	return fmt.Sprintf("value must be a URL with one of the schemes %q", v.schemes)
}

func (v urlWithSchemeValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v urlWithSchemeValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	value := req.ConfigValue.ValueString()
	if value == "" {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid URL", fmt.Sprintf("expected %s url to not be empty", req.Path))
		return
	}

	u, err := url.Parse(value)
	if err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid URL", fmt.Sprintf("expected %s to be a valid url, got %v: %+v", req.Path, value, err))
		return
	}

	if u.Host == "" {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid URL", fmt.Sprintf("expected %s to have a host, got %v", req.Path, value))
		return
	}

	for _, scheme := range v.schemes {
		if u.Scheme == scheme {
			return
		}
	}

	resp.Diagnostics.AddAttributeError(req.Path, "Invalid URL", fmt.Sprintf("expected %s to have a url with schema of: %q, got %v", req.Path, v.schemes, value))
}

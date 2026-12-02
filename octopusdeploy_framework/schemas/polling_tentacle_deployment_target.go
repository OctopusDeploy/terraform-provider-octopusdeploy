package schemas

import (
	"context"
	"net/url"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const PollingTentacleDeploymentTargetCommunicationStyle = "TentacleActive"

type PollingTentacleDeploymentTargetSchema struct{}

var _ EntitySchema = PollingTentacleDeploymentTargetSchema{}

type PollingTentacleDeploymentTargetModel struct {
	CertificateSignatureAlgorithm types.String `tfsdk:"certificate_signature_algorithm"`
	Endpoint                      types.List   `tfsdk:"endpoint"`
	TentacleURL                   types.String `tfsdk:"tentacle_url"`
	TentacleVersionDetails        types.List   `tfsdk:"tentacle_version_details"`

	DeploymentTargetModel
}

// HasSdkFilledBlocks reports whether the blocks hold values the SDK filled in, even in state marked as written by the
// Framework: a refresh with the SDK after a rollback keeps the mark.
func (m *PollingTentacleDeploymentTargetModel) HasSdkFilledBlocks() bool {
	return IsSdkFilledEndpoint(m.Endpoint)
}

// DropSdkBlocks empties the blocks the SDK filled in from the API, for state written by the SDK.
func (m *PollingTentacleDeploymentTargetModel) DropSdkBlocks() {
	m.Endpoint = DropSdkEndpoint()
	m.TentacleVersionDetails = DropSdkTentacleVersionDetails()
}

type PollingTentacleDeploymentTargetsDataSourceModel struct {
	PollingTentacleDeploymentTargets types.List `tfsdk:"polling_tentacle_deployment_targets"`

	DeploymentTargetsQueryModel
}

func (s PollingTentacleDeploymentTargetSchema) GetResourceSchema() resourceSchema.Schema {
	attributes := GetDeploymentTargetResourceAttributes()
	attributes["certificate_signature_algorithm"] = optionalZeroString()
	// The SDK suppressed casing differences; the flatten keeps the configured casing instead (TentacleURLValue).
	attributes["tentacle_url"] = resourceSchema.StringAttribute{
		Description: "The polling subscription URI that this tentacle uses to queue messages. Casing is not significant; Octopus Server stores the URI with a lowercase host.",
		Required:    true,
	}

	return resourceSchema.Schema{
		Description: "This resource manages polling tentacle deployment targets in Octopus Deploy.",
		Attributes:  attributes,
		Blocks: map[string]resourceSchema.Block{
			"endpoint":                 GetDeploymentTargetEndpointResourceBlock(),
			"tentacle_version_details": GetTentacleVersionDetailsResourceBlock(),
		},
	}
}

func (s PollingTentacleDeploymentTargetSchema) GetDatasourceSchema() datasourceSchema.Schema {
	attributes := GetDeploymentTargetsQueryDatasourceAttributes()
	attributes["polling_tentacle_deployment_targets"] = GetDeploymentTargetsResultDatasourceAttribute(
		"A list of polling tentacle deployment targets that match the filter(s).",
		GetPollingTentacleDeploymentTargetElementAttributeTypes(),
	)

	return datasourceSchema.Schema{
		Description: "Provides information about existing polling tentacle deployment targets.",
		Attributes:  attributes,
	}
}

func ExpandPollingTentacleDeploymentTarget(model PollingTentacleDeploymentTargetModel) *machines.DeploymentTarget {
	tentacleURL, _ := url.Parse(model.TentacleURL.ValueString())
	endpoint := machines.NewPollingTentacleEndpoint(tentacleURL, model.Thumbprint.ValueString())
	endpoint.CertificateSignatureAlgorithm = model.CertificateSignatureAlgorithm.ValueString()
	endpoint.TentacleVersionDetails = ExpandTentacleVersionDetails(model.TentacleVersionDetails)

	return ExpandDeploymentTarget(model.DeploymentTargetModel, endpoint)
}

// FlattenPollingTentacleDeploymentTarget writes an API polling tentacle target into the model, which holds the plan
// (refresh false) or the prior state (refresh true). See FlattenDeploymentTarget.
func FlattenPollingTentacleDeploymentTarget(ctx context.Context, model *PollingTentacleDeploymentTargetModel, deploymentTarget *machines.DeploymentTarget, refresh bool) diag.Diagnostics {
	var diags diag.Diagnostics
	endpoint, err := machines.ToEndpointResource(deploymentTarget.Endpoint)
	if err != nil {
		diags.AddError("unable to read the polling tentacle deployment target endpoint", err.Error())
		return diags
	}

	FlattenDeploymentTarget(&model.DeploymentTargetModel, deploymentTarget, refresh)
	model.CertificateSignatureAlgorithm = ValueAfterApply(refresh, model.CertificateSignatureAlgorithm, types.StringValue(endpoint.CertificateSignatureAlgorithm))
	model.Endpoint = KeepConfiguredEndpoint(ctx, model.Endpoint)
	model.TentacleURL = ValueAfterApply(refresh, model.TentacleURL, TentacleURLValue(model.TentacleURL, endpoint.URI))
	model.TentacleVersionDetails = MapTentacleVersionDetails(model.TentacleVersionDetails, endpoint.TentacleVersionDetails, refresh)
	return diags
}

func GetPollingTentacleDeploymentTargetElementAttributeTypes() map[string]attr.Type {
	return mergeAttributeTypes(GetDeploymentTargetElementAttributeTypes(), map[string]attr.Type{
		"certificate_signature_algorithm": types.StringType,
		"endpoint":                        GetDeploymentTargetEndpointListType(),
		"tentacle_url":                    types.StringType,
		"tentacle_version_details":        GetTentacleVersionDetailsListType(),
	})
}

func FlattenPollingTentacleDeploymentTargetElement(deploymentTarget *machines.DeploymentTarget) (types.Object, diag.Diagnostics) {
	endpointList, diags := FlattenDeploymentTargetEndpointElement(deploymentTarget.Endpoint)
	endpoint, err := machines.ToEndpointResource(deploymentTarget.Endpoint)
	if err != nil {
		diags.AddError("unable to read the polling tentacle deployment target endpoint", err.Error())
	}
	if diags.HasError() {
		return types.ObjectNull(GetPollingTentacleDeploymentTargetElementAttributeTypes()), diags
	}

	tentacleURL := ""
	if endpoint.URI != nil {
		tentacleURL = endpoint.URI.String()
	}

	object, objectDiags := NewDeploymentTargetElement(
		GetPollingTentacleDeploymentTargetElementAttributeTypes(),
		FlattenDeploymentTargetElement(deploymentTarget),
		map[string]attr.Value{
			"certificate_signature_algorithm": types.StringValue(endpoint.CertificateSignatureAlgorithm),
			"endpoint":                        endpointList,
			"tentacle_url":                    types.StringValue(tentacleURL),
			"tentacle_version_details":        FlattenTentacleVersionDetailsElement(endpoint.TentacleVersionDetails),
		},
	)
	diags.Append(objectDiags...)
	return object, diags
}

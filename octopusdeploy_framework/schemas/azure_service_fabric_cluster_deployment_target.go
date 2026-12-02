package schemas

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const AzureServiceFabricClusterDeploymentTargetCommunicationStyle = "AzureServiceFabricCluster"

type AzureServiceFabricClusterDeploymentTargetSchema struct{}

var _ EntitySchema = AzureServiceFabricClusterDeploymentTargetSchema{}

type AzureServiceFabricClusterDeploymentTargetModel struct {
	AadClientCredentialSecret   types.String `tfsdk:"aad_client_credential_secret"`
	AadCredentialType           types.String `tfsdk:"aad_credential_type"`
	AadUserCredentialPassword   types.String `tfsdk:"aad_user_credential_password"`
	AadUserCredentialUsername   types.String `tfsdk:"aad_user_credential_username"`
	CertificateStoreLocation    types.String `tfsdk:"certificate_store_location"`
	CertificateStoreName        types.String `tfsdk:"certificate_store_name"`
	ClientCertificateVariable   types.String `tfsdk:"client_certificate_variable"`
	ConnectionEndpoint          types.String `tfsdk:"connection_endpoint"`
	Endpoint                    types.List   `tfsdk:"endpoint"`
	SecurityMode                types.String `tfsdk:"security_mode"`
	ServerCertificateThumbprint types.String `tfsdk:"server_certificate_thumbprint"`

	DeploymentTargetModel
}

// HasSdkFilledBlocks reports whether the blocks hold values the SDK filled in, even in state marked as written by the
// Framework: a refresh with the SDK after a rollback keeps the mark.
func (m *AzureServiceFabricClusterDeploymentTargetModel) HasSdkFilledBlocks() bool {
	return IsSdkFilledEndpoint(m.Endpoint)
}

// DropSdkBlocks empties the blocks the SDK filled in from the API, for state written by the SDK.
func (m *AzureServiceFabricClusterDeploymentTargetModel) DropSdkBlocks() {
	m.Endpoint = DropSdkEndpoint()
}

type AzureServiceFabricClusterDeploymentTargetsDataSourceModel struct {
	AzureServiceFabricClusterDeploymentTargets types.List `tfsdk:"azure_service_fabric_cluster_deployment_targets"`

	DeploymentTargetsQueryModel
}

func (s AzureServiceFabricClusterDeploymentTargetSchema) GetResourceSchema() resourceSchema.Schema {
	// These values are sent to the API when they are set, and keep their prior value when the configuration leaves
	// them out, as the SDK did.
	optionalComputedString := func() resourceSchema.StringAttribute {
		return resourceSchema.StringAttribute{
			Computed:      true,
			Optional:      true,
			PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
		}
	}

	attributes := GetDeploymentTargetResourceAttributes()
	attributes["aad_client_credential_secret"] = optionalComputedString()
	attributes["aad_credential_type"] = optionalComputedString()
	attributes["aad_user_credential_password"] = resourceSchema.StringAttribute{Optional: true, Sensitive: true}
	attributes["aad_user_credential_username"] = optionalComputedString()
	attributes["certificate_store_location"] = optionalComputedString()
	attributes["certificate_store_name"] = optionalComputedString()
	attributes["client_certificate_variable"] = optionalComputedString()
	attributes["connection_endpoint"] = resourceSchema.StringAttribute{Required: true}
	attributes["security_mode"] = optionalComputedString()
	attributes["server_certificate_thumbprint"] = optionalComputedString()

	return resourceSchema.Schema{
		Description: "This resource manages Azure service fabric cluster deployment targets in Octopus Deploy.",
		Attributes:  attributes,
		Blocks: map[string]resourceSchema.Block{
			"endpoint": GetDeploymentTargetEndpointResourceBlock(),
		},
	}
}

func (s AzureServiceFabricClusterDeploymentTargetSchema) GetDatasourceSchema() datasourceSchema.Schema {
	attributes := GetDeploymentTargetsQueryDatasourceAttributes()
	attributes["azure_service_fabric_cluster_deployment_targets"] = GetDeploymentTargetsResultDatasourceAttribute(
		"A list of Azure service fabric cluster deployment targets that match the filter(s).",
		GetAzureServiceFabricClusterDeploymentTargetElementAttributeTypes(),
	)

	return datasourceSchema.Schema{
		Description: "Provides information about existing Azure service fabric cluster deployment targets.",
		Attributes:  attributes,
	}
}

func ExpandAzureServiceFabricClusterDeploymentTarget(model AzureServiceFabricClusterDeploymentTargetModel) *machines.DeploymentTarget {
	endpoint := machines.NewAzureServiceFabricEndpoint()
	endpoint.AadClientCredentialSecret = model.AadClientCredentialSecret.ValueString()
	endpoint.AadCredentialType = model.AadCredentialType.ValueString()
	endpoint.AadUserCredentialUsername = model.AadUserCredentialUsername.ValueString()
	endpoint.CertificateStoreLocation = model.CertificateStoreLocation.ValueString()
	endpoint.CertificateStoreName = model.CertificateStoreName.ValueString()
	endpoint.ClientCertificateVariable = model.ClientCertificateVariable.ValueString()
	endpoint.ConnectionEndpoint = model.ConnectionEndpoint.ValueString()
	endpoint.SecurityMode = model.SecurityMode.ValueString()
	endpoint.ServerCertificateThumbprint = model.ServerCertificateThumbprint.ValueString()

	if password := model.AadUserCredentialPassword.ValueString(); password != "" {
		endpoint.AadUserCredentialPassword = core.NewSensitiveValue(password)
	}

	return ExpandDeploymentTarget(model.DeploymentTargetModel, endpoint)
}

// FlattenAzureServiceFabricClusterDeploymentTarget writes an API Azure service fabric cluster target into the model,
// which holds the plan (refresh false) or the prior state (refresh true). See FlattenDeploymentTarget.
//
// The API never returns the AAD user credential password, so it always keeps the configured value.
func FlattenAzureServiceFabricClusterDeploymentTarget(ctx context.Context, model *AzureServiceFabricClusterDeploymentTargetModel, deploymentTarget *machines.DeploymentTarget, refresh bool) diag.Diagnostics {
	var diags diag.Diagnostics
	endpoint, err := machines.ToEndpointResource(deploymentTarget.Endpoint)
	if err != nil {
		diags.AddError("unable to read the Azure service fabric cluster deployment target endpoint", err.Error())
		return diags
	}

	FlattenDeploymentTarget(&model.DeploymentTargetModel, deploymentTarget, refresh)
	model.AadClientCredentialSecret = ValueAfterApply(refresh, model.AadClientCredentialSecret, types.StringValue(endpoint.AadClientCredentialSecret))
	model.AadCredentialType = ValueAfterApply(refresh, model.AadCredentialType, types.StringValue(endpoint.AadCredentialType))
	model.AadUserCredentialUsername = ValueAfterApply(refresh, model.AadUserCredentialUsername, types.StringValue(endpoint.AadUserCredentialUsername))
	model.CertificateStoreLocation = ValueAfterApply(refresh, model.CertificateStoreLocation, types.StringValue(endpoint.CertificateStoreLocation))
	model.CertificateStoreName = ValueAfterApply(refresh, model.CertificateStoreName, types.StringValue(endpoint.CertificateStoreName))
	model.ClientCertificateVariable = ValueAfterApply(refresh, model.ClientCertificateVariable, types.StringValue(endpoint.ClientCertificateVariable))
	model.ConnectionEndpoint = ValueAfterApply(refresh, model.ConnectionEndpoint, types.StringValue(endpoint.ConnectionEndpoint))
	model.Endpoint = KeepConfiguredEndpoint(ctx, model.Endpoint)
	model.SecurityMode = ValueAfterApply(refresh, model.SecurityMode, types.StringValue(endpoint.SecurityMode))
	model.ServerCertificateThumbprint = ValueAfterApply(refresh, model.ServerCertificateThumbprint, types.StringValue(endpoint.ServerCertificateThumbprint))
	return diags
}

func GetAzureServiceFabricClusterDeploymentTargetElementAttributeTypes() map[string]attr.Type {
	return mergeAttributeTypes(GetDeploymentTargetElementAttributeTypes(), map[string]attr.Type{
		"aad_client_credential_secret":  types.StringType,
		"aad_credential_type":           types.StringType,
		"aad_user_credential_password":  types.StringType,
		"aad_user_credential_username":  types.StringType,
		"certificate_store_location":    types.StringType,
		"certificate_store_name":        types.StringType,
		"client_certificate_variable":   types.StringType,
		"connection_endpoint":           types.StringType,
		"endpoint":                      GetDeploymentTargetEndpointListType(),
		"security_mode":                 types.StringType,
		"server_certificate_thumbprint": types.StringType,
	})
}

func FlattenAzureServiceFabricClusterDeploymentTargetElement(deploymentTarget *machines.DeploymentTarget) (types.Object, diag.Diagnostics) {
	endpointList, diags := FlattenDeploymentTargetEndpointElement(deploymentTarget.Endpoint)
	endpoint, err := machines.ToEndpointResource(deploymentTarget.Endpoint)
	if err != nil {
		diags.AddError("unable to read the Azure service fabric cluster deployment target endpoint", err.Error())
	}
	if diags.HasError() {
		return types.ObjectNull(GetAzureServiceFabricClusterDeploymentTargetElementAttributeTypes()), diags
	}

	object, objectDiags := NewDeploymentTargetElement(
		GetAzureServiceFabricClusterDeploymentTargetElementAttributeTypes(),
		FlattenDeploymentTargetElement(deploymentTarget),
		map[string]attr.Value{
			"aad_client_credential_secret": types.StringValue(endpoint.AadClientCredentialSecret),
			"aad_credential_type":          types.StringValue(endpoint.AadCredentialType),
			// The SDK never set the password, so it was empty.
			"aad_user_credential_password":  types.StringValue(""),
			"aad_user_credential_username":  types.StringValue(endpoint.AadUserCredentialUsername),
			"certificate_store_location":    types.StringValue(endpoint.CertificateStoreLocation),
			"certificate_store_name":        types.StringValue(endpoint.CertificateStoreName),
			"client_certificate_variable":   types.StringValue(endpoint.ClientCertificateVariable),
			"connection_endpoint":           types.StringValue(endpoint.ConnectionEndpoint),
			"endpoint":                      endpointList,
			"security_mode":                 types.StringValue(endpoint.SecurityMode),
			"server_certificate_thumbprint": types.StringValue(endpoint.ServerCertificateThumbprint),
		},
	)
	diags.Append(objectDiags...)
	return object, diags
}

package schemas

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const OfflinePackageDropDeploymentTargetCommunicationStyle = "OfflineDrop"

// The destination the server gives an offline package drop target that has none configured.
const defaultOfflinePackageDropDestinationType = "Artifact"

type OfflinePackageDropDeploymentTargetSchema struct{}

var _ EntitySchema = OfflinePackageDropDeploymentTargetSchema{}

type OfflinePackageDropDeploymentTargetModel struct {
	ApplicationsDirectory                types.String `tfsdk:"applications_directory"`
	Destination                          types.List   `tfsdk:"destination"`
	Endpoint                             types.List   `tfsdk:"endpoint"`
	SensitiveVariablesEncryptionPassword types.String `tfsdk:"sensitive_variables_encryption_password"`
	WorkingDirectory                     types.String `tfsdk:"working_directory"`

	DeploymentTargetModel
}

type OfflinePackageDropDeploymentTargetsDataSourceModel struct {
	OfflinePackageDropDeploymentTargets types.List `tfsdk:"offline_package_drop_deployment_targets"`

	DeploymentTargetsQueryModel
}

func (s OfflinePackageDropDeploymentTargetSchema) GetResourceSchema() resourceSchema.Schema {
	attributes := GetDeploymentTargetResourceAttributes()
	attributes["applications_directory"] = resourceSchema.StringAttribute{Required: true}
	attributes["sensitive_variables_encryption_password"] = resourceSchema.StringAttribute{
		Description: "The password used to encrypt sensitive variables in the offline package drop. This value is write-only and cannot be read back from the server.",
		Optional:    true,
		Sensitive:   true,
	}
	attributes["working_directory"] = resourceSchema.StringAttribute{Required: true}

	return resourceSchema.Schema{
		Description: "This resource manages offline package drop deployment targets in Octopus Deploy.",
		Attributes:  attributes,
		Blocks: map[string]resourceSchema.Block{
			"destination": resourceSchema.ListNestedBlock{
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"destination_type": optionalZeroString(),
						"drop_folder_path": optionalZeroString(),
					},
				},
				Validators: []validator.List{listvalidator.SizeAtMost(1)},
			},
			"endpoint": GetDeploymentTargetEndpointResourceBlock(),
		},
	}
}

func (s OfflinePackageDropDeploymentTargetSchema) GetDatasourceSchema() datasourceSchema.Schema {
	attributes := GetDeploymentTargetsQueryDatasourceAttributes()
	attributes["offline_package_drop_deployment_targets"] = GetDeploymentTargetsResultDatasourceAttribute(
		"A list of offline package drop deployment targets that match the filter(s).",
		GetOfflinePackageDropDeploymentTargetElementAttributeTypes(),
	)

	return datasourceSchema.Schema{
		Description: "Provides information about existing offline package drop deployment targets.",
		Attributes:  attributes,
	}
}

// HasSdkFilledBlocks reports whether the blocks hold values the SDK filled in, even in state marked as written by the
// Framework: a refresh with the SDK after a rollback keeps the mark.
func (m *OfflinePackageDropDeploymentTargetModel) HasSdkFilledBlocks() bool {
	return IsSdkFilledEndpoint(m.Endpoint)
}

// DropSdkBlocks empties the blocks the SDK filled in from the API, for state written by the SDK. On top of endpoint, the
// SDK filled destination in with the server default when it was not configured, so a destination holding only that
// default is emptied.
func (m *OfflinePackageDropDeploymentTargetModel) DropSdkBlocks() {
	m.Endpoint = DropSdkEndpoint()
	destination := firstListObject(m.Destination)
	destinationType, _ := destination["destination_type"].(types.String)
	dropFolderPath, _ := destination["drop_folder_path"].(types.String)
	if destination == nil || (destinationType.ValueString() == defaultOfflinePackageDropDestinationType && dropFolderPath.ValueString() == "") {
		m.Destination = types.ListNull(types.ObjectType{AttrTypes: GetOfflinePackageDropDestinationAttributeTypes()})
	}
}

func ExpandOfflinePackageDropDeploymentTarget(model OfflinePackageDropDeploymentTargetModel) *machines.DeploymentTarget {
	endpoint := machines.NewOfflinePackageDropEndpoint()
	endpoint.ApplicationsDirectory = model.ApplicationsDirectory.ValueString()
	endpoint.WorkingDirectory = model.WorkingDirectory.ValueString()

	if destination := expandOfflinePackageDropDestination(model.Destination); destination != nil {
		endpoint.Destination = destination
	}

	if password := model.SensitiveVariablesEncryptionPassword.ValueString(); password != "" {
		endpoint.SensitiveVariablesEncryptionPassword = core.NewSensitiveValue(password)
	}

	return ExpandDeploymentTarget(model.DeploymentTargetModel, endpoint)
}

func expandOfflinePackageDropDestination(list types.List) *machines.OfflinePackageDropDestination {
	if list.IsNull() || list.IsUnknown() || len(list.Elements()) == 0 {
		return nil
	}
	object, ok := list.Elements()[0].(types.Object)
	if !ok {
		return nil
	}
	attributes := object.Attributes()
	destinationType, _ := attributes["destination_type"].(types.String)
	dropFolderPath, _ := attributes["drop_folder_path"].(types.String)
	return &machines.OfflinePackageDropDestination{
		DestinationType: destinationType.ValueString(),
		DropFolderPath:  dropFolderPath.ValueString(),
	}
}

// FlattenOfflinePackageDropDeploymentTarget writes an API offline package drop target into the model, which holds the
// plan (refresh false) or the prior state (refresh true). See FlattenDeploymentTarget.
//
// The encryption password is write-only, so it always keeps the configured value.
func FlattenOfflinePackageDropDeploymentTarget(ctx context.Context, model *OfflinePackageDropDeploymentTargetModel, deploymentTarget *machines.DeploymentTarget, refresh bool) diag.Diagnostics {
	var diags diag.Diagnostics
	endpoint, err := machines.ToEndpointResource(deploymentTarget.Endpoint)
	if err != nil {
		diags.AddError("unable to read the offline package drop deployment target endpoint", err.Error())
		return diags
	}

	imported := IsImportedDeploymentTarget(model.DeploymentTargetModel)
	FlattenDeploymentTarget(&model.DeploymentTargetModel, deploymentTarget, refresh)
	model.ApplicationsDirectory = ValueAfterApply(refresh, model.ApplicationsDirectory, types.StringValue(endpoint.ApplicationsDirectory))
	model.WorkingDirectory = ValueAfterApply(refresh, model.WorkingDirectory, types.StringValue(endpoint.WorkingDirectory))
	model.Destination = mapOfflinePackageDropDestination(model.Destination, endpoint.Destination, refresh, imported)
	model.Endpoint = KeepConfiguredEndpoint(ctx, model.Endpoint)
	return diags
}

// mapOfflinePackageDropDestination returns the destination block to store. It is kept as configured after create and
// update, and refreshed from the API on read while it is configured. An import, which has no configuration, reads it
// when the server holds anything but its default.
func mapOfflinePackageDropDestination(prior types.List, destination *machines.OfflinePackageDropDestination, refresh bool, imported bool) types.List {
	attributeTypes := GetOfflinePackageDropDestinationAttributeTypes()
	elementType := types.ObjectType{AttrTypes: attributeTypes}
	empty := types.ListValueMust(elementType, []attr.Value{})

	configured := !prior.IsNull() && !prior.IsUnknown() && len(prior.Elements()) > 0
	if !refresh {
		if !configured {
			return empty
		}
		return prior
	}

	if destination == nil {
		return empty
	}

	switch {
	case configured:
	case imported && (destination.DestinationType != defaultOfflinePackageDropDestinationType || destination.DropFolderPath != ""):
	default:
		return empty
	}

	return types.ListValueMust(elementType, []attr.Value{types.ObjectValueMust(attributeTypes, map[string]attr.Value{
		"destination_type": types.StringValue(destination.DestinationType),
		"drop_folder_path": types.StringValue(destination.DropFolderPath),
	})})
}

func GetOfflinePackageDropDeploymentTargetElementAttributeTypes() map[string]attr.Type {
	return mergeAttributeTypes(GetDeploymentTargetElementAttributeTypes(), map[string]attr.Type{
		"applications_directory": types.StringType,
		"destination":            types.ListType{ElemType: types.ObjectType{AttrTypes: GetOfflinePackageDropDestinationAttributeTypes()}},
		"endpoint":               GetDeploymentTargetEndpointListType(),
		"working_directory":      types.StringType,
	})
}

func FlattenOfflinePackageDropDeploymentTargetElement(deploymentTarget *machines.DeploymentTarget) (types.Object, diag.Diagnostics) {
	endpointList, diags := FlattenDeploymentTargetEndpointElement(deploymentTarget.Endpoint)
	endpoint, err := machines.ToEndpointResource(deploymentTarget.Endpoint)
	if err != nil {
		diags.AddError("unable to read the offline package drop deployment target endpoint", err.Error())
	}
	if diags.HasError() {
		return types.ObjectNull(GetOfflinePackageDropDeploymentTargetElementAttributeTypes()), diags
	}

	object, objectDiags := NewDeploymentTargetElement(
		GetOfflinePackageDropDeploymentTargetElementAttributeTypes(),
		FlattenDeploymentTargetElement(deploymentTarget),
		map[string]attr.Value{
			"applications_directory": types.StringValue(endpoint.ApplicationsDirectory),
			"destination":            FlattenOfflinePackageDropDestinationElement(endpoint.Destination),
			"endpoint":               endpointList,
			"working_directory":      types.StringValue(endpoint.WorkingDirectory),
		},
	)
	diags.Append(objectDiags...)
	return object, diags
}

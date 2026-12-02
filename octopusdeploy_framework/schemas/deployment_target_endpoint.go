package schemas

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/deployments"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The generic endpoint block of a deployment target (octopusdeploy/schema_endpoint.go) and the tentacle version
// details block (octopusdeploy/schema_tentacle_version_details.go).
//
// In the SDK both were Optional + Computed blocks filled in from the API. The Framework has no computed blocks: a
// block always matches the configuration. So the resources keep these blocks as configured:
//
//   - endpoint is never sent to the API (each target type builds its own endpoint), so its configured value is kept
//     as is, with unknown values set to null (KeepConfiguredEndpoint).
//   - tentacle_version_details is sent when configured, and its values are refreshed from the API while it is
//     configured (MapTentacleVersionDetails).
//
// Data sources, which have no configuration to match, still return both in full (FlattenDeploymentTargetEndpointElement
// and FlattenTentacleVersionDetailsElement), with zero values rather than null as the SDK did.

// GetDeploymentTargetEndpointResourceBlock returns the endpoint block of a deployment target resource.
func GetDeploymentTargetEndpointResourceBlock() resourceSchema.ListNestedBlock {
	optionalString := func() resourceSchema.StringAttribute { return resourceSchema.StringAttribute{Optional: true} }
	optionalBool := func() resourceSchema.BoolAttribute { return resourceSchema.BoolAttribute{Optional: true} }

	// The SDK block had MinItems 1, which the SDK only checked when the block was present. An empty list is the
	// Framework's value for an absent block, so there is no size validator.
	return resourceSchema.ListNestedBlock{
		NestedObject: resourceSchema.NestedBlockObject{
			Attributes: map[string]resourceSchema.Attribute{
				"aad_client_credential_secret":    optionalString(),
				"aad_credential_type":             optionalString(),
				"aad_user_credential_username":    optionalString(),
				"account_id":                      optionalString(),
				"applications_directory":          optionalString(),
				"certificate_signature_algorithm": optionalString(),
				"certificate_store_location":      optionalString(),
				"certificate_store_name":          optionalString(),
				"client_certificate_variable":     optionalString(),
				"cloud_service_name":              optionalString(),
				"cluster_certificate":             optionalString(),
				"cluster_certificate_path":        optionalString(),
				"cluster_url":                     optionalString(),
				"communication_style": resourceSchema.StringAttribute{
					Required: true,
					Validators: []validator.String{
						stringvalidator.OneOf(
							"AzureCloudService",
							"AzureWebApp",
							"Ftp",
							"Kubernetes",
							"None",
							"OfflineDrop",
							"Ssh",
							"TentacleActive",
							"TentaclePassive",
						),
					},
				},
				"connection_endpoint":    optionalString(),
				"container_options":      optionalString(),
				"default_worker_pool_id": optionalString(),
				"dot_net_core_platform":  optionalString(),
				"fingerprint":            optionalString(),
				"host":                   optionalString(),
				"id": resourceSchema.StringAttribute{
					Computed:    true,
					Description: "The unique ID for this resource.",
					Optional:    true,
				},
				"namespace":                     optionalString(),
				"port":                          resourceSchema.Int64Attribute{Optional: true},
				"proxy_id":                      optionalString(),
				"resource_group_name":           optionalString(),
				"running_in_container":          optionalBool(),
				"security_mode":                 optionalString(),
				"server_certificate_thumbprint": optionalString(),
				"skip_tls_verification":         optionalBool(),
				"slot":                          optionalString(),
				"storage_account_name":          optionalString(),
				"swap_if_possible":              optionalBool(),
				"thumbprint":                    optionalString(),
				"uri":                           optionalString(),
				"use_current_instance_count":    optionalBool(),
				"web_app_name":                  optionalString(),
				"web_app_slot_name":             optionalString(),
				"working_directory":             optionalString(),
			},
			Blocks: map[string]resourceSchema.Block{
				"authentication": resourceSchema.SetNestedBlock{
					NestedObject: resourceSchema.NestedBlockObject{
						Attributes: map[string]resourceSchema.Attribute{
							"account_id":                   optionalString(),
							"admin_login":                  optionalString(),
							"assume_role":                  optionalBool(),
							"assume_role_external_id":      optionalString(),
							"assume_role_session_duration": resourceSchema.Int64Attribute{Optional: true},
							"assumed_role_arn":             optionalString(),
							"assumed_role_session":         optionalString(),
							"authentication_type": resourceSchema.StringAttribute{
								Optional: true,
								Validators: []validator.String{
									stringvalidator.OneOf(
										"KubernetesAws",
										"KubernetesAzure",
										"KubernetesCertificate",
										"KubernetesGoogleCloud",
										"KubernetesStandard",
										"KubernetesPodService",
										"None",
									),
								},
							},
							"client_certificate":          optionalString(),
							"cluster_name":                optionalString(),
							"cluster_resource_group":      optionalString(),
							"impersonate_service_account": optionalBool(),
							"project":                     optionalString(),
							"region":                      optionalString(),
							"service_account_emails":      optionalString(),
							"token_path":                  optionalString(),
							"use_instance_role":           optionalBool(),
							"use_vm_service_account":      optionalBool(),
							"zone":                        optionalString(),
						},
					},
					Validators: []validator.Set{setvalidator.SizeAtMost(1)},
				},
				"container": resourceSchema.ListNestedBlock{
					NestedObject: resourceSchema.NestedBlockObject{
						Attributes: map[string]resourceSchema.Attribute{
							"dockerfile": optionalString(),
							"feed_id":    optionalString(),
							"git_url":    optionalString(),
							"image":      optionalString(),
						},
					},
				},
				"destination": resourceSchema.ListNestedBlock{
					NestedObject: resourceSchema.NestedBlockObject{
						Attributes: getOfflinePackageDropDestinationResourceAttributes(),
					},
				},
				"tentacle_version_details": GetTentacleVersionDetailsResourceBlock(),
			},
		},
	}
}

// GetTentacleVersionDetailsResourceBlock returns the tentacle_version_details block.
func GetTentacleVersionDetailsResourceBlock() resourceSchema.ListNestedBlock {
	return resourceSchema.ListNestedBlock{
		NestedObject: resourceSchema.NestedBlockObject{
			Attributes: map[string]resourceSchema.Attribute{
				"upgrade_locked":    resourceSchema.BoolAttribute{Computed: true, Optional: true},
				"upgrade_required":  resourceSchema.BoolAttribute{Computed: true, Optional: true},
				"upgrade_suggested": resourceSchema.BoolAttribute{Computed: true, Optional: true},
				"version":           resourceSchema.StringAttribute{Computed: true, Optional: true},
			},
		},
	}
}

func getOfflinePackageDropDestinationResourceAttributes() map[string]resourceSchema.Attribute {
	return map[string]resourceSchema.Attribute{
		"destination_type": resourceSchema.StringAttribute{Optional: true},
		"drop_folder_path": resourceSchema.StringAttribute{Optional: true},
	}
}

func GetTentacleVersionDetailsAttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"upgrade_locked":    types.BoolType,
		"upgrade_required":  types.BoolType,
		"upgrade_suggested": types.BoolType,
		"version":           types.StringType,
	}
}

func GetOfflinePackageDropDestinationAttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"destination_type": types.StringType,
		"drop_folder_path": types.StringType,
	}
}

func GetKubernetesAuthenticationAttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"account_id":                   types.StringType,
		"admin_login":                  types.StringType,
		"assume_role":                  types.BoolType,
		"assume_role_external_id":      types.StringType,
		"assume_role_session_duration": types.Int64Type,
		"assumed_role_arn":             types.StringType,
		"assumed_role_session":         types.StringType,
		"authentication_type":          types.StringType,
		"client_certificate":           types.StringType,
		"cluster_name":                 types.StringType,
		"cluster_resource_group":       types.StringType,
		"impersonate_service_account":  types.BoolType,
		"project":                      types.StringType,
		"region":                       types.StringType,
		"service_account_emails":       types.StringType,
		"token_path":                   types.StringType,
		"use_instance_role":            types.BoolType,
		"use_vm_service_account":       types.BoolType,
		"zone":                         types.StringType,
	}
}

func GetDeploymentActionContainerAttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"dockerfile": types.StringType,
		"feed_id":    types.StringType,
		"git_url":    types.StringType,
		"image":      types.StringType,
	}
}

// GetDeploymentTargetEndpointAttributeTypes returns the object attribute types of one endpoint block.
func GetDeploymentTargetEndpointAttributeTypes() map[string]attr.Type {
	attributeTypes := map[string]attr.Type{
		"authentication": types.SetType{ElemType: types.ObjectType{AttrTypes: GetKubernetesAuthenticationAttributeTypes()}},
		"container":      types.ListType{ElemType: types.ObjectType{AttrTypes: GetDeploymentActionContainerAttributeTypes()}},
		"destination":    types.ListType{ElemType: types.ObjectType{AttrTypes: GetOfflinePackageDropDestinationAttributeTypes()}},
		"port":           types.Int64Type,
		"tentacle_version_details": types.ListType{
			ElemType: types.ObjectType{AttrTypes: GetTentacleVersionDetailsAttributeTypes()},
		},
	}
	for _, name := range []string{
		"aad_client_credential_secret", "aad_credential_type", "aad_user_credential_username", "account_id",
		"applications_directory", "certificate_signature_algorithm", "certificate_store_location",
		"certificate_store_name", "client_certificate_variable", "cloud_service_name", "cluster_certificate",
		"cluster_certificate_path", "cluster_url", "communication_style", "connection_endpoint", "container_options",
		"default_worker_pool_id", "dot_net_core_platform", "fingerprint", "host", "id", "namespace", "proxy_id",
		"resource_group_name", "security_mode", "server_certificate_thumbprint", "slot", "storage_account_name",
		"thumbprint", "uri", "web_app_name", "web_app_slot_name", "working_directory",
	} {
		attributeTypes[name] = types.StringType
	}
	for _, name := range []string{"running_in_container", "skip_tls_verification", "swap_if_possible", "use_current_instance_count"} {
		attributeTypes[name] = types.BoolType
	}
	return attributeTypes
}

// GetDeploymentTargetEndpointListType is the type of the endpoint attribute, in resource models and data source items.
func GetDeploymentTargetEndpointListType() types.ListType {
	return types.ListType{ElemType: types.ObjectType{AttrTypes: GetDeploymentTargetEndpointAttributeTypes()}}
}

// GetTentacleVersionDetailsListType is the type of the tentacle_version_details attribute.
func GetTentacleVersionDetailsListType() types.ListType {
	return types.ListType{ElemType: types.ObjectType{AttrTypes: GetTentacleVersionDetailsAttributeTypes()}}
}

// KeepConfiguredEndpoint returns the endpoint block to store after create, update or read: the configured (or prior)
// value with unknown values set to null, or an empty list when there is none.
func KeepConfiguredEndpoint(ctx context.Context, endpoint types.List) types.List {
	if endpoint.IsNull() || endpoint.IsUnknown() {
		return types.ListValueMust(GetDeploymentTargetEndpointListType().ElemType, []attr.Value{})
	}
	return util.NullUnknownValues(ctx, endpoint).(types.List)
}

// ExpandTentacleVersionDetails returns the configured tentacle version details, or nil when the block is absent.
func ExpandTentacleVersionDetails(list types.List) *machines.TentacleVersionDetails {
	if list.IsNull() || list.IsUnknown() || len(list.Elements()) == 0 {
		return nil
	}
	object, ok := list.Elements()[0].(types.Object)
	if !ok {
		return nil
	}
	attributes := object.Attributes()
	boolValue := func(name string) bool {
		v, _ := attributes[name].(types.Bool)
		return v.ValueBool()
	}
	version, _ := attributes["version"].(types.String)
	return &machines.TentacleVersionDetails{
		UpgradeLocked:    boolValue("upgrade_locked"),
		UpgradeRequired:  boolValue("upgrade_required"),
		UpgradeSuggested: boolValue("upgrade_suggested"),
		Version:          version.ValueString(),
	}
}

// MapTentacleVersionDetails returns the tentacle_version_details block to store. The block stays absent when it is
// not configured. When it is, refresh (on read) takes every value from the API, while create and update only fill in
// the values left unknown in the plan.
func MapTentacleVersionDetails(prior types.List, details *machines.TentacleVersionDetails, refresh bool) types.List {
	elementType := GetTentacleVersionDetailsListType().ElemType
	if prior.IsNull() || prior.IsUnknown() || len(prior.Elements()) == 0 {
		return types.ListValueMust(elementType, []attr.Value{})
	}

	priorObject, _ := prior.Elements()[0].(types.Object)
	priorAttributes := priorObject.Attributes()
	apiValues := map[string]attr.Value{
		"upgrade_locked":    types.BoolNull(),
		"upgrade_required":  types.BoolNull(),
		"upgrade_suggested": types.BoolNull(),
		"version":           types.StringNull(),
	}
	if details != nil {
		apiValues = map[string]attr.Value{
			"upgrade_locked":    types.BoolValue(details.UpgradeLocked),
			"upgrade_required":  types.BoolValue(details.UpgradeRequired),
			"upgrade_suggested": types.BoolValue(details.UpgradeSuggested),
			"version":           types.StringValue(details.Version),
		}
	}

	values := map[string]attr.Value{}
	for name, apiValue := range apiValues {
		priorValue, ok := priorAttributes[name]
		if !refresh && ok && !priorValue.IsUnknown() {
			values[name] = priorValue
			continue
		}
		values[name] = apiValue
	}

	return types.ListValueMust(elementType, []attr.Value{types.ObjectValueMust(GetTentacleVersionDetailsAttributeTypes(), values)})
}

// FlattenTentacleVersionDetailsElement returns tentacle version details for a data source item: one object, or an
// empty list when the API has none.
func FlattenTentacleVersionDetailsElement(details *machines.TentacleVersionDetails) types.List {
	elementType := GetTentacleVersionDetailsListType().ElemType
	if details == nil {
		return types.ListValueMust(elementType, []attr.Value{})
	}
	return types.ListValueMust(elementType, []attr.Value{types.ObjectValueMust(GetTentacleVersionDetailsAttributeTypes(), map[string]attr.Value{
		"upgrade_locked":    types.BoolValue(details.UpgradeLocked),
		"upgrade_required":  types.BoolValue(details.UpgradeRequired),
		"upgrade_suggested": types.BoolValue(details.UpgradeSuggested),
		"version":           types.StringValue(details.Version),
	})})
}

// FlattenOfflinePackageDropDestinationElement returns an offline package drop destination for a data source item.
func FlattenOfflinePackageDropDestinationElement(destination *machines.OfflinePackageDropDestination) types.List {
	elementType := types.ObjectType{AttrTypes: GetOfflinePackageDropDestinationAttributeTypes()}
	if destination == nil {
		return types.ListValueMust(elementType, []attr.Value{})
	}
	return types.ListValueMust(elementType, []attr.Value{types.ObjectValueMust(GetOfflinePackageDropDestinationAttributeTypes(), map[string]attr.Value{
		"destination_type": types.StringValue(destination.DestinationType),
		"drop_folder_path": types.StringValue(destination.DropFolderPath),
	})})
}

func flattenDeploymentActionContainerElement(container *deployments.DeploymentActionContainer) types.List {
	elementType := types.ObjectType{AttrTypes: GetDeploymentActionContainerAttributeTypes()}
	if container == nil {
		return types.ListValueMust(elementType, []attr.Value{})
	}
	return types.ListValueMust(elementType, []attr.Value{types.ObjectValueMust(GetDeploymentActionContainerAttributeTypes(), map[string]attr.Value{
		"dockerfile": types.StringValue(container.Dockerfile),
		"feed_id":    types.StringValue(container.FeedID),
		"git_url":    types.StringValue(container.GitUrl),
		"image":      types.StringValue(container.Image),
	})})
}

// flattenKubernetesAuthenticationElement ports the SDK's flattenKubernetesAuthentication: only the fields of the
// authentication's type are set, everything else is a zero value.
func flattenKubernetesAuthenticationElement(authentication machines.IKubernetesAuthentication) types.Set {
	attributeTypes := GetKubernetesAuthenticationAttributeTypes()
	elementType := types.ObjectType{AttrTypes: attributeTypes}
	empty := types.SetValueMust(elementType, []attr.Value{})
	if authentication == nil {
		return empty
	}

	values := map[string]attr.Value{}
	for name, attributeType := range attributeTypes {
		switch attributeType {
		case types.BoolType:
			values[name] = types.BoolValue(false)
		case types.Int64Type:
			values[name] = types.Int64Value(0)
		default:
			values[name] = types.StringValue("")
		}
	}

	switch authentication.GetAuthenticationType() {
	case "KubernetesAws":
		a, ok := authentication.(*machines.KubernetesAwsAuthentication)
		if !ok || a == nil {
			return empty
		}
		values["account_id"] = types.StringValue(a.AccountID)
		values["assumed_role_arn"] = types.StringValue(a.AssumedRoleARN)
		values["assumed_role_session"] = types.StringValue(a.AssumedRoleSession)
		values["assume_role"] = types.BoolValue(a.AssumeRole)
		values["assume_role_external_id"] = types.StringValue(a.AssumeRoleExternalID)
		values["assume_role_session_duration"] = types.Int64Value(int64(a.AssumeRoleSessionDuration))
		values["cluster_name"] = types.StringValue(a.ClusterName)
		values["use_instance_role"] = types.BoolValue(a.UseInstanceRole)
	case "KubernetesAzure":
		a, ok := authentication.(*machines.KubernetesAzureAuthentication)
		if !ok || a == nil {
			return empty
		}
		values["account_id"] = types.StringValue(a.AccountID)
		values["cluster_name"] = types.StringValue(a.ClusterName)
		values["cluster_resource_group"] = types.StringValue(a.ClusterResourceGroup)
		values["admin_login"] = types.StringValue(a.AdminLogin)
	case "KubernetesCertificate":
		a, ok := authentication.(*machines.KubernetesCertificateAuthentication)
		if !ok || a == nil {
			return empty
		}
		values["client_certificate"] = types.StringValue(a.ClientCertificate)
	case "KubernetesGoogleCloud":
		a, ok := authentication.(*machines.KubernetesGcpAuthentication)
		if !ok || a == nil {
			return empty
		}
		values["account_id"] = types.StringValue(a.AccountID)
		values["cluster_name"] = types.StringValue(a.ClusterName)
		values["impersonate_service_account"] = types.BoolValue(a.ImpersonateServiceAccount)
		values["project"] = types.StringValue(a.Project)
		values["region"] = types.StringValue(a.Region)
		values["service_account_emails"] = types.StringValue(a.ServiceAccountEmails)
		values["use_vm_service_account"] = types.BoolValue(a.UseVmServiceAccount)
		values["zone"] = types.StringValue(a.Zone)
	case "KubernetesStandard", "None":
		a, ok := authentication.(*machines.KubernetesStandardAuthentication)
		if !ok || a == nil {
			return empty
		}
		values["account_id"] = types.StringValue(a.AccountID)
	case "KubernetesPodService":
		a, ok := authentication.(*machines.KubernetesPodAuthentication)
		if !ok || a == nil {
			return empty
		}
		values["token_path"] = types.StringValue(a.TokenPath)
	default:
		return empty
	}

	return types.SetValueMust(elementType, []attr.Value{types.ObjectValueMust(attributeTypes, values)})
}

// FlattenDeploymentTargetEndpointElement ports the SDK's flattenEndpointResource for data source items: one endpoint
// object holding every endpoint field, with zero values for the fields the endpoint does not use.
func FlattenDeploymentTargetEndpointElement(endpoint machines.IEndpoint) (types.List, diag.Diagnostics) {
	var diags diag.Diagnostics
	listType := GetDeploymentTargetEndpointListType()
	if endpoint == nil {
		return types.ListValueMust(listType.ElemType, []attr.Value{}), diags
	}

	resource, err := machines.ToEndpointResource(endpoint)
	if err != nil {
		diags.AddError("unable to read the deployment target endpoint", err.Error())
		return types.ListValueMust(listType.ElemType, []attr.Value{}), diags
	}

	clusterURL := ""
	if resource.ClusterURL != nil {
		clusterURL = resource.ClusterURL.String()
	}
	uri := ""
	if resource.URI != nil {
		uri = resource.URI.String()
	}

	values := map[string]attr.Value{
		"aad_client_credential_secret":    types.StringValue(resource.AadClientCredentialSecret),
		"aad_credential_type":             types.StringValue(resource.AadCredentialType),
		"aad_user_credential_username":    types.StringValue(resource.AadUserCredentialUsername),
		"account_id":                      types.StringValue(resource.AccountID),
		"applications_directory":          types.StringValue(resource.ApplicationsDirectory),
		"authentication":                  flattenKubernetesAuthenticationElement(resource.Authentication),
		"certificate_signature_algorithm": types.StringValue(resource.CertificateSignatureAlgorithm),
		"certificate_store_location":      types.StringValue(resource.CertificateStoreLocation),
		"certificate_store_name":          types.StringValue(resource.CertificateStoreName),
		"client_certificate_variable":     types.StringValue(resource.ClientCertificateVariable),
		"cloud_service_name":              types.StringValue(resource.CloudServiceName),
		"cluster_certificate":             types.StringValue(resource.ClusterCertificate),
		"cluster_certificate_path":        types.StringValue(resource.ClusterCertificatePath),
		"cluster_url":                     types.StringValue(clusterURL),
		"communication_style":             types.StringValue(resource.CommunicationStyle),
		"connection_endpoint":             types.StringValue(resource.ConnectionEndpoint),
		"container":                       flattenDeploymentActionContainerElement(resource.Container),
		"container_options":               types.StringValue(resource.ContainerOptions),
		"default_worker_pool_id":          types.StringValue(resource.DefaultWorkerPoolID),
		"destination":                     FlattenOfflinePackageDropDestinationElement(resource.Destination),
		"dot_net_core_platform":           types.StringValue(resource.DotNetCorePlatform),
		"fingerprint":                     types.StringValue(resource.Fingerprint),
		"host":                            types.StringValue(resource.Host),
		"id":                              types.StringValue(resource.GetID()),
		"namespace":                       types.StringValue(resource.Namespace),
		"port":                            types.Int64Value(int64(resource.Port)),
		"proxy_id":                        types.StringValue(resource.ProxyID),
		"resource_group_name":             types.StringValue(resource.ResourceGroupName),
		"running_in_container":            types.BoolValue(resource.RunningInContainer),
		"security_mode":                   types.StringValue(resource.SecurityMode),
		"server_certificate_thumbprint":   types.StringValue(resource.ServerCertificateThumbprint),
		"skip_tls_verification":           types.BoolValue(resource.SkipTLSVerification),
		"slot":                            types.StringValue(resource.Slot),
		"storage_account_name":            types.StringValue(resource.StorageAccountName),
		"swap_if_possible":                types.BoolValue(resource.SwapIfPossible),
		"tentacle_version_details":        FlattenTentacleVersionDetailsElement(resource.TentacleVersionDetails),
		"thumbprint":                      types.StringValue(resource.Thumbprint),
		"uri":                             types.StringValue(uri),
		"use_current_instance_count":      types.BoolValue(resource.UseCurrentInstanceCount),
		"web_app_name":                    types.StringValue(resource.WebAppName),
		"web_app_slot_name":               types.StringValue(resource.WebAppSlotName),
		"working_directory":               types.StringValue(resource.WorkingDirectory),
	}

	object, objectDiags := types.ObjectValue(GetDeploymentTargetEndpointAttributeTypes(), values)
	diags.Append(objectDiags...)
	if diags.HasError() {
		return types.ListValueMust(listType.ElemType, []attr.Value{}), diags
	}
	return types.ListValueMust(listType.ElemType, []attr.Value{object}), diags
}

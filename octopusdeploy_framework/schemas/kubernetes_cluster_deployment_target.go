package schemas

import (
	"context"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/deployments"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The Kubernetes cluster deployment target (octopusdeploy/schema_kubernetes_cluster_deployment_target.go in the SDK).
//
// In the SDK the authentication blocks and container were Optional + Computed blocks filled in from the API. The
// Framework has no computed blocks, so they are kept as configured after create and update, and refreshed from the API
// on read: the block that matches the server's authentication type takes its values, the other authentication blocks
// are emptied. An import, which has no configuration, reads the server's authentication block, and container when the
// server holds one with any value.

const KubernetesClusterDeploymentTargetCommunicationStyle = "Kubernetes"

type KubernetesClusterDeploymentTargetSchema struct{}

var _ EntitySchema = KubernetesClusterDeploymentTargetSchema{}

type KubernetesClusterDeploymentTargetModel struct {
	Authentication                      types.List   `tfsdk:"authentication"`
	AwsAccountAuthentication            types.List   `tfsdk:"aws_account_authentication"`
	AzureServicePrincipalAuthentication types.List   `tfsdk:"azure_service_principal_authentication"`
	CertificateAuthentication           types.List   `tfsdk:"certificate_authentication"`
	ClusterCertificate                  types.String `tfsdk:"cluster_certificate"`
	ClusterCertificatePath              types.String `tfsdk:"cluster_certificate_path"`
	ClusterURL                          types.String `tfsdk:"cluster_url"`
	Container                           types.List   `tfsdk:"container"`
	ContainerOptions                    types.String `tfsdk:"container_options"`
	DefaultWorkerPoolID                 types.String `tfsdk:"default_worker_pool_id"`
	Endpoint                            types.List   `tfsdk:"endpoint"`
	GcpAccountAuthentication            types.List   `tfsdk:"gcp_account_authentication"`
	Namespace                           types.String `tfsdk:"namespace"`
	PodAuthentication                   types.List   `tfsdk:"pod_authentication"`
	ProxyID                             types.String `tfsdk:"proxy_id"`
	RunningInContainer                  types.Bool   `tfsdk:"running_in_container"`
	SkipTLSVerification                 types.Bool   `tfsdk:"skip_tls_verification"`

	DeploymentTargetModel
}

type KubernetesClusterDeploymentTargetsDataSourceModel struct {
	KubernetesClusterDeploymentTargets types.List `tfsdk:"kubernetes_cluster_deployment_targets"`

	DeploymentTargetsQueryModel
}

// kubernetesAuthenticationAttribute describes one attribute of an authentication block.
type kubernetesAuthenticationAttribute struct {
	attributeType attr.Type
	required      bool
}

// kubernetesAuthenticationBlock describes one of the mutually exclusive authentication blocks, and maps it to and from
// the API authentication, as the SDK's expandKubernetes*Authentication and flattenKubernetes*Authentication did.
type kubernetesAuthenticationBlock struct {
	attributes map[string]kubernetesAuthenticationAttribute
	// flatten returns the block's values when the API authentication is of this block's type.
	flatten func(authentication machines.IKubernetesAuthentication) (map[string]any, bool)
	expand  func(values map[string]attr.Value) machines.IKubernetesAuthentication
}

func optionalAuthenticationString() kubernetesAuthenticationAttribute {
	return kubernetesAuthenticationAttribute{attributeType: types.StringType}
}

func requiredAuthenticationString() kubernetesAuthenticationAttribute {
	return kubernetesAuthenticationAttribute{attributeType: types.StringType, required: true}
}

func optionalAuthenticationBool() kubernetesAuthenticationAttribute {
	return kubernetesAuthenticationAttribute{attributeType: types.BoolType}
}

func authenticationString(values map[string]attr.Value, name string) string {
	v, _ := values[name].(types.String)
	return v.ValueString()
}

func authenticationBool(values map[string]attr.Value, name string) bool {
	v, _ := values[name].(types.Bool)
	return v.ValueBool()
}

func authenticationInt(values map[string]attr.Value, name string) int {
	v, _ := values[name].(types.Int64)
	return int(v.ValueInt64())
}

// kubernetesAuthenticationBlocks maps each authentication block name to its description.
var kubernetesAuthenticationBlocks = map[string]kubernetesAuthenticationBlock{
	"authentication": {
		attributes: map[string]kubernetesAuthenticationAttribute{
			"account_id": optionalAuthenticationString(),
		},
		flatten: func(authentication machines.IKubernetesAuthentication) (map[string]any, bool) {
			switch authentication.GetAuthenticationType() {
			case "KubernetesStandard", "None":
				a, ok := authentication.(*machines.KubernetesStandardAuthentication)
				if !ok || a == nil {
					return nil, false
				}
				return map[string]any{"account_id": a.AccountID}, true
			}
			return nil, false
		},
		expand: func(values map[string]attr.Value) machines.IKubernetesAuthentication {
			return &machines.KubernetesStandardAuthentication{
				AccountID:          authenticationString(values, "account_id"),
				AuthenticationType: "KubernetesStandard",
			}
		},
	},
	"aws_account_authentication": {
		attributes: map[string]kubernetesAuthenticationAttribute{
			"account_id":                   requiredAuthenticationString(),
			"assume_role":                  optionalAuthenticationBool(),
			"assume_role_external_id":      optionalAuthenticationString(),
			"assume_role_session_duration": {attributeType: types.Int64Type},
			"assumed_role_arn":             optionalAuthenticationString(),
			"assumed_role_session":         optionalAuthenticationString(),
			"cluster_name":                 requiredAuthenticationString(),
			"use_instance_role":            optionalAuthenticationBool(),
		},
		flatten: func(authentication machines.IKubernetesAuthentication) (map[string]any, bool) {
			a, ok := authentication.(*machines.KubernetesAwsAuthentication)
			if !ok || a == nil || authentication.GetAuthenticationType() != "KubernetesAws" {
				return nil, false
			}
			return map[string]any{
				"account_id":                   a.AccountID,
				"assume_role":                  a.AssumeRole,
				"assume_role_external_id":      a.AssumeRoleExternalID,
				"assume_role_session_duration": int64(a.AssumeRoleSessionDuration),
				"assumed_role_arn":             a.AssumedRoleARN,
				"assumed_role_session":         a.AssumedRoleSession,
				"cluster_name":                 a.ClusterName,
				"use_instance_role":            a.UseInstanceRole,
			}, true
		},
		expand: func(values map[string]attr.Value) machines.IKubernetesAuthentication {
			authentication := machines.NewKubernetesAwsAuthentication()
			authentication.AccountID = authenticationString(values, "account_id")
			authentication.AssumedRoleARN = authenticationString(values, "assumed_role_arn")
			authentication.AssumedRoleSession = authenticationString(values, "assumed_role_session")
			authentication.AssumeRole = authenticationBool(values, "assume_role")
			authentication.AssumeRoleExternalID = authenticationString(values, "assume_role_external_id")
			authentication.AssumeRoleSessionDuration = authenticationInt(values, "assume_role_session_duration")
			authentication.AuthenticationType = "KubernetesAws"
			authentication.ClusterName = authenticationString(values, "cluster_name")
			authentication.UseInstanceRole = authenticationBool(values, "use_instance_role")
			return authentication
		},
	},
	"azure_service_principal_authentication": {
		attributes: map[string]kubernetesAuthenticationAttribute{
			"account_id":             requiredAuthenticationString(),
			"admin_login":            optionalAuthenticationString(),
			"cluster_name":           requiredAuthenticationString(),
			"cluster_resource_group": requiredAuthenticationString(),
		},
		flatten: func(authentication machines.IKubernetesAuthentication) (map[string]any, bool) {
			a, ok := authentication.(*machines.KubernetesAzureAuthentication)
			if !ok || a == nil || authentication.GetAuthenticationType() != "KubernetesAzure" {
				return nil, false
			}
			return map[string]any{
				"account_id":             a.AccountID,
				"admin_login":            a.AdminLogin,
				"cluster_name":           a.ClusterName,
				"cluster_resource_group": a.ClusterResourceGroup,
			}, true
		},
		expand: func(values map[string]attr.Value) machines.IKubernetesAuthentication {
			authentication := machines.NewKubernetesAzureAuthentication()
			authentication.AccountID = authenticationString(values, "account_id")
			authentication.AuthenticationType = "KubernetesAzure"
			authentication.ClusterName = authenticationString(values, "cluster_name")
			authentication.ClusterResourceGroup = authenticationString(values, "cluster_resource_group")
			authentication.AdminLogin = authenticationString(values, "admin_login")
			return authentication
		},
	},
	"certificate_authentication": {
		attributes: map[string]kubernetesAuthenticationAttribute{
			"client_certificate": optionalAuthenticationString(),
		},
		flatten: func(authentication machines.IKubernetesAuthentication) (map[string]any, bool) {
			a, ok := authentication.(*machines.KubernetesCertificateAuthentication)
			if !ok || a == nil || authentication.GetAuthenticationType() != "KubernetesCertificate" {
				return nil, false
			}
			return map[string]any{"client_certificate": a.ClientCertificate}, true
		},
		expand: func(values map[string]attr.Value) machines.IKubernetesAuthentication {
			return &machines.KubernetesCertificateAuthentication{
				AuthenticationType: "KubernetesCertificate",
				ClientCertificate:  authenticationString(values, "client_certificate"),
			}
		},
	},
	"gcp_account_authentication": {
		attributes: map[string]kubernetesAuthenticationAttribute{
			"account_id":                  requiredAuthenticationString(),
			"cluster_name":                requiredAuthenticationString(),
			"impersonate_service_account": optionalAuthenticationBool(),
			"project":                     requiredAuthenticationString(),
			"region":                      optionalAuthenticationString(),
			"service_account_emails":      optionalAuthenticationString(),
			"use_vm_service_account":      optionalAuthenticationBool(),
			"zone":                        optionalAuthenticationString(),
		},
		flatten: func(authentication machines.IKubernetesAuthentication) (map[string]any, bool) {
			a, ok := authentication.(*machines.KubernetesGcpAuthentication)
			if !ok || a == nil || authentication.GetAuthenticationType() != "KubernetesGoogleCloud" {
				return nil, false
			}
			return map[string]any{
				"account_id":                  a.AccountID,
				"cluster_name":                a.ClusterName,
				"impersonate_service_account": a.ImpersonateServiceAccount,
				"project":                     a.Project,
				"region":                      a.Region,
				"service_account_emails":      a.ServiceAccountEmails,
				"use_vm_service_account":      a.UseVmServiceAccount,
				"zone":                        a.Zone,
			}, true
		},
		expand: func(values map[string]attr.Value) machines.IKubernetesAuthentication {
			authentication := machines.NewKubernetesGcpAuthentication()
			authentication.AccountID = authenticationString(values, "account_id")
			authentication.ClusterName = authenticationString(values, "cluster_name")
			authentication.ImpersonateServiceAccount = authenticationBool(values, "impersonate_service_account")
			authentication.Project = authenticationString(values, "project")
			authentication.Region = authenticationString(values, "region")
			authentication.ServiceAccountEmails = authenticationString(values, "service_account_emails")
			authentication.UseVmServiceAccount = authenticationBool(values, "use_vm_service_account")
			authentication.Zone = authenticationString(values, "zone")
			return authentication
		},
	},
	"pod_authentication": {
		attributes: map[string]kubernetesAuthenticationAttribute{
			"token_path": requiredAuthenticationString(),
		},
		flatten: func(authentication machines.IKubernetesAuthentication) (map[string]any, bool) {
			a, ok := authentication.(*machines.KubernetesPodAuthentication)
			if !ok || a == nil || authentication.GetAuthenticationType() != "KubernetesPodService" {
				return nil, false
			}
			return map[string]any{"token_path": a.TokenPath}, true
		},
		expand: func(values map[string]attr.Value) machines.IKubernetesAuthentication {
			return &machines.KubernetesPodAuthentication{
				AuthenticationType: "KubernetesPodService",
				TokenPath:          authenticationString(values, "token_path"),
			}
		},
	},
}

// KubernetesClusterAuthenticationBlockNames lists the mutually exclusive authentication blocks, in the order the SDK
// listed them in ExactlyOneOf.
var KubernetesClusterAuthenticationBlockNames = []string{
	"pod_authentication",
	"authentication",
	"aws_account_authentication",
	"azure_service_principal_authentication",
	"certificate_authentication",
	"gcp_account_authentication",
}

func (b kubernetesAuthenticationBlock) attributeTypes() map[string]attr.Type {
	attributeTypes := make(map[string]attr.Type, len(b.attributes))
	for name, attribute := range b.attributes {
		attributeTypes[name] = attribute.attributeType
	}
	return attributeTypes
}

func (b kubernetesAuthenticationBlock) resourceBlock() resourceSchema.ListNestedBlock {
	attributes := make(map[string]resourceSchema.Attribute, len(b.attributes))
	for name, attribute := range b.attributes {
		switch attribute.attributeType {
		case types.BoolType:
			attributes[name] = resourceSchema.BoolAttribute{Optional: true}
		case types.Int64Type:
			attributes[name] = resourceSchema.Int64Attribute{Optional: true}
		default:
			attributes[name] = resourceSchema.StringAttribute{Optional: !attribute.required, Required: attribute.required}
		}
	}
	return resourceSchema.ListNestedBlock{
		NestedObject: resourceSchema.NestedBlockObject{Attributes: attributes},
		Validators:   []validator.List{listvalidator.SizeAtMost(1)},
	}
}

func (b kubernetesAuthenticationBlock) listType() types.ListType {
	return types.ListType{ElemType: types.ObjectType{AttrTypes: b.attributeTypes()}}
}

// mapValues returns the block to store for API values. With keepNull, optional values keep the prior representation
// of an unset value (null) when the API returns a zero value. Data source items hold zero values, as the SDK did.
// A missing prior value is a zero attr value, which is null.
func (b kubernetesAuthenticationBlock) mapValues(values map[string]any, prior map[string]attr.Value, keepNull bool) types.List {
	attributeTypes := b.attributeTypes()
	object := make(map[string]attr.Value, len(values))
	for name, attribute := range b.attributes {
		switch value := values[name].(type) {
		case bool:
			priorValue, _ := prior[name].(types.Bool)
			object[name] = types.BoolValue(value)
			if keepNull {
				object[name] = util.BoolKeepingNull(priorValue, value)
			}
		case int64:
			priorValue, _ := prior[name].(types.Int64)
			object[name] = types.Int64Value(value)
			if keepNull {
				object[name] = util.Int64KeepingNull(priorValue, value)
			}
		default:
			text, _ := value.(string)
			priorValue, _ := prior[name].(types.String)
			object[name] = types.StringValue(text)
			if keepNull && !attribute.required {
				object[name] = util.StringKeepingNull(priorValue, text)
			}
		}
	}
	return types.ListValueMust(types.ObjectType{AttrTypes: attributeTypes}, []attr.Value{types.ObjectValueMust(attributeTypes, object)})
}

func (s KubernetesClusterDeploymentTargetSchema) GetResourceSchema() resourceSchema.Schema {
	attributes := GetDeploymentTargetResourceAttributes()
	for _, name := range []string{"cluster_certificate", "cluster_certificate_path", "container_options", "default_worker_pool_id", "namespace", "proxy_id"} {
		attributes[name] = resourceSchema.StringAttribute{Optional: true}
	}
	attributes["cluster_url"] = resourceSchema.StringAttribute{Required: true}
	attributes["running_in_container"] = resourceSchema.BoolAttribute{Optional: true}
	attributes["skip_tls_verification"] = resourceSchema.BoolAttribute{Optional: true}

	blocks := map[string]resourceSchema.Block{
		"container": resourceSchema.ListNestedBlock{
			NestedObject: resourceSchema.NestedBlockObject{
				Attributes: map[string]resourceSchema.Attribute{
					"dockerfile": resourceSchema.StringAttribute{Optional: true},
					"feed_id":    resourceSchema.StringAttribute{Optional: true},
					"git_url":    resourceSchema.StringAttribute{Optional: true},
					"image":      resourceSchema.StringAttribute{Optional: true},
				},
			},
		},
		"endpoint": GetDeploymentTargetEndpointResourceBlock(),
	}
	for name, block := range kubernetesAuthenticationBlocks {
		blocks[name] = block.resourceBlock()
	}

	return resourceSchema.Schema{
		Description: "This resource manages Kubernetes cluster deployment targets in Octopus Deploy.",
		Attributes:  attributes,
		Blocks:      blocks,
		Version:     DeploymentTargetSchemaVersion,
	}
}

func (s KubernetesClusterDeploymentTargetSchema) GetDatasourceSchema() datasourceSchema.Schema {
	attributes := GetDeploymentTargetsQueryDatasourceAttributes()
	attributes["kubernetes_cluster_deployment_targets"] = GetDeploymentTargetsResultDatasourceAttribute(
		"A list of Kubernetes cluster deployment targets that match the filter(s).",
		GetKubernetesClusterDeploymentTargetElementAttributeTypes(),
	)

	return datasourceSchema.Schema{
		Description: "Provides information about existing Kubernetes cluster deployment targets.",
		Attributes:  attributes,
	}
}

// DropSdkKubernetesClusterDeploymentTargetBlock is the dropBlock rule of util.SdkStateUpgrader for Kubernetes cluster
// targets. On top of the shared output blocks, the SDK filled container in from the API when it was not configured, so
// a container holding no value is emptied.
func DropSdkKubernetesClusterDeploymentTargetBlock(blockName string, elements []any) bool {
	if DropSdkDeploymentTargetOutputBlock(blockName, elements) {
		return true
	}
	if blockName != "container" {
		return false
	}
	for _, element := range elements {
		container, _ := element.(map[string]any)
		for _, value := range container {
			if s, ok := value.(string); ok && s != "" {
				return false
			}
		}
	}
	return true
}

// KubernetesClusterAuthenticationValidator checks that exactly one authentication block is configured, as the SDK's
// ExactlyOneOf did.
type KubernetesClusterAuthenticationValidator struct{}

var _ resource.ConfigValidator = KubernetesClusterAuthenticationValidator{}

func (v KubernetesClusterAuthenticationValidator) Description(_ context.Context) string {
	return fmt.Sprintf("exactly one of `%s` must be specified", strings.Join(KubernetesClusterAuthenticationBlockNames, ","))
}

func (v KubernetesClusterAuthenticationValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v KubernetesClusterAuthenticationValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var configured []string
	for _, name := range KubernetesClusterAuthenticationBlockNames {
		var list types.List
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(name), &list)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if list.IsUnknown() {
			// The block is dynamic and not known yet; it cannot be checked until it is.
			return
		}
		if !list.IsNull() && len(list.Elements()) > 0 {
			configured = append(configured, name)
		}
	}

	if len(configured) != 1 {
		resp.Diagnostics.AddAttributeError(
			path.Root(KubernetesClusterAuthenticationBlockNames[0]),
			"Invalid combination of arguments",
			fmt.Sprintf("%s, but %d were specified", v.Description(ctx), len(configured)),
		)
	}
}

func ExpandKubernetesClusterDeploymentTarget(model KubernetesClusterDeploymentTargetModel) *machines.DeploymentTarget {
	clusterURL, _ := url.Parse(model.ClusterURL.ValueString())
	endpoint := machines.NewKubernetesEndpoint(clusterURL)

	for _, name := range KubernetesClusterAuthenticationBlockNames {
		if values := firstListObject(model.authenticationBlock(name)); values != nil {
			endpoint.Authentication = kubernetesAuthenticationBlocks[name].expand(values)
			break
		}
	}

	endpoint.ClusterCertificate = model.ClusterCertificate.ValueString()
	endpoint.ClusterCertificatePath = model.ClusterCertificatePath.ValueString()
	endpoint.Container = expandKubernetesClusterContainer(model.Container)
	endpoint.ContainerOptions = model.ContainerOptions.ValueString()
	endpoint.DefaultWorkerPoolID = model.DefaultWorkerPoolID.ValueString()
	endpoint.Namespace = model.Namespace.ValueString()
	endpoint.ProxyID = model.ProxyID.ValueString()
	endpoint.RunningInContainer = model.RunningInContainer.ValueBool()
	endpoint.SkipTLSVerification = model.SkipTLSVerification.ValueBool()

	return ExpandDeploymentTarget(model.DeploymentTargetModel, endpoint)
}

func (m *KubernetesClusterDeploymentTargetModel) authenticationBlock(name string) types.List {
	switch name {
	case "authentication":
		return m.Authentication
	case "aws_account_authentication":
		return m.AwsAccountAuthentication
	case "azure_service_principal_authentication":
		return m.AzureServicePrincipalAuthentication
	case "certificate_authentication":
		return m.CertificateAuthentication
	case "gcp_account_authentication":
		return m.GcpAccountAuthentication
	case "pod_authentication":
		return m.PodAuthentication
	}
	return types.ListNull(types.ObjectType{})
}

func (m *KubernetesClusterDeploymentTargetModel) setAuthenticationBlock(name string, list types.List) {
	switch name {
	case "authentication":
		m.Authentication = list
	case "aws_account_authentication":
		m.AwsAccountAuthentication = list
	case "azure_service_principal_authentication":
		m.AzureServicePrincipalAuthentication = list
	case "certificate_authentication":
		m.CertificateAuthentication = list
	case "gcp_account_authentication":
		m.GcpAccountAuthentication = list
	case "pod_authentication":
		m.PodAuthentication = list
	}
}

// firstListObject returns the attributes of the first object of a block list, or nil when the block is absent.
func firstListObject(list types.List) map[string]attr.Value {
	if list.IsNull() || list.IsUnknown() || len(list.Elements()) == 0 {
		return nil
	}
	object, ok := list.Elements()[0].(types.Object)
	if !ok || object.IsNull() || object.IsUnknown() {
		return nil
	}
	return object.Attributes()
}

func expandKubernetesClusterContainer(list types.List) *deployments.DeploymentActionContainer {
	values := firstListObject(list)
	if values == nil {
		return nil
	}
	return &deployments.DeploymentActionContainer{
		Dockerfile: authenticationString(values, "dockerfile"),
		FeedID:     authenticationString(values, "feed_id"),
		GitUrl:     authenticationString(values, "git_url"),
		Image:      authenticationString(values, "image"),
	}
}

// FlattenKubernetesClusterDeploymentTarget writes an API Kubernetes cluster target into the model, which holds the plan
// (refresh false) or the prior state (refresh true). See FlattenDeploymentTarget and the comment at the top of this
// file for the blocks.
func FlattenKubernetesClusterDeploymentTarget(ctx context.Context, model *KubernetesClusterDeploymentTargetModel, deploymentTarget *machines.DeploymentTarget, refresh bool) diag.Diagnostics {
	var diags diag.Diagnostics
	endpoint, err := machines.ToEndpointResource(deploymentTarget.Endpoint)
	if err != nil {
		diags.AddError("unable to read the Kubernetes cluster deployment target endpoint", err.Error())
		return diags
	}

	imported := IsImportedDeploymentTarget(model.DeploymentTargetModel)
	clusterURL := ""
	if endpoint.ClusterURL != nil {
		clusterURL = endpoint.ClusterURL.String()
	}

	FlattenDeploymentTarget(&model.DeploymentTargetModel, deploymentTarget, refresh)
	model.ClusterCertificate = ValueAfterApply(refresh, model.ClusterCertificate, util.StringKeepingNull(model.ClusterCertificate, endpoint.ClusterCertificate))
	model.ClusterCertificatePath = ValueAfterApply(refresh, model.ClusterCertificatePath, util.StringKeepingNull(model.ClusterCertificatePath, endpoint.ClusterCertificatePath))
	model.ClusterURL = ValueAfterApply(refresh, model.ClusterURL, types.StringValue(clusterURL))
	model.ContainerOptions = ValueAfterApply(refresh, model.ContainerOptions, util.StringKeepingNull(model.ContainerOptions, endpoint.ContainerOptions))
	model.DefaultWorkerPoolID = ValueAfterApply(refresh, model.DefaultWorkerPoolID, util.StringKeepingNull(model.DefaultWorkerPoolID, endpoint.DefaultWorkerPoolID))
	model.Endpoint = KeepConfiguredEndpoint(ctx, model.Endpoint)
	model.Namespace = ValueAfterApply(refresh, model.Namespace, util.StringKeepingNull(model.Namespace, endpoint.Namespace))
	model.ProxyID = ValueAfterApply(refresh, model.ProxyID, util.StringKeepingNull(model.ProxyID, endpoint.ProxyID))
	model.RunningInContainer = ValueAfterApply(refresh, model.RunningInContainer, util.BoolKeepingNull(model.RunningInContainer, endpoint.RunningInContainer))
	model.SkipTLSVerification = ValueAfterApply(refresh, model.SkipTLSVerification, util.BoolKeepingNull(model.SkipTLSVerification, endpoint.SkipTLSVerification))
	model.Container = mapKubernetesClusterContainer(model.Container, endpoint.Container, refresh, imported)
	mapKubernetesClusterAuthentication(model, endpoint.Authentication, refresh)
	return diags
}

// mapKubernetesClusterAuthentication sets the authentication blocks. After create and update they keep the plan. On
// read the block of the server's authentication type takes the API values and the others are emptied; when the server
// returns no known authentication type the blocks keep their prior value, as the SDK did.
func mapKubernetesClusterAuthentication(model *KubernetesClusterDeploymentTargetModel, authentication machines.IKubernetesAuthentication, refresh bool) {
	for _, name := range KubernetesClusterAuthenticationBlockNames {
		block := kubernetesAuthenticationBlocks[name]
		current := model.authenticationBlock(name)
		if current.IsNull() || current.IsUnknown() {
			model.setAuthenticationBlock(name, types.ListValueMust(block.listType().ElemType, []attr.Value{}))
		}
	}
	if !refresh || authentication == nil {
		return
	}

	matched := ""
	var values map[string]any
	for _, name := range KubernetesClusterAuthenticationBlockNames {
		if v, ok := kubernetesAuthenticationBlocks[name].flatten(authentication); ok {
			matched, values = name, v
			break
		}
	}
	if matched == "" {
		return
	}

	for _, name := range KubernetesClusterAuthenticationBlockNames {
		block := kubernetesAuthenticationBlocks[name]
		if name != matched {
			model.setAuthenticationBlock(name, types.ListValueMust(block.listType().ElemType, []attr.Value{}))
			continue
		}
		model.setAuthenticationBlock(name, block.mapValues(values, firstListObject(model.authenticationBlock(name)), true))
	}
}

func getKubernetesClusterContainerAttributeTypes() map[string]attr.Type {
	return GetDeploymentActionContainerAttributeTypes()
}

// mapKubernetesClusterContainer returns the container block to store. It is kept as configured after create and
// update, and refreshed from the API on read while it is configured. An import reads it when the server holds a
// container with any value.
func mapKubernetesClusterContainer(prior types.List, container *deployments.DeploymentActionContainer, refresh bool, imported bool) types.List {
	attributeTypes := getKubernetesClusterContainerAttributeTypes()
	elementType := types.ObjectType{AttrTypes: attributeTypes}
	empty := types.ListValueMust(elementType, []attr.Value{})

	priorValues := firstListObject(prior)
	if !refresh {
		if priorValues == nil {
			return empty
		}
		return prior
	}
	if container == nil {
		return empty
	}

	hasValue := container.Dockerfile != "" || container.FeedID != "" || container.GitUrl != "" || container.Image != ""
	switch {
	case priorValues != nil:
	case imported && hasValue:
	default:
		return empty
	}

	value := func(name string, apiValue string) attr.Value {
		priorValue, _ := priorValues[name].(types.String) // a missing value is the zero value, which is null
		return util.StringKeepingNull(priorValue, apiValue)
	}

	return types.ListValueMust(elementType, []attr.Value{types.ObjectValueMust(attributeTypes, map[string]attr.Value{
		"dockerfile": value("dockerfile", container.Dockerfile),
		"feed_id":    value("feed_id", container.FeedID),
		"git_url":    value("git_url", container.GitUrl),
		"image":      value("image", container.Image),
	})})
}

func GetKubernetesClusterDeploymentTargetElementAttributeTypes() map[string]attr.Type {
	attributeTypes := map[string]attr.Type{
		"cluster_certificate":      types.StringType,
		"cluster_certificate_path": types.StringType,
		"cluster_url":              types.StringType,
		"container":                types.ListType{ElemType: types.ObjectType{AttrTypes: getKubernetesClusterContainerAttributeTypes()}},
		"container_options":        types.StringType,
		"default_worker_pool_id":   types.StringType,
		"endpoint":                 GetDeploymentTargetEndpointListType(),
		"namespace":                types.StringType,
		"proxy_id":                 types.StringType,
		"running_in_container":     types.BoolType,
		"skip_tls_verification":    types.BoolType,
	}
	for name, block := range kubernetesAuthenticationBlocks {
		attributeTypes[name] = block.listType()
	}
	return mergeAttributeTypes(GetDeploymentTargetElementAttributeTypes(), attributeTypes)
}

func FlattenKubernetesClusterDeploymentTargetElement(deploymentTarget *machines.DeploymentTarget) (types.Object, diag.Diagnostics) {
	endpointList, diags := FlattenDeploymentTargetEndpointElement(deploymentTarget.Endpoint)
	endpoint, err := machines.ToEndpointResource(deploymentTarget.Endpoint)
	if err != nil {
		diags.AddError("unable to read the Kubernetes cluster deployment target endpoint", err.Error())
	}
	if diags.HasError() {
		return types.ObjectNull(GetKubernetesClusterDeploymentTargetElementAttributeTypes()), diags
	}

	clusterURL := ""
	if endpoint.ClusterURL != nil {
		clusterURL = endpoint.ClusterURL.String()
	}

	values := map[string]attr.Value{
		"cluster_certificate":      types.StringValue(endpoint.ClusterCertificate),
		"cluster_certificate_path": types.StringValue(endpoint.ClusterCertificatePath),
		"cluster_url":              types.StringValue(clusterURL),
		"container":                flattenDeploymentActionContainerElement(endpoint.Container),
		"container_options":        types.StringValue(endpoint.ContainerOptions),
		"default_worker_pool_id":   types.StringValue(endpoint.DefaultWorkerPoolID),
		"endpoint":                 endpointList,
		"namespace":                types.StringValue(endpoint.Namespace),
		"proxy_id":                 types.StringValue(endpoint.ProxyID),
		"running_in_container":     types.BoolValue(endpoint.RunningInContainer),
		"skip_tls_verification":    types.BoolValue(endpoint.SkipTLSVerification),
	}

	// Like the SDK, only the block of the server's authentication type is filled in.
	names := make([]string, 0, len(kubernetesAuthenticationBlocks))
	for name := range kubernetesAuthenticationBlocks {
		names = append(names, name)
	}
	sort.Strings(names)
	matched := false
	for _, name := range names {
		block := kubernetesAuthenticationBlocks[name]
		if endpoint.Authentication != nil && !matched {
			if blockValues, ok := block.flatten(endpoint.Authentication); ok {
				values[name] = block.mapValues(blockValues, nil, false)
				matched = true
				continue
			}
		}
		values[name] = types.ListValueMust(block.listType().ElemType, []attr.Value{})
	}

	object, objectDiags := NewDeploymentTargetElement(
		GetKubernetesClusterDeploymentTargetElementAttributeTypes(),
		FlattenDeploymentTargetElement(deploymentTarget),
		values,
	)
	diags.Append(objectDiags...)
	return object, diags
}

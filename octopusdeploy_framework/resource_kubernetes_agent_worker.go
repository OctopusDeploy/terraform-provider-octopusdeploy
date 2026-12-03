package octopusdeploy_framework

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/workers"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/internal/errors"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const kubernetesTentacleCommunicationStyle = "KubernetesTentacle"

type kubernetesAgentWorkerResource struct {
	*Config
}

func NewKubernetesAgentWorkerResource() resource.Resource {
	return &kubernetesAgentWorkerResource{}
}

var _ resource.ResourceWithImportState = &kubernetesAgentWorkerResource{}

func (r *kubernetesAgentWorkerResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.KubernetesAgentWorkerResourceName)
}

func (r *kubernetesAgentWorkerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schemas.KubernetesAgentWorkerSchema{}.GetResourceSchema()
}

func (r *kubernetesAgentWorkerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.Config = ResourceConfiguration(req, resp)
}

func (r *kubernetesAgentWorkerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *kubernetesAgentWorkerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan schemas.KubernetesAgentWorkerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	worker, diags := expandKubernetesAgentWorker(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Create(ctx, "kubernetes agent worker", worker.Name)

	createdWorker, err := workers.Add(r.Config.Client, worker)
	if err != nil {
		resp.Diagnostics.AddError("unable to create kubernetes agent worker", err.Error())
		return
	}

	state, diags := flattenKubernetesAgentWorkerResource(ctx, createdWorker, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Created(ctx, "kubernetes agent worker", createdWorker.GetID())
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *kubernetesAgentWorkerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state schemas.KubernetesAgentWorkerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Reading(ctx, "kubernetes agent worker", state.ID.ValueString())

	worker, err := workers.GetByID(r.Config.Client, state.SpaceID.ValueString(), state.ID.ValueString())
	if err != nil {
		if err := errors.ProcessApiErrorV2(ctx, resp, &state, err, "kubernetes agent worker"); err != nil {
			resp.Diagnostics.AddError("unable to load kubernetes agent worker", err.Error())
		}
		return
	}

	newState, diags := flattenKubernetesAgentWorkerResource(ctx, worker, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Read(ctx, "kubernetes agent worker", worker.GetID())
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *kubernetesAgentWorkerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state schemas.KubernetesAgentWorkerResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	worker, diags := expandKubernetesAgentWorker(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	worker.ID = state.ID.ValueString()

	util.Update(ctx, "kubernetes agent worker", worker.ID)

	updatedWorker, err := workers.Update(r.Config.Client, worker)
	if err != nil {
		resp.Diagnostics.AddError("unable to update kubernetes agent worker", err.Error())
		return
	}

	newState, diags := flattenKubernetesAgentWorkerResource(ctx, updatedWorker, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Updated(ctx, "kubernetes agent worker", updatedWorker.GetID())
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *kubernetesAgentWorkerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state schemas.KubernetesAgentWorkerResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	util.Delete(ctx, "kubernetes agent worker", state.ID.ValueString())

	if err := workers.DeleteByID(r.Config.Client, state.SpaceID.ValueString(), state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("unable to delete kubernetes agent worker", err.Error())
		return
	}

	util.Deleted(ctx, "kubernetes agent worker", state.ID.ValueString())
}

func expandKubernetesAgentWorker(ctx context.Context, model *schemas.KubernetesAgentWorkerResourceModel) (*machines.Worker, diag.Diagnostics) {
	var diags diag.Diagnostics

	uri, _ := url.Parse(model.Uri.ValueString())
	thumbprint := model.Thumbprint.ValueString()

	endpoint := machines.NewKubernetesTentacleEndpoint(uri, thumbprint, model.UpgradeLocked.ValueBool(), model.CommunicationMode.ValueString(), "")

	worker := machines.NewWorker(model.Name.ValueString(), endpoint)
	worker.IsDisabled = model.IsDisabled.ValueBool()
	worker.Thumbprint = thumbprint
	worker.SpaceID = model.SpaceID.ValueString()
	worker.MachinePolicyID = model.MachinePolicyID.ValueString()

	if !model.WorkerPoolIDs.IsNull() && !model.WorkerPoolIDs.IsUnknown() {
		var workerPoolIDs []string
		diags.Append(model.WorkerPoolIDs.ElementsAs(ctx, &workerPoolIDs, false)...)
		if len(workerPoolIDs) > 0 {
			worker.WorkerPoolIDs = workerPoolIDs
		}
	}

	return worker, diags
}

// flattenKubernetesAgentWorkerResource reads a worker into state. Like the SDK, it keeps the casing of a URI from the
// plan or prior state when the server only changed its case, and it never reads upgrade_locked back.
func flattenKubernetesAgentWorkerResource(ctx context.Context, worker *machines.Worker, prior *schemas.KubernetesAgentWorkerResourceModel) (schemas.KubernetesAgentWorkerResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics

	endpoint, ok := worker.Endpoint.(*machines.KubernetesTentacleEndpoint)
	if !ok || worker.Endpoint.GetCommunicationStyle() != kubernetesTentacleCommunicationStyle {
		diags.AddError("unable to load kubernetes agent worker", fmt.Sprintf("worker %s is not a Kubernetes agent worker", worker.GetID()))
		return schemas.KubernetesAgentWorkerResourceModel{}, diags
	}

	values := flattenKubernetesAgentWorkerValues(worker, endpoint)

	model := schemas.KubernetesAgentWorkerResourceModel{
		SpaceID:                  values.spaceID,
		Name:                     values.name,
		CommunicationMode:        values.communicationMode,
		MachinePolicyID:          values.machinePolicyID,
		Thumbprint:               values.thumbprint,
		Uri:                      values.uri,
		UpgradeLocked:            prior.UpgradeLocked,
		IsDisabled:               values.isDisabled,
		AgentVersion:             values.agentVersion,
		AgentTentacleVersion:     values.agentTentacleVersion,
		AgentUpgradeStatus:       values.agentUpgradeStatus,
		AgentHelmReleaseName:     values.agentHelmReleaseName,
		AgentKubernetesNamespace: values.agentKubernetesNamespace,
	}
	model.ID = types.StringValue(worker.GetID())

	if !prior.Uri.IsNull() && !prior.Uri.IsUnknown() && strings.EqualFold(prior.Uri.ValueString(), values.uri.ValueString()) {
		model.Uri = prior.Uri
	}

	// The server sorts worker pool IDs. Keep the planned or prior order when it holds the same IDs.
	model.WorkerPoolIDs = util.StringListKeepingOrder(prior.WorkerPoolIDs, worker.WorkerPoolIDs)

	return model, diags
}

type kubernetesAgentWorkerValues struct {
	spaceID                  types.String
	name                     types.String
	communicationMode        types.String
	machinePolicyID          types.String
	thumbprint               types.String
	uri                      types.String
	isDisabled               types.Bool
	agentVersion             types.String
	agentTentacleVersion     types.String
	agentUpgradeStatus       types.String
	agentHelmReleaseName     types.String
	agentKubernetesNamespace types.String
}

// flattenKubernetesAgentWorkerValues holds what the SDK flattened for both the resource and the data source. The
// agent details are empty until the agent reports them, as the SDK stored them.
func flattenKubernetesAgentWorkerValues(worker *machines.Worker, endpoint *machines.KubernetesTentacleEndpoint) kubernetesAgentWorkerValues {
	values := kubernetesAgentWorkerValues{
		spaceID:                  types.StringValue(worker.SpaceID),
		name:                     types.StringValue(worker.Name),
		machinePolicyID:          types.StringValue(worker.MachinePolicyID),
		isDisabled:               types.BoolValue(worker.IsDisabled),
		communicationMode:        types.StringValue(""),
		thumbprint:               types.StringValue(""),
		uri:                      types.StringValue(""),
		agentVersion:             types.StringValue(""),
		agentTentacleVersion:     types.StringValue(""),
		agentUpgradeStatus:       types.StringValue(""),
		agentHelmReleaseName:     types.StringValue(""),
		agentKubernetesNamespace: types.StringValue(""),
	}

	if configuration := endpoint.TentacleEndpointConfiguration; configuration != nil {
		values.thumbprint = types.StringValue(configuration.Thumbprint)
		values.communicationMode = types.StringValue(configuration.CommunicationMode)
		if configuration.URI != nil {
			values.uri = types.StringValue(configuration.URI.String())
		}
	}

	if details := endpoint.KubernetesAgentDetails; details != nil {
		values.agentVersion = types.StringValue(details.AgentVersion)
		values.agentTentacleVersion = types.StringValue(details.TentacleVersion)
		values.agentUpgradeStatus = types.StringValue(details.UpgradeStatus)
		values.agentHelmReleaseName = types.StringValue(details.HelmReleaseName)
		values.agentKubernetesNamespace = types.StringValue(details.KubernetesNamespace)
	}

	return values
}

func flattenKubernetesAgentWorkerDataSource(ctx context.Context, worker *machines.Worker) (attr.Value, diag.Diagnostics) {
	var diags diag.Diagnostics

	endpoint, ok := worker.Endpoint.(*machines.KubernetesTentacleEndpoint)
	if !ok {
		return nil, diags
	}

	values := flattenKubernetesAgentWorkerValues(worker, endpoint)

	workerPoolIDs, d := types.ListValueFrom(ctx, types.StringType, worker.WorkerPoolIDs)
	diags.Append(d...)

	object, d := types.ObjectValue(schemas.KubernetesAgentWorkerObjectType(), map[string]attr.Value{
		"agent_helm_release_name":    values.agentHelmReleaseName,
		"agent_kubernetes_namespace": values.agentKubernetesNamespace,
		"agent_tentacle_version":     values.agentTentacleVersion,
		"agent_upgrade_status":       values.agentUpgradeStatus,
		"agent_version":              values.agentVersion,
		"communication_mode":         values.communicationMode,
		"id":                         types.StringValue(worker.GetID()),
		"is_disabled":                values.isDisabled,
		"machine_policy_id":          values.machinePolicyID,
		"name":                       values.name,
		"space_id":                   values.spaceID,
		"thumbprint":                 values.thumbprint,
		"upgrade_locked":             types.BoolValue(false), // the SDK never read it, so it reported false
		"uri":                        values.uri,
		"worker_pool_ids":            workerPoolIDs,
	})
	diags.Append(d...)

	return object, diags
}

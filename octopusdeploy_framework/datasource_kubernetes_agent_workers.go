package octopusdeploy_framework

import (
	"context"
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/workers"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type kubernetesAgentWorkersDataSource struct {
	*Config
}

func NewKubernetesAgentWorkersDataSource() datasource.DataSource {
	return &kubernetesAgentWorkersDataSource{}
}

func (*kubernetesAgentWorkersDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.KubernetesAgentWorkersDataSourceName)
}

func (*kubernetesAgentWorkersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.KubernetesAgentWorkerSchema{}.GetDatasourceSchema()
}

func (d *kubernetesAgentWorkersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *kubernetesAgentWorkersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.KubernetesAgentWorkersDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	query := machines.WorkersQuery{
		CommunicationStyles: []string{kubernetesTentacleCommunicationStyle},
		HealthStatuses:      util.ExpandStringList(data.HealthStatuses),
		IDs:                 util.GetIds(data.IDs),
		IsDisabled:          data.IsDisabled.ValueBool(),
		Name:                data.Name.ValueString(),
		PartialName:         data.PartialName.ValueString(),
		ShellNames:          util.ExpandStringList(data.ShellNames),
		Skip:                util.GetNumber(data.Skip),
		Take:                util.GetNumber(data.Take),
		Thumbprint:          data.Thumbprint.ValueString(),
	}

	util.DatasourceReading(ctx, "kubernetes agent workers", query)

	existingWorkers, err := workers.Get(d.Client, data.SpaceID.ValueString(), query)
	if err != nil {
		resp.Diagnostics.AddError("unable to load kubernetes agent workers", err.Error())
		return
	}

	util.DatasourceResultCount(ctx, "kubernetes agent workers", len(existingWorkers.Items))

	flattened := make([]attr.Value, 0, len(existingWorkers.Items))
	for _, worker := range existingWorkers.Items {
		value, diags := flattenKubernetesAgentWorkerDataSource(ctx, worker)
		resp.Diagnostics.Append(diags...)
		if value != nil {
			flattened = append(flattened, value)
		}
	}
	if resp.Diagnostics.HasError() {
		return
	}

	list, diags := types.ListValue(types.ObjectType{AttrTypes: schemas.KubernetesAgentWorkerObjectType()}, flattened)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.KubernetesAgentWorkers = list
	data.ID = types.StringValue("KubernetesAgentWorkers " + time.Now().UTC().String())

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

package octopusdeploy_framework

import (
	"context"
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/workerpools"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type workerPoolsDataSource struct {
	*Config
}

func NewWorkerPoolsDataSource() datasource.DataSource {
	return &workerPoolsDataSource{}
}

func (*workerPoolsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("worker_pools")
}

func (*workerPoolsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.WorkerPoolsSchema{}.GetDatasourceSchema()
}

func (d *workerPoolsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *workerPoolsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.WorkerPoolsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	query := workerpools.WorkerPoolsQuery{
		IDs:         util.GetIds(data.IDs),
		PartialName: data.PartialName.ValueString(),
		Skip:        util.GetNumber(data.Skip),
		Take:        util.GetNumber(data.Take),
	}
	name := data.Name.ValueString()

	util.DatasourceReading(ctx, "worker pools", query)

	existingWorkerPools, err := workerpools.Get(d.Client, data.SpaceID.ValueString(), query)
	if err != nil {
		resp.Diagnostics.AddError("unable to load worker pools", err.Error())
		return
	}

	items := existingWorkerPools.Items
	// The name filter is applied in memory, so when no paging was requested read every page;
	// otherwise a match beyond the first page is never found
	if name != "" && query.Skip == 0 && query.Take == 0 {
		for len(existingWorkerPools.Items) > 0 && len(items) < existingWorkerPools.TotalResults {
			query.Skip = len(items)
			existingWorkerPools, err = workerpools.Get(d.Client, data.SpaceID.ValueString(), query)
			if err != nil {
				resp.Diagnostics.AddError("unable to load worker pools", err.Error())
				return
			}
			items = append(items, existingWorkerPools.Items...)
		}
	}

	elementType := types.ObjectType{AttrTypes: schemas.WorkerPoolObjectType()}
	elements := []attr.Value{}
	for _, workerPool := range items {
		workerPoolResource, err := workerpools.ToWorkerPoolResource(workerPool)
		if err != nil {
			resp.Diagnostics.AddError("unable to load worker pools", err.Error())
			return
		}

		// The worker pools endpoint has no name filter, so filter in memory when a name is given.
		if name != "" && workerPoolResource.Name != name {
			continue
		}

		element, diags := types.ObjectValue(elementType.AttrTypes, map[string]attr.Value{
			"can_add_workers":  types.BoolValue(workerPoolResource.CanAddWorkers),
			"description":      types.StringValue(workerPoolResource.Description),
			"id":               types.StringValue(workerPoolResource.GetID()),
			"is_default":       types.BoolValue(workerPoolResource.IsDefault),
			"name":             types.StringValue(workerPoolResource.GetName()),
			"sort_order":       types.Int64Value(int64(workerPoolResource.SortOrder)),
			"space_id":         types.StringValue(workerPoolResource.SpaceID),
			"worker_pool_type": types.StringValue(string(workerPoolResource.WorkerPoolType)),
			"worker_type":      types.StringValue(workerPoolResource.WorkerType),
		})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		elements = append(elements, element)
	}

	util.DatasourceResultCount(ctx, "worker pools", len(elements))

	workerPools, diags := types.ListValue(elementType, elements)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.WorkerPools = workerPools
	data.ID = types.StringValue("Worker Pools " + time.Now().UTC().String())

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

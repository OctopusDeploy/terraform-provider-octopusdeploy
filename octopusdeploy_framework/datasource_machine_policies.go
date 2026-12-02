package octopusdeploy_framework

import (
	"context"
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machinepolicies"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type machinePoliciesDataSource struct {
	*Config
}

func NewMachinePoliciesDataSource() datasource.DataSource {
	return &machinePoliciesDataSource{}
}

func (*machinePoliciesDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.MachinePoliciesDataSourceName)
}

func (*machinePoliciesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.MachinePolicySchema{}.GetDatasourceSchema()
}

func (d *machinePoliciesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *machinePoliciesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.MachinePoliciesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	query := machinepolicies.MachinePoliciesQuery{
		IDs:         util.GetIds(data.IDs),
		PartialName: data.PartialName.ValueString(),
		Skip:        util.GetNumber(data.Skip),
		Take:        util.GetNumber(data.Take),
	}

	util.DatasourceReading(ctx, "machine policies", query)

	existingMachinePolicies, err := machinepolicies.Get(d.Client, data.SpaceID.ValueString(), query)
	if err != nil {
		resp.Diagnostics.AddError("unable to load machine policies", err.Error())
		return
	}

	util.DatasourceResultCount(ctx, "machine policies", len(existingMachinePolicies.Items))

	policies := make([]attr.Value, 0, len(existingMachinePolicies.Items))
	for _, machinePolicy := range existingMachinePolicies.Items {
		policies = append(policies, flattenMachinePolicyDataSource(machinePolicy))
	}

	list, diags := types.ListValue(types.ObjectType{AttrTypes: schemas.MachinePolicyObjectType()}, policies)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.MachinePolicies = list
	data.ID = types.StringValue("Machine Policies " + time.Now().UTC().String())

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

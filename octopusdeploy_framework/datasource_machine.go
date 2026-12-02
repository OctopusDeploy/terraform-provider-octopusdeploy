package octopusdeploy_framework

import (
	"context"
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type machineDataSource struct {
	*Config
}

func NewMachineDataSource() datasource.DataSource {
	return &machineDataSource{}
}

func (*machineDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("machine")
}

func (*machineDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.MachineSchema{}.GetDatasourceSchema()
}

func (d *machineDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

// Read looks the machine up by name in the provider's space. A name that matches no machine is not an error and leaves
// every value but name null. (The SDK returned a null object there, name included; Terraform only accepts that from
// SDK providers.)
func (d *machineDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config schemas.MachineDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	machineName := config.Name.ValueString()
	data := schemas.NewMachineDataSourceModel(config.Name)

	// The SDK read every page of the name lookup, so page through the results too.
	query := machines.MachinesQuery{Name: machineName, Take: 100}
	util.DatasourceReading(ctx, "machine", query)

	for {
		page, err := machines.Get(d.Client, "", query)
		if err != nil {
			resp.Diagnostics.AddError(fmt.Sprintf("error reading machine with name %s", machineName), err.Error())
			return
		}

		for _, machine := range page.Items {
			if machine.Name == machineName {
				resp.Diagnostics.Append(schemas.FlattenMachine(&data, machine)...)
				if !resp.Diagnostics.HasError() {
					resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
				}
				return
			}
		}

		query.Skip += len(page.Items)
		if len(page.Items) == 0 || query.Skip >= page.TotalResults {
			break
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

package octopusdeploy_framework

import (
	"context"
	"fmt"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/githubconnections"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type gitHubAppConnectionsDataSource struct {
	*Config
}

func NewGitHubAppConnectionsDataSource() datasource.DataSource {
	return &gitHubAppConnectionsDataSource{}
}

func (d *gitHubAppConnectionsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName(schemas.GitHubAppConnectionsDataSourceName)
}

func (d *gitHubAppConnectionsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.GetGitHubAppConnectionsDatasourceSchema()
}

func (d *gitHubAppConnectionsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *gitHubAppConnectionsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.GitHubAppConnectionsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	spaceID := data.SpaceID.ValueString()
	if spaceID == "" {
		spaceID = d.Client.GetSpaceID()
	}

	connections := []attr.Value{}
	const take = 100
	for skip := 0; ; skip += take {
		page, err := githubconnections.List(d.Client, spaceID, skip, take)
		if err != nil {
			resp.Diagnostics.AddError("Unable to read GitHub App connections", err.Error())
			return
		}
		for _, connection := range page.Connections {
			if connection == nil {
				continue
			}
			installation := githubconnections.Installation{}
			if connection.Installation != nil {
				installation = *connection.Installation
			}
			connections = append(connections, types.ObjectValueMust(schemas.GitHubAppConnectionAttributeTypes(), map[string]attr.Value{
				"id":               types.StringValue(connection.ID),
				"status":           types.StringValue(string(connection.Status)),
				"installation_id":  types.StringValue(installation.InstallationID),
				"account_id":       types.StringValue(installation.AccountID),
				"account_login":    types.StringValue(installation.AccountLogin),
				"account_type":     types.StringValue(installation.AccountType),
				"all_repositories": types.BoolValue(installation.AllRepositories),
			}))
		}
		if len(page.Connections) < take || skip+take >= page.TotalResults {
			break
		}
	}

	data.SpaceID = types.StringValue(spaceID)
	data.ID = types.StringValue(fmt.Sprintf("GitHub App connections %s", spaceID))
	data.Connections = types.ListValueMust(types.ObjectType{AttrTypes: schemas.GitHubAppConnectionAttributeTypes()}, connections)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

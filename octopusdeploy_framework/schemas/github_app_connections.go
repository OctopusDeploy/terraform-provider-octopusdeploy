package schemas

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const GitHubAppConnectionsDataSourceName = "github_app_connections"

type GitHubAppConnectionsDataSourceModel struct {
	ID          types.String `tfsdk:"id"`
	SpaceID     types.String `tfsdk:"space_id"`
	Connections types.List   `tfsdk:"connections"`
}

func GitHubAppConnectionAttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":               types.StringType,
		"status":           types.StringType,
		"installation_id":  types.StringType,
		"account_id":       types.StringType,
		"account_login":    types.StringType,
		"account_type":     types.StringType,
		"all_repositories": types.BoolType,
	}
}

func GetGitHubAppConnectionsDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{
		Description: "Provides information about the GitHub App connections in a space. Octopus creates a connection with the " +
			"GitHub account of the user who connects it, so connections are made in the Octopus UI rather than with Terraform. " +
			"Use a connection's ID as `github_connection_id` in Git dependencies and version-controlled projects.",
		Attributes: map[string]datasourceSchema.Attribute{
			"id":       GetIdDatasourceSchema(true),
			"space_id": GetSpaceIdDatasourceSchema("GitHub App connections", false),
			"connections": datasourceSchema.ListNestedAttribute{
				Description: "The GitHub App connections in the space.",
				Computed:    true,
				NestedObject: datasourceSchema.NestedAttributeObject{
					Attributes: map[string]datasourceSchema.Attribute{
						"id":               datasourceSchema.StringAttribute{Computed: true, Description: "The ID of the connection."},
						"status":           datasourceSchema.StringAttribute{Computed: true, Description: "The status of the connection, such as `Connected` or `InstallationSuspended`."},
						"installation_id":  datasourceSchema.StringAttribute{Computed: true, Description: "The ID of the GitHub App installation."},
						"account_id":       datasourceSchema.StringAttribute{Computed: true, Description: "The ID of the GitHub account the app is installed on."},
						"account_login":    datasourceSchema.StringAttribute{Computed: true, Description: "The login of the GitHub account the app is installed on."},
						"account_type":     datasourceSchema.StringAttribute{Computed: true, Description: "The type of the GitHub account, `User` or `Organization`."},
						"all_repositories": datasourceSchema.BoolAttribute{Computed: true, Description: "Whether the installation can reach every repository of the account."},
					},
				},
			},
		},
	}
}

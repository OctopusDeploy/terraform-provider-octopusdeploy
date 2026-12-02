package octopusdeploy_framework

import (
	"context"
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/teams"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type teamsDataSource struct {
	*Config
}

func NewTeamsDataSource() datasource.DataSource {
	return &teamsDataSource{}
}

func (*teamsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("teams")
}

func (*teamsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.TeamsSchema{}.GetDatasourceSchema()
}

func (d *teamsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *teamsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.TeamsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	query := teams.TeamsQuery{
		IDs:           util.GetIds(data.IDs),
		IncludeSystem: data.IncludeSystem.ValueBool(),
		PartialName:   data.PartialName.ValueString(),
		Spaces:        util.GetIds(data.Spaces),
		Skip:          util.GetNumber(data.Skip),
		Take:          util.GetNumber(data.Take),
	}

	util.DatasourceReading(ctx, "teams", query)

	// Teams are queried across spaces (the spaces filter), as the SDK data source did.
	existingTeams, err := d.Client.Teams.Get(query)
	if err != nil {
		resp.Diagnostics.AddError("unable to load teams", err.Error())
		return
	}

	util.DatasourceResultCount(ctx, "teams", len(existingTeams.Items))

	elementType := types.ObjectType{AttrTypes: schemas.TeamsTeamObjectType()}
	elements := make([]attr.Value, 0, len(existingTeams.Items))
	for _, team := range existingTeams.Items {
		element, diags := flattenTeamsDataSourceTeam(team)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		elements = append(elements, element)
	}

	teamsValue, diags := types.ListValue(elementType, elements)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.Teams = teamsValue
	data.ID = types.StringValue("Teams " + time.Now().UTC().String())

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func flattenTeamsDataSourceTeam(team *teams.Team) (attr.Value, diag.Diagnostics) {
	var diags diag.Diagnostics

	groupType := types.ObjectType{AttrTypes: schemas.TeamsExternalSecurityGroupObjectType()}
	groups := make([]attr.Value, 0, len(team.ExternalSecurityGroups))
	for _, group := range team.ExternalSecurityGroups {
		value, d := types.ObjectValue(groupType.AttrTypes, map[string]attr.Value{
			"display_id_and_name": types.BoolValue(group.DisplayIDAndName),
			"display_name":        types.StringValue(group.DisplayName),
			"id":                  types.StringValue(group.ID),
		})
		diags.Append(d...)
		groups = append(groups, value)
	}

	groupList, d := types.ListValue(groupType, groups)
	diags.Append(d...)

	users, d := types.SetValue(types.StringType, toStringValues(team.MemberUserIDs))
	diags.Append(d...)

	if diags.HasError() {
		return nil, diags
	}

	value, d := types.ObjectValue(schemas.TeamsTeamObjectType(), map[string]attr.Value{
		"can_be_deleted":          types.BoolValue(team.CanBeDeleted),
		"can_be_renamed":          types.BoolValue(team.CanBeRenamed),
		"can_change_members":      types.BoolValue(team.CanChangeMembers),
		"can_change_roles":        types.BoolValue(team.CanChangeRoles),
		"description":             types.StringValue(team.Description),
		"external_security_group": groupList,
		"id":                      types.StringValue(team.GetID()),
		"name":                    types.StringValue(team.Name),
		"space_id":                types.StringValue(team.SpaceID),
		"users":                   users,
	})
	diags.Append(d...)

	return value, diags
}

package octopusdeploy_framework

import (
	"context"
	"time"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/channels"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/resources"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type channelsDataSource struct {
	*Config
}

func NewChannelsDataSource() datasource.DataSource {
	return &channelsDataSource{}
}

func (*channelsDataSource) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = util.GetTypeName("channels")
}

func (*channelsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schemas.ChannelsSchema{}.GetDatasourceSchema()
}

func (d *channelsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.Config = DataSourceConfiguration(req, resp)
}

func (d *channelsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data schemas.ChannelsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	query := channels.Query{
		IDs:         util.GetIds(data.IDs),
		PartialName: data.PartialName.ValueString(),
		Skip:        util.GetNumber(data.Skip),
		Take:        util.GetNumber(data.Take),
	}
	projectID := data.ProjectID.ValueString()
	spaceID := data.SpaceID.ValueString()

	util.DatasourceReading(ctx, "channels", query)

	var existingChannels *resources.Resources[*channels.Channel]
	var err error
	if projectID != "" {
		// The project's channels endpoint has no IDs filter, so filter in memory when IDs are given.
		queryByProjectID := channels.QueryByProjectID{
			ProjectID:   projectID,
			PartialName: query.PartialName,
			Skip:        query.Skip,
			Take:        query.Take,
		}
		existingChannels, err = channels.GetByProjectID(d.Client, spaceID, queryByProjectID)
		// When no paging was requested, read every page so a match beyond the first page is found.
		if err == nil && len(query.IDs) > 0 && query.Skip == 0 && query.Take == 0 {
			page := existingChannels
			for len(page.Items) > 0 && len(existingChannels.Items) < page.TotalResults {
				queryByProjectID.Skip = len(existingChannels.Items)
				page, err = channels.GetByProjectID(d.Client, spaceID, queryByProjectID)
				if err != nil {
					break
				}
				existingChannels.Items = append(existingChannels.Items, page.Items...)
			}
		}
		if err == nil && len(query.IDs) > 0 {
			existingChannels.Items = util.SliceFilter(existingChannels.Items, func(channel *channels.Channel) bool {
				return util.SliceContains(query.IDs, channel.ID)
			})
		}
	} else {
		existingChannels, err = channels.Get(d.Client, spaceID, query)
	}
	if err != nil {
		resp.Diagnostics.AddError("unable to load channels", err.Error())
		return
	}

	util.DatasourceResultCount(ctx, "channels", len(existingChannels.Items))

	elementType := types.ObjectType{AttrTypes: schemas.ChannelsChannelObjectType()}
	elements := make([]attr.Value, 0, len(existingChannels.Items))
	for _, channel := range existingChannels.Items {
		element, diags := flattenChannelsDataSourceChannel(channel)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		elements = append(elements, element)
	}

	channelsValue, diags := types.ListValue(elementType, elements)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.Channels = channelsValue
	data.ID = types.StringValue("Channels " + time.Now().UTC().String())

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func flattenChannelsDataSourceChannel(channel *channels.Channel) (attr.Value, diag.Diagnostics) {
	var diags diag.Diagnostics

	packageType := types.ObjectType{AttrTypes: schemas.ChannelsActionPackageObjectType()}
	ruleType := types.ObjectType{AttrTypes: schemas.ChannelsRuleObjectType()}

	rules := make([]attr.Value, 0, len(channel.Rules))
	for _, rule := range channel.Rules {
		actionPackages := make([]attr.Value, 0, len(rule.ActionPackages))
		for _, actionPackage := range rule.ActionPackages {
			value, d := types.ObjectValue(packageType.AttrTypes, map[string]attr.Value{
				"deployment_action": types.StringValue(actionPackage.DeploymentAction),
				"package_reference": types.StringValue(actionPackage.PackageReference),
			})
			diags.Append(d...)
			actionPackages = append(actionPackages, value)
		}

		actionPackageList, d := types.ListValue(packageType, actionPackages)
		diags.Append(d...)

		value, d := types.ObjectValue(ruleType.AttrTypes, map[string]attr.Value{
			"action_package": actionPackageList,
			"id":             types.StringValue(rule.ID),
			"tag":            types.StringValue(rule.Tag),
			"version_range":  types.StringValue(rule.VersionRange),
		})
		diags.Append(d...)
		rules = append(rules, value)
	}

	ruleList, d := types.ListValue(ruleType, rules)
	diags.Append(d...)

	if diags.HasError() {
		return nil, diags
	}

	value, d := types.ObjectValue(schemas.ChannelsChannelObjectType(), map[string]attr.Value{
		"description":  types.StringValue(channel.Description),
		"id":           types.StringValue(channel.GetID()),
		"is_default":   types.BoolValue(channel.IsDefault),
		"lifecycle_id": types.StringValue(channel.LifecycleID),
		"name":         types.StringValue(channel.Name),
		"project_id":   types.StringValue(channel.ProjectID),
		"rule":         ruleList,
		"space_id":     types.StringValue(channel.SpaceID),
		"tenant_tags":  stringList(channel.TenantTags),
	})
	diags.Append(d...)

	return value, diags
}

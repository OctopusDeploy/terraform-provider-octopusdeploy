package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/client"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/core"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/teams"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/userroles"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var externalSecurityGroupObjectType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"id":                  types.StringType,
		"display_name":        types.StringType,
		"display_id_and_name": types.BoolType,
	},
}

var userRoleObjectType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"id":                types.StringType,
		"user_role_id":      types.StringType,
		"space_id":          types.StringType,
		"team_id":           types.StringType,
		"environment_ids":   types.SetType{ElemType: types.StringType},
		"project_group_ids": types.SetType{ElemType: types.StringType},
		"project_ids":       types.SetType{ElemType: types.StringType},
		"tenant_ids":        types.SetType{ElemType: types.StringType},
	},
}

func mapTeamStateToResource(ctx context.Context, model schemas.TeamModel) *teams.Team {
	name := model.Name.ValueString()
	team := teams.NewTeam(name)
	team.ID = model.ID.ValueString()

	team.Description = model.Description.ValueString()
	team.SpaceID = model.SpaceID.ValueString()
	team.MemberUserIDs = expandStringSet(model.Users)
	if isKnownEmptySet(model.Users) {
		team.MemberUserIDs = []string{}
	}

	if !model.ExternalSecurityGroup.IsNull() && !model.ExternalSecurityGroup.IsUnknown() {
		team.ExternalSecurityGroups = mapExternalSecurityGroupsStateToResource(ctx, model.ExternalSecurityGroup)
	} else {
		team.ExternalSecurityGroups = []core.NamedReferenceItem{}
	}

	if !model.CanBeDeleted.IsNull() && !model.CanBeDeleted.IsUnknown() {
		team.CanBeDeleted = model.CanBeDeleted.ValueBool()
	}

	if !model.CanBeRenamed.IsNull() && !model.CanBeRenamed.IsUnknown() {
		team.CanBeRenamed = model.CanBeRenamed.ValueBool()
	}

	if !model.CanChangeMembers.IsNull() && !model.CanChangeMembers.IsUnknown() {
		team.CanChangeMembers = model.CanChangeMembers.ValueBool()
	}

	if !model.CanChangeRoles.IsNull() && !model.CanChangeRoles.IsUnknown() {
		team.CanChangeRoles = model.CanChangeRoles.ValueBool()
	}

	return team
}

func mapTeamResourceToState(ctx context.Context, team *teams.Team, model schemas.TeamModel, client *client.Client) schemas.TeamModel {
	model.ID = types.StringValue(team.GetID())
	model.Name = types.StringValue(team.Name)
	model.Description = types.StringValue(team.Description)
	model.SpaceID = types.StringValue(team.SpaceID)

	if len(team.MemberUserIDs) > 0 {
		model.Users = flattenStringSet(team.MemberUserIDs, model.Users)
	} else if isKnownEmptySet(model.Users) {
		model.Users = types.SetValueMust(types.StringType, []attr.Value{})
	} else {
		model.Users = types.SetNull(types.StringType)
	}

	if len(team.ExternalSecurityGroups) > 0 {
		model.ExternalSecurityGroup = mapExternalSecurityGroupsResourceToState(ctx, team.ExternalSecurityGroups)
	} else {
		model.ExternalSecurityGroup = types.ListNull(externalSecurityGroupObjectType)
	}

	// Temporary workaround to avoid errors due to differences in validation behaviour between SDKv2 and TPF providers.
	// TODO: mark as read-only after deprecation phase.
	if model.CanBeDeleted.IsUnknown() {
		model.CanBeDeleted = types.BoolNull()
	} else {
		model.CanBeDeleted = model.CanBeDeleted
	}
	if model.CanBeRenamed.IsUnknown() {
		model.CanBeRenamed = types.BoolNull()
	} else {
		model.CanBeRenamed = model.CanBeRenamed
	}
	if model.CanChangeMembers.IsUnknown() {
		model.CanChangeMembers = types.BoolNull()
	} else {
		model.CanChangeMembers = model.CanChangeMembers
	}
	if model.CanChangeRoles.IsUnknown() {
		model.CanChangeRoles = types.BoolNull()
	} else {
		model.CanChangeRoles = model.CanChangeRoles
	}

	userRoles, err := client.Teams.GetScopedUserRoles(*team, core.SkipTakeQuery{})
	if err == nil {
		// Only include user roles that are managed by this team resource
		// Filter out user roles that might be managed by standalone octopusdeploy_scoped_user_role resources
		managedUserRoles := filterUserRolesByPreviousState(ctx, userRoles.Items, model.UserRole)
		model.UserRole = mapUserRoleSetResourceToState(ctx, managedUserRoles, model.UserRole)
	}

	return model
}

func mapExternalSecurityGroupsStateToResource(ctx context.Context, securityGroups types.List) []core.NamedReferenceItem {
	if securityGroups.IsNull() || securityGroups.IsUnknown() {
		return nil
	}

	securityGroupElements := securityGroups.Elements()
	externalGroups := make([]core.NamedReferenceItem, len(securityGroupElements))

	for i, securityGroupElement := range securityGroupElements {
		securityGroupAttributes := securityGroupElement.(types.Object).Attributes()

		externalGroups[i] = core.NamedReferenceItem{
			ID:               securityGroupAttributes["id"].(types.String).ValueString(),
			DisplayName:      securityGroupAttributes["display_name"].(types.String).ValueString(),
			DisplayIDAndName: securityGroupAttributes["display_id_and_name"].(types.Bool).ValueBool(),
		}
	}

	return externalGroups
}

func mapExternalSecurityGroupsResourceToState(ctx context.Context, groups []core.NamedReferenceItem) types.List {
	if len(groups) == 0 {
		return types.ListNull(externalSecurityGroupObjectType)
	}

	groupList := make([]attr.Value, len(groups))
	for i, group := range groups {
		objectValue := types.ObjectValueMust(
			externalSecurityGroupObjectType.AttrTypes,
			map[string]attr.Value{
				"id":                  types.StringValue(group.ID),
				"display_name":        types.StringValue(group.DisplayName),
				"display_id_and_name": types.BoolValue(group.DisplayIDAndName),
			},
		)
		groupList[i] = objectValue
	}

	return types.ListValueMust(externalSecurityGroupObjectType, groupList)
}

func mapUserRoleSetStateToResource(ctx context.Context, team *teams.Team, userRoles types.Set) []*userroles.ScopedUserRole {
	if userRoles.IsNull() || userRoles.IsUnknown() {
		return nil
	}

	userRoleSetElements := userRoles.Elements()
	scopedUserRoles := make([]*userroles.ScopedUserRole, len(userRoleSetElements))

	for i, userRoleSetElement := range userRoleSetElements {
		userRoleSetElementAttributes := userRoleSetElement.(types.Object).Attributes()

		userRoleId := userRoleSetElementAttributes["user_role_id"].(types.String).ValueString()
		scopedUserRole := userroles.NewScopedUserRole(userRoleId)
		scopedUserRole.TeamID = team.ID

		if spaceId, ok := userRoleSetElementAttributes["space_id"]; ok && !spaceId.IsNull() && !spaceId.IsUnknown() {
			scopedUserRole.SpaceID = spaceId.(types.String).ValueString()
		}

		if id, ok := userRoleSetElementAttributes["id"]; ok && !id.IsNull() && !id.IsUnknown() {
			scopedUserRole.ID = id.(types.String).ValueString()
		}

		if envIds, ok := userRoleSetElementAttributes["environment_ids"]; ok && !envIds.IsNull() && !envIds.IsUnknown() {
			scopedUserRole.EnvironmentIDs = expandStringSet(envIds.(types.Set))
		}

		if projGroupIds, ok := userRoleSetElementAttributes["project_group_ids"]; ok && !projGroupIds.IsNull() && !projGroupIds.IsUnknown() {
			scopedUserRole.ProjectGroupIDs = expandStringSet(projGroupIds.(types.Set))
		}

		if projIds, ok := userRoleSetElementAttributes["project_ids"]; ok && !projIds.IsNull() && !projIds.IsUnknown() {
			scopedUserRole.ProjectIDs = expandStringSet(projIds.(types.Set))
		}

		if tenantIds, ok := userRoleSetElementAttributes["tenant_ids"]; ok && !tenantIds.IsNull() && !tenantIds.IsUnknown() {
			scopedUserRole.TenantIDs = expandStringSet(tenantIds.(types.Set))
		}

		scopedUserRoles[i] = scopedUserRole
	}

	return scopedUserRoles
}

func mapUserRoleSetResourceToState(ctx context.Context, userRoles []*userroles.ScopedUserRole, model types.Set) types.Set {
	if len(userRoles) == 0 {
		return types.SetNull(userRoleObjectType)
	}

	roleList := make([]attr.Value, len(userRoles))
	for i, role := range userRoles {
		objectValue := types.ObjectValueMust(
			userRoleObjectType.AttrTypes,
			map[string]attr.Value{
				"id":                types.StringValue(role.ID),
				"user_role_id":      types.StringValue(role.UserRoleID),
				"space_id":          types.StringValue(role.SpaceID),
				"team_id":           types.StringValue(role.TeamID),
				"environment_ids":   flattenStringSet(role.EnvironmentIDs, types.SetNull(types.StringType)),
				"project_group_ids": flattenStringSet(role.ProjectGroupIDs, types.SetNull(types.StringType)),
				"project_ids":       flattenStringSet(role.ProjectIDs, types.SetNull(types.StringType)),
				"tenant_ids":        flattenStringSet(role.TenantIDs, types.SetNull(types.StringType)),
			},
		)
		roleList[i] = objectValue
	}

	return types.SetValueMust(userRoleObjectType, roleList)
}

// collectManagedUserRoleIDs returns the scoped-user-role ids recorded in prior state, and whether any element
// carried a null/unknown id (ownership cannot be positively determined for those elements).
func collectManagedUserRoleIDs(previousUserRolesState types.Set) (map[string]bool, bool) {
	previouslyManagedIDs := make(map[string]bool)
	hasUnknownIds := false

	for _, element := range previousUserRolesState.Elements() {
		objElement, ok := element.(types.Object)
		if !ok {
			continue
		}
		idAttr, exists := objElement.Attributes()["id"]
		if !exists {
			continue
		}
		idStr, ok := idAttr.(types.String)
		if !ok {
			continue
		}
		if idStr.IsNull() || idStr.IsUnknown() {
			hasUnknownIds = true
			continue
		}
		previouslyManagedIDs[idStr.ValueString()] = true
	}

	return previouslyManagedIDs, hasUnknownIds
}

// filterUserRolesByPreviousState is the read-path filter: it hides roles this resource did not manage from
// state. When ownership is indeterminate (unknown state or a missing id), it deliberately returns every server
// role so the refresh shows what exists. Do not use it to decide deletions, see filterRemovableUserRoles.
func filterUserRolesByPreviousState(ctx context.Context, serverUserRoles []*userroles.ScopedUserRole, previousUserRolesState types.Set) []*userroles.ScopedUserRole {
	if previousUserRolesState.IsNull() {
		return []*userroles.ScopedUserRole{}
	}

	if previousUserRolesState.IsUnknown() {
		return serverUserRoles
	}

	previouslyManagedIDs, hasUnknownIds := collectManagedUserRoleIDs(previousUserRolesState)
	if hasUnknownIds {
		return serverUserRoles
	}

	var managedUserRoles []*userroles.ScopedUserRole
	for _, serverRole := range serverUserRoles {
		if serverRole.ID != "" && previouslyManagedIDs[serverRole.ID] {
			managedUserRoles = append(managedUserRoles, serverRole)
		}
	}

	return managedUserRoles
}

// filterRemovableUserRoles is the write-path filter: it returns only the server roles this resource can
// positively confirm it previously managed (their id appears in prior state), so those are the only roles a
// team update may delete. Unlike the read-path fallback, an indeterminate prior state (null, unknown, or a
// missing/unknown id) yields no removable roles, so an update can never delete a role it did not own (#180).
func filterRemovableUserRoles(previousUserRolesState types.Set, serverUserRoles []*userroles.ScopedUserRole) []*userroles.ScopedUserRole {
	if previousUserRolesState.IsNull() || previousUserRolesState.IsUnknown() {
		return nil
	}

	previouslyManagedIDs, _ := collectManagedUserRoleIDs(previousUserRolesState)

	var removableUserRoles []*userroles.ScopedUserRole
	for _, serverRole := range serverUserRoles {
		if serverRole.ID != "" && previouslyManagedIDs[serverRole.ID] {
			removableUserRoles = append(removableUserRoles, serverRole)
		}
	}

	return removableUserRoles
}

// isKnownEmptySet reports whether the set was explicitly configured as empty, as opposed to null or unknown.
func isKnownEmptySet(set types.Set) bool {
	return !set.IsNull() && !set.IsUnknown() && len(set.Elements()) == 0
}

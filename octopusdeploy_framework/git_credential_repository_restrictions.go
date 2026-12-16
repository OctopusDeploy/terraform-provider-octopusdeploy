package octopusdeploy_framework

import (
	"context"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/credentials"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type gitCredentialRepositoryRestrictionResourceModel struct {
	Enabled             types.Bool `tfsdk:"enabled"`
	AllowedRepositories types.Set  `tfsdk:"allowed_repositories"`
}

func expandGitCredentialRepositoryRestrictions(model *gitCredentialRepositoryRestrictionResourceModel) *credentials.RepositoryRestrictions {
	if model == nil {
		//Default to disabled if state doesn't have it
		return &credentials.RepositoryRestrictions{Enabled: false, AllowedRepositories: []string{}}
	}

	var allowedRepositories = make([]string, 0, len(model.AllowedRepositories.Elements()))
	for _, url := range model.AllowedRepositories.Elements() {
		allowedRepositories = append(allowedRepositories, url.(types.String).ValueString())
	}
	return &credentials.RepositoryRestrictions{Enabled: model.Enabled.ValueBool(), AllowedRepositories: allowedRepositories}
}

func flattenGitCredentialRepositoryRestrictions(ctx context.Context, restrictions *credentials.RepositoryRestrictions) *gitCredentialRepositoryRestrictionResourceModel {
	if restrictions == nil { //Default to disabled if resource doesn't have it
		return &gitCredentialRepositoryRestrictionResourceModel{
			Enabled:             types.BoolValue(false),
			AllowedRepositories: types.SetValueMust(types.StringType, make([]attr.Value, 0)),
		}
	}

	var allowedRepositories = make([]string, 0, len(restrictions.AllowedRepositories))
	for _, id := range restrictions.AllowedRepositories {
		allowedRepositories = append(allowedRepositories, id)
	}
	repositoriesList, _ := types.SetValueFrom(
		ctx,
		types.StringType,
		allowedRepositories,
	)

	return &gitCredentialRepositoryRestrictionResourceModel{
		Enabled:             types.BoolValue(restrictions.Enabled),
		AllowedRepositories: repositoriesList,
	}
}

package octopusdeploy_framework

import (
	"context"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/packages"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/projects"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func autoCreateReleaseModel(packages ...schemas.ProjectAutoCreateReleaseCreationPackage) *schemas.ProjectAutoCreateReleaseResourceModel {
	return &schemas.ProjectAutoCreateReleaseResourceModel{
		DeploymentProcessID:          types.StringValue("deploymentprocess-Projects-1"),
		SpaceID:                      types.StringValue("Spaces-1"),
		ChannelID:                    types.StringValue("Channels-1"),
		ReleaseCreationPackageStepID: types.StringValue("step-1"),
		ReleaseCreationPackage:       packages,
	}
}

func autoCreateReleasePackage(action, reference string) schemas.ProjectAutoCreateReleaseCreationPackage {
	return schemas.ProjectAutoCreateReleaseCreationPackage{
		DeploymentAction: types.StringValue(action),
		PackageReference: types.StringValue(reference),
	}
}

func TestProjectAutoCreateReleaseExpand(t *testing.T) {
	strategy := expand(context.Background(), autoCreateReleaseModel(autoCreateReleasePackage("Deploy", "App")))

	assert.Equal(t, &projects.ReleaseCreationStrategy{
		ChannelID:                    "Channels-1",
		ReleaseCreationPackageStepID: "step-1",
		ReleaseCreationPackage: &packages.DeploymentActionPackage{
			DeploymentAction: "Deploy",
			PackageReference: "App",
		},
	}, strategy)
}

func TestProjectAutoCreateReleaseExpandWithoutPackage(t *testing.T) {
	strategy := expand(context.Background(), autoCreateReleaseModel())

	assert.Equal(t, &projects.ReleaseCreationStrategy{}, strategy)
}

func TestProjectAutoCreateReleaseFlatten(t *testing.T) {
	data := autoCreateReleaseModel()
	flatten(context.Background(), &projects.ReleaseCreationStrategy{
		ChannelID:                    "Channels-2",
		ReleaseCreationPackageStepID: "action-2",
		ReleaseCreationPackage: &packages.DeploymentActionPackage{
			DeploymentAction: "Deploy",
			PackageReference: "App",
		},
	}, data)

	assert.Equal(t, types.StringValue("Channels-2"), data.ChannelID)
	assert.Equal(t, types.StringValue("action-2"), data.ReleaseCreationPackageStepID)
	assert.Equal(t, []schemas.ProjectAutoCreateReleaseCreationPackage{autoCreateReleasePackage("Deploy", "App")}, data.ReleaseCreationPackage)
}

func TestProjectAutoCreateReleaseFlattenWithoutPackage(t *testing.T) {
	for name, strategy := range map[string]*projects.ReleaseCreationStrategy{
		"no strategy": nil,
		"no package":  {ChannelID: "Channels-2"},
	} {
		t.Run(name, func(t *testing.T) {
			data := autoCreateReleaseModel(autoCreateReleasePackage("Deploy", "App"))
			flatten(context.Background(), strategy, data)

			assert.True(t, data.ChannelID.IsNull())
			assert.True(t, data.ReleaseCreationPackageStepID.IsNull())
			assert.Empty(t, data.ReleaseCreationPackage)
		})
	}
}

func TestProjectAutoCreateReleaseExpandFlattenRoundTrip(t *testing.T) {
	original := autoCreateReleaseModel(autoCreateReleasePackage("Deploy", "App"))
	data := autoCreateReleaseModel()
	flatten(context.Background(), expand(context.Background(), original), data)

	assert.Equal(t, original, data)
}

func TestProjectAutoCreateReleaseIsConfigured(t *testing.T) {
	configured := func() *projects.Project {
		return &projects.Project{
			AutoCreateRelease: true,
			ReleaseCreationStrategy: &projects.ReleaseCreationStrategy{
				ReleaseCreationPackage: &packages.DeploymentActionPackage{DeploymentAction: "Deploy", PackageReference: "App"},
			},
		}
	}

	tests := map[string]struct {
		change func(*projects.Project)
		want   bool
	}{
		"configured":           {change: func(*projects.Project) {}, want: true},
		"disabled":             {change: func(p *projects.Project) { p.AutoCreateRelease = false }},
		"no strategy":          {change: func(p *projects.Project) { p.ReleaseCreationStrategy = nil }},
		"no package":           {change: func(p *projects.Project) { p.ReleaseCreationStrategy.ReleaseCreationPackage = nil }},
		"no deployment action": {change: func(p *projects.Project) { p.ReleaseCreationStrategy.ReleaseCreationPackage.DeploymentAction = "" }},
		"no package reference": {change: func(p *projects.Project) { p.ReleaseCreationStrategy.ReleaseCreationPackage.PackageReference = "" }},
		"empty strategy":       {change: func(p *projects.Project) { p.ReleaseCreationStrategy = &projects.ReleaseCreationStrategy{} }},
	}

	r := &projectAutoCreateReleaseResource{}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			project := configured()
			tt.change(project)
			assert.Equal(t, tt.want, r.isAutoCreateReleaseConfigured(project))
		})
	}
}

// These cases fail before the deployment process is read, so they need no client.
func TestProjectAutoCreateReleaseValidatePackageBlock(t *testing.T) {
	tests := map[string]struct {
		packages []schemas.ProjectAutoCreateReleaseCreationPackage
		want     string
	}{
		"no block":                {want: "release_creation_package block is required"},
		"two blocks":              {packages: []schemas.ProjectAutoCreateReleaseCreationPackage{autoCreateReleasePackage("A", "B"), autoCreateReleasePackage("C", "D")}, want: "only one release_creation_package block is supported"},
		"empty deployment action": {packages: []schemas.ProjectAutoCreateReleaseCreationPackage{autoCreateReleasePackage("", "App")}, want: "deployment_action is required in release_creation_package block"},
		"empty package reference": {packages: []schemas.ProjectAutoCreateReleaseCreationPackage{autoCreateReleasePackage("Deploy", "")}, want: "package_reference is required in release_creation_package block"},
	}

	r := &projectAutoCreateReleaseResource{}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := r.validateReleaseCreationPackageConfiguration(context.Background(), &projects.Project{}, autoCreateReleaseModel(tt.packages...))
			require.Error(t, err)
			assert.Equal(t, tt.want, err.Error())
		})
	}
}

func TestProjectAutoCreateReleaseValidateRequiredIDs(t *testing.T) {
	r := &projectAutoCreateReleaseResource{}

	err := r.validateDeploymentProcessExists(context.Background(), "Spaces-1", "")
	require.Error(t, err)
	assert.Equal(t, "deployment_process_id is required", err.Error())

	err = r.validateChannelExists(context.Background(), "Spaces-1", "")
	require.Error(t, err)
	assert.Equal(t, "channel_id is required", err.Error())
}

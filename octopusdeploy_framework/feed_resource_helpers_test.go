package octopusdeploy_framework

import (
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/accounts"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubaccounts"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func TestFeedAsReportsAnotherFeedType(t *testing.T) {
	s3Feed, err := feeds.NewS3Feed("s3", "", nil, true)
	require.NoError(t, err)
	s3Feed.ID = "Feeds-1"

	var diags diag.Diagnostics
	_, ok := feedAs[*feeds.NuGetFeed](s3Feed, &diags)
	require.False(t, ok)
	require.True(t, diags.HasError())
	require.Contains(t, diags.Errors()[0].Detail(), "feed Feeds-1 is a S3 feed")

	diags = nil
	typed, ok := feedAs[*feeds.S3Feed](s3Feed, &diags)
	require.True(t, ok)
	require.False(t, diags.HasError())
	require.Same(t, s3Feed, typed)
}

func TestFeedSpaceIDPrefersTheServerSpace(t *testing.T) {
	feed, err := feeds.NewS3Feed("s3", "", nil, true)
	require.NoError(t, err)

	require.Equal(t, "Spaces-2", feedSpaceID(feed, "Spaces-2"))
	feed.SpaceID = "Spaces-1"
	require.Equal(t, "Spaces-1", feedSpaceID(feed, ""))
	require.Equal(t, "Spaces-1", feedSpaceID(feed, "Spaces-2"))
}

func TestDownloadRetryBackoffSecondsOrCurrent(t *testing.T) {
	// Zero from the server keeps a configured zero.
	require.Equal(t, 0, schemas.DownloadRetryBackoffSecondsOrCurrent(0, types.Int64Value(0)))
	// Zero from a server that doesn't return the field still maps to the default.
	require.Equal(t, 10, schemas.DownloadRetryBackoffSecondsOrCurrent(0, types.Int64Value(10)))
	require.Equal(t, 10, schemas.DownloadRetryBackoffSecondsOrCurrent(0, types.Int64Null()))
	require.Equal(t, 10, schemas.DownloadRetryBackoffSecondsOrCurrent(0, types.Int64Unknown()))
	require.Equal(t, 3, schemas.DownloadRetryBackoffSecondsOrCurrent(3, types.Int64Value(0)))
}

func TestPlatformHubAccountAsReportsAnotherAccountType(t *testing.T) {
	account, err := platformhubaccounts.NewPlatformHubGenericOidcAccount("oidc")
	require.NoError(t, err)

	var diags diag.Diagnostics
	_, ok := platformHubAccountAs[*platformhubaccounts.PlatformHubAwsAccount](account, &diags)
	require.False(t, ok)
	require.True(t, diags.HasError())
}

func TestFlattenGenericOidcAccountKeepsUnsetValuesNull(t *testing.T) {
	account, err := accounts.NewGenericOIDCAccount("oidc")
	require.NoError(t, err)

	model := schemas.GenericOidcAccountResourceModel{
		ExecutionSubjectKeys: types.ListNull(types.StringType),
		Audience:             types.StringNull(),
	}
	flattened := flattenGenericOidcAccountResource(t.Context(), account, model)
	require.True(t, flattened.ExecutionSubjectKeys.IsNull())
	require.True(t, flattened.Audience.IsNull())

	// Configured empty values stay empty.
	model.ExecutionSubjectKeys = types.ListValueMust(types.StringType, []attr.Value{})
	model.Audience = types.StringValue("")
	flattened = flattenGenericOidcAccountResource(t.Context(), account, model)
	require.Equal(t, 0, len(flattened.ExecutionSubjectKeys.Elements()))
	require.False(t, flattened.ExecutionSubjectKeys.IsNull())
	require.Equal(t, types.StringValue(""), flattened.Audience)

	// Values from the server are returned.
	account.DeploymentSubjectKeys = []string{"space"}
	account.Audience = "api://default"
	flattened = flattenGenericOidcAccountResource(t.Context(), account, model)
	require.Equal(t, 1, len(flattened.ExecutionSubjectKeys.Elements()))
	require.Equal(t, types.StringValue("api://default"), flattened.Audience)
}

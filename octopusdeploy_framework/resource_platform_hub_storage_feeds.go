package octopusdeploy_framework

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubfeeds"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewPlatformHubS3FeedResource() resource.Resource {
	return newPlatformHubFeedResource(platformHubFeed[schemas.PlatformHubS3FeedModel, *platformhubfeeds.PlatformHubS3Feed]{
		resourceName: schemas.PlatformHubS3FeedResourceName,
		schema:       schemas.PlatformHubS3FeedSchema{}.GetResourceSchema,
		expand: func(m *schemas.PlatformHubS3FeedModel) (*platformhubfeeds.PlatformHubS3Feed, error) {
			feed, err := platformhubfeeds.NewPlatformHubS3Feed(m.Name.ValueString(), m.UseMachineCredentials.ValueBool())
			if err != nil {
				return nil, err
			}
			feed.AccessKey = m.AccessKey.ValueString()
			feed.SecretKey = platformHubFeedSecret(m.SecretKey)
			return feed, nil
		},
		flatten: func(feed *platformhubfeeds.PlatformHubS3Feed, m *schemas.PlatformHubS3FeedModel) {
			m.ID = types.StringValue(feed.GetID())
			m.Name = types.StringValue(feed.Name)
			m.AccessKey = platformHubFeedString(feed.AccessKey)
			m.UseMachineCredentials = types.BoolValue(feed.UseMachineCredentials)
		},
	})
}

func NewPlatformHubGcsStorageFeedResource() resource.Resource {
	return newPlatformHubFeedResource(platformHubFeed[schemas.PlatformHubGcsStorageFeedModel, *platformhubfeeds.PlatformHubGcsStorageFeed]{
		resourceName: schemas.PlatformHubGcsStorageFeedResourceName,
		schema:       schemas.PlatformHubGcsStorageFeedSchema{}.GetResourceSchema,
		expand: func(m *schemas.PlatformHubGcsStorageFeedModel) (*platformhubfeeds.PlatformHubGcsStorageFeed, error) {
			feed, err := platformhubfeeds.NewPlatformHubGcsStorageFeed(m.Name.ValueString(), m.UseServiceAccountKey.ValueBool())
			if err != nil {
				return nil, err
			}
			feed.DownloadAttempts = int(m.DownloadAttempts.ValueInt64())
			feed.DownloadRetryBackoffSeconds = int(m.DownloadRetryBackoffSeconds.ValueInt64())
			feed.OidcAuthentication = expandPlatformHubGoogleOidc(m.OidcAuthentication)
			feed.Project = m.Project.ValueString()
			feed.ServiceAccountJsonKey = platformHubFeedSecret(m.ServiceAccountJsonKey)
			return feed, nil
		},
		flatten: func(feed *platformhubfeeds.PlatformHubGcsStorageFeed, m *schemas.PlatformHubGcsStorageFeedModel) {
			m.ID = types.StringValue(feed.GetID())
			m.Name = types.StringValue(feed.Name)
			m.DownloadAttempts = types.Int64Value(int64(feed.DownloadAttempts))
			m.DownloadRetryBackoffSeconds = types.Int64Value(int64(feed.DownloadRetryBackoffSeconds))
			m.OidcAuthentication = flattenPlatformHubGoogleOidc(feed.OidcAuthentication, m.OidcAuthentication)
			m.Project = platformHubFeedString(feed.Project)
			m.UseServiceAccountKey = types.BoolValue(feed.UseServiceAccountKey)
		},
	})
}

package octopusdeploy_framework

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubfeeds"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewPlatformHubGitHubRepositoryFeedResource() resource.Resource {
	return newPlatformHubPackageFeedResource[*platformhubfeeds.PlatformHubGitHubFeed](schemas.PlatformHubGitHubRepositoryFeedResourceName, "GitHub repository feed", feeds.FeedTypeGitHub)
}

func NewPlatformHubMavenFeedResource() resource.Resource {
	return newPlatformHubPackageFeedResource[*platformhubfeeds.PlatformHubMavenFeed](schemas.PlatformHubMavenFeedResourceName, "Maven feed", feeds.FeedTypeMaven)
}

func NewPlatformHubNpmFeedResource() resource.Resource {
	return newPlatformHubPackageFeedResource[*platformhubfeeds.PlatformHubNpmFeed](schemas.PlatformHubNpmFeedResourceName, "npm feed", feeds.FeedTypeNpm)
}

func NewPlatformHubPyPiFeedResource() resource.Resource {
	return newPlatformHubPackageFeedResource[*platformhubfeeds.PlatformHubPyPiFeed](schemas.PlatformHubPyPiFeedResourceName, "PyPI feed", feeds.FeedTypePyPI)
}

// newPlatformHubPackageFeedResource returns the resource for the GitHub repository, Maven, npm and PyPI feeds. Their
// client types have the same fields, so the resource converts through the client's PlatformHubFeedResource, which
// holds the fields of every feed type.
func newPlatformHubPackageFeedResource[F platformhubfeeds.IPlatformHubFeed](resourceName string, kind string, feedType feeds.FeedType) resource.Resource {
	return newPlatformHubFeedResource(platformHubFeed[schemas.PlatformHubPackageFeedModel, F]{
		resourceName: resourceName,
		schema:       schemas.PlatformHubPackageFeedSchema{Kind: kind}.GetResourceSchema,
		expand: func(m *schemas.PlatformHubPackageFeedModel) (F, error) {
			r := platformhubfeeds.NewPlatformHubFeedResource(m.Name.ValueString(), feedType)
			r.FeedURI = m.FeedUri.ValueString()
			r.DownloadAttempts = int(m.DownloadAttempts.ValueInt64())
			r.DownloadRetryBackoffSeconds = int(m.DownloadRetryBackoffSeconds.ValueInt64())
			r.Password = platformHubFeedSecret(m.Password)
			r.Username = m.Username.ValueString()

			var typed F
			feed, err := r.ToPlatformHubFeed()
			if err != nil {
				return typed, err
			}
			return feed.(F), nil
		},
		flatten: func(feed F, m *schemas.PlatformHubPackageFeedModel) {
			// This only fails for feed types without a conversion, and F is always one with a conversion.
			r, _ := platformhubfeeds.ToPlatformHubFeedResource(feed)
			m.ID = types.StringValue(feed.GetID())
			m.Name = types.StringValue(r.Name)
			m.FeedUri = types.StringValue(r.FeedURI)
			m.Username = platformHubFeedString(r.Username)
			m.DownloadAttempts = types.Int64Value(int64(r.DownloadAttempts))
			m.DownloadRetryBackoffSeconds = types.Int64Value(int64(r.DownloadRetryBackoffSeconds))
			m.PackageAcquisitionLocationOptions = platformHubFeedAcquisitionLocations(r.PackageAcquisitionLocationOptions)
		},
	})
}

func NewPlatformHubNuGetFeedResource() resource.Resource {
	return newPlatformHubFeedResource(platformHubFeed[schemas.PlatformHubNuGetFeedModel, *platformhubfeeds.PlatformHubNuGetFeed]{
		resourceName: schemas.PlatformHubNuGetFeedResourceName,
		schema:       schemas.PlatformHubNuGetFeedSchema{}.GetResourceSchema,
		expand: func(m *schemas.PlatformHubNuGetFeedModel) (*platformhubfeeds.PlatformHubNuGetFeed, error) {
			feed, err := platformhubfeeds.NewPlatformHubNuGetFeed(m.Name.ValueString(), m.FeedUri.ValueString())
			if err != nil {
				return nil, err
			}
			feed.DownloadAttempts = int(m.DownloadAttempts.ValueInt64())
			feed.DownloadRetryBackoffSeconds = int(m.DownloadRetryBackoffSeconds.ValueInt64())
			feed.EnhancedMode = m.IsEnhancedMode.ValueBool()
			feed.Password = platformHubFeedSecret(m.Password)
			feed.Username = m.Username.ValueString()
			return feed, nil
		},
		flatten: func(feed *platformhubfeeds.PlatformHubNuGetFeed, m *schemas.PlatformHubNuGetFeedModel) {
			m.ID = types.StringValue(feed.GetID())
			m.Name = types.StringValue(feed.Name)
			m.FeedUri = types.StringValue(feed.FeedURI)
			m.Username = platformHubFeedString(feed.Username)
			m.DownloadAttempts = types.Int64Value(int64(feed.DownloadAttempts))
			m.DownloadRetryBackoffSeconds = types.Int64Value(int64(feed.DownloadRetryBackoffSeconds))
			m.IsEnhancedMode = types.BoolValue(feed.EnhancedMode)
			m.PackageAcquisitionLocationOptions = platformHubFeedAcquisitionLocations(feed.PackageAcquisitionLocationOptions)
		},
	})
}

func NewPlatformHubHelmFeedResource() resource.Resource {
	return newPlatformHubFeedResource(platformHubFeed[schemas.PlatformHubHelmFeedModel, *platformhubfeeds.PlatformHubHelmFeed]{
		resourceName: schemas.PlatformHubHelmFeedResourceName,
		schema:       schemas.PlatformHubHelmFeedSchema{}.GetResourceSchema,
		expand: func(m *schemas.PlatformHubHelmFeedModel) (*platformhubfeeds.PlatformHubHelmFeed, error) {
			feed, err := platformhubfeeds.NewPlatformHubHelmFeed(m.Name.ValueString(), m.FeedUri.ValueString())
			if err != nil {
				return nil, err
			}
			feed.Password = platformHubFeedSecret(m.Password)
			feed.Username = m.Username.ValueString()
			return feed, nil
		},
		flatten: func(feed *platformhubfeeds.PlatformHubHelmFeed, m *schemas.PlatformHubHelmFeedModel) {
			m.ID = types.StringValue(feed.GetID())
			m.Name = types.StringValue(feed.Name)
			m.FeedUri = types.StringValue(feed.FeedURI)
			m.Username = platformHubFeedString(feed.Username)
			m.PackageAcquisitionLocationOptions = platformHubFeedAcquisitionLocations(feed.PackageAcquisitionLocationOptions)
		},
	})
}

func NewPlatformHubOciRegistryFeedResource() resource.Resource {
	return newPlatformHubFeedResource(platformHubFeed[schemas.PlatformHubOciRegistryFeedModel, *platformhubfeeds.PlatformHubOciRegistryFeed]{
		resourceName: schemas.PlatformHubOciRegistryFeedResourceName,
		schema:       schemas.PlatformHubOciRegistryFeedSchema{}.GetResourceSchema,
		expand: func(m *schemas.PlatformHubOciRegistryFeedModel) (*platformhubfeeds.PlatformHubOciRegistryFeed, error) {
			feed, err := platformhubfeeds.NewPlatformHubOciRegistryFeed(m.Name.ValueString(), m.FeedUri.ValueString())
			if err != nil {
				return nil, err
			}
			feed.Password = platformHubFeedSecret(m.Password)
			feed.Username = m.Username.ValueString()
			return feed, nil
		},
		flatten: func(feed *platformhubfeeds.PlatformHubOciRegistryFeed, m *schemas.PlatformHubOciRegistryFeedModel) {
			m.ID = types.StringValue(feed.GetID())
			m.Name = types.StringValue(feed.Name)
			m.FeedUri = types.StringValue(feed.FeedURI)
			m.Username = platformHubFeedString(feed.Username)
		},
	})
}

func NewPlatformHubArtifactoryGenericFeedResource() resource.Resource {
	return newPlatformHubFeedResource(platformHubFeed[schemas.PlatformHubArtifactoryGenericFeedModel, *platformhubfeeds.PlatformHubArtifactoryGenericFeed]{
		resourceName: schemas.PlatformHubArtifactoryGenericFeedResourceName,
		schema:       schemas.PlatformHubArtifactoryGenericFeedSchema{}.GetResourceSchema,
		expand: func(m *schemas.PlatformHubArtifactoryGenericFeedModel) (*platformhubfeeds.PlatformHubArtifactoryGenericFeed, error) {
			feed, err := platformhubfeeds.NewPlatformHubArtifactoryGenericFeed(m.Name.ValueString(), m.FeedUri.ValueString(), m.Repository.ValueString())
			if err != nil {
				return nil, err
			}
			feed.LayoutRegex = m.LayoutRegex.ValueString()
			feed.Password = platformHubFeedSecret(m.Password)
			feed.Username = m.Username.ValueString()
			return feed, nil
		},
		flatten: func(feed *platformhubfeeds.PlatformHubArtifactoryGenericFeed, m *schemas.PlatformHubArtifactoryGenericFeedModel) {
			m.ID = types.StringValue(feed.GetID())
			m.Name = types.StringValue(feed.Name)
			m.FeedUri = types.StringValue(feed.FeedURI)
			m.Repository = types.StringValue(feed.Repository)
			m.LayoutRegex = platformHubFeedString(feed.LayoutRegex)
			m.Username = platformHubFeedString(feed.Username)
			m.PackageAcquisitionLocationOptions = platformHubFeedAcquisitionLocations(feed.PackageAcquisitionLocationOptions)
		},
	})
}

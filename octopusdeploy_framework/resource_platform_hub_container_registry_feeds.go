package octopusdeploy_framework

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubfeeds"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func NewPlatformHubDockerContainerRegistryFeedResource() resource.Resource {
	return newPlatformHubFeedResource(platformHubFeed[schemas.PlatformHubDockerContainerRegistryFeedModel, *platformhubfeeds.PlatformHubDockerFeed]{
		resourceName: schemas.PlatformHubDockerContainerRegistryFeedResourceName,
		schema:       schemas.PlatformHubDockerContainerRegistryFeedSchema{}.GetResourceSchema,
		expand: func(m *schemas.PlatformHubDockerContainerRegistryFeedModel) (*platformhubfeeds.PlatformHubDockerFeed, error) {
			feed, err := platformhubfeeds.NewPlatformHubDockerFeed(m.Name.ValueString(), m.FeedUri.ValueString())
			if err != nil {
				return nil, err
			}
			expandPlatformHubDockerRegistry(feed, m.APIVersion, m.DownloadAttempts, m.DownloadRetryBackoffSeconds, m.Password, m.RegistryPath, m.Username)
			return feed, nil
		},
		flatten: func(feed *platformhubfeeds.PlatformHubDockerFeed, m *schemas.PlatformHubDockerContainerRegistryFeedModel) {
			m.ID = types.StringValue(feed.GetID())
			m.Name = types.StringValue(feed.Name)
			m.FeedUri = types.StringValue(feed.FeedURI)
			m.APIVersion = flattenPlatformHubDockerAPIVersion(feed.APIVersion, m.APIVersion)
			m.RegistryPath = platformHubFeedString(feed.RegistryPath)
			m.Username = platformHubFeedString(feed.Username)
			m.DownloadAttempts = types.Int64Value(int64(feed.DownloadAttempts))
			m.DownloadRetryBackoffSeconds = types.Int64Value(int64(feed.DownloadRetryBackoffSeconds))
			m.PackageAcquisitionLocationOptions = platformHubFeedAcquisitionLocations(feed.PackageAcquisitionLocationOptions)
		},
	})
}

func NewPlatformHubAzureContainerRegistryFeedResource() resource.Resource {
	return newPlatformHubFeedResource(platformHubFeed[schemas.PlatformHubAzureContainerRegistryFeedModel, *platformhubfeeds.PlatformHubAzureContainerRegistryFeed]{
		resourceName: schemas.PlatformHubAzureContainerRegistryFeedResourceName,
		schema:       schemas.PlatformHubAzureContainerRegistryFeedSchema{}.GetResourceSchema,
		expand: func(m *schemas.PlatformHubAzureContainerRegistryFeedModel) (*platformhubfeeds.PlatformHubAzureContainerRegistryFeed, error) {
			feed, err := platformhubfeeds.NewPlatformHubAzureContainerRegistryFeed(m.Name.ValueString(), m.FeedUri.ValueString())
			if err != nil {
				return nil, err
			}
			expandPlatformHubDockerRegistry(&feed.PlatformHubDockerFeed, m.APIVersion, m.DownloadAttempts, m.DownloadRetryBackoffSeconds, m.Password, m.RegistryPath, m.Username)
			if oidc := m.OidcAuthentication; oidc != nil {
				feed.OidcAuthentication = &feeds.AzureContainerRegistryOidcAuthentication{
					Audience:    oidc.Audience.ValueString(),
					ClientId:    oidc.ClientId.ValueString(),
					SubjectKeys: util.ExpandStringList(oidc.SubjectKey),
					TenantId:    oidc.TenantId.ValueString(),
				}
			}
			return feed, nil
		},
		flatten: func(feed *platformhubfeeds.PlatformHubAzureContainerRegistryFeed, m *schemas.PlatformHubAzureContainerRegistryFeedModel) {
			m.ID = types.StringValue(feed.GetID())
			m.Name = types.StringValue(feed.Name)
			m.FeedUri = types.StringValue(feed.FeedURI)
			m.APIVersion = flattenPlatformHubDockerAPIVersion(feed.APIVersion, m.APIVersion)
			m.RegistryPath = platformHubFeedString(feed.RegistryPath)
			m.Username = platformHubFeedString(feed.Username)
			m.DownloadAttempts = types.Int64Value(int64(feed.DownloadAttempts))
			m.DownloadRetryBackoffSeconds = types.Int64Value(int64(feed.DownloadRetryBackoffSeconds))

			// The server returns an empty object once OIDC has been removed.
			oidc := feed.OidcAuthentication
			if oidc == nil || (oidc.Audience == "" && oidc.ClientId == "" && oidc.TenantId == "" && len(oidc.SubjectKeys) == 0) {
				m.OidcAuthentication = nil
				return
			}
			prior := m.OidcAuthentication
			if prior == nil {
				prior = &schemas.AzureContainerRegistryOidcAuthenticationResourceModel{SubjectKey: types.ListNull(types.StringType)}
			}
			m.OidcAuthentication = &schemas.AzureContainerRegistryOidcAuthenticationResourceModel{
				Audience:   types.StringValue(oidc.Audience),
				ClientId:   types.StringValue(oidc.ClientId),
				SubjectKey: platformHubFeedStringList(prior.SubjectKey, oidc.SubjectKeys),
				TenantId:   types.StringValue(oidc.TenantId),
			}
		},
	})
}

func NewPlatformHubGoogleContainerRegistryFeedResource() resource.Resource {
	return newPlatformHubFeedResource(platformHubFeed[schemas.PlatformHubGoogleContainerRegistryFeedModel, *platformhubfeeds.PlatformHubGoogleContainerRegistryFeed]{
		resourceName: schemas.PlatformHubGoogleContainerRegistryFeedResourceName,
		schema:       schemas.PlatformHubGoogleContainerRegistryFeedSchema{}.GetResourceSchema,
		expand: func(m *schemas.PlatformHubGoogleContainerRegistryFeedModel) (*platformhubfeeds.PlatformHubGoogleContainerRegistryFeed, error) {
			feed, err := platformhubfeeds.NewPlatformHubGoogleContainerRegistryFeed(m.Name.ValueString(), m.FeedUri.ValueString())
			if err != nil {
				return nil, err
			}
			expandPlatformHubDockerRegistry(&feed.PlatformHubDockerFeed, m.APIVersion, m.DownloadAttempts, m.DownloadRetryBackoffSeconds, m.Password, m.RegistryPath, m.Username)
			feed.OidcAuthentication = expandPlatformHubGoogleOidc(m.OidcAuthentication)
			return feed, nil
		},
		flatten: func(feed *platformhubfeeds.PlatformHubGoogleContainerRegistryFeed, m *schemas.PlatformHubGoogleContainerRegistryFeedModel) {
			m.ID = types.StringValue(feed.GetID())
			m.Name = types.StringValue(feed.Name)
			m.FeedUri = types.StringValue(feed.FeedURI)
			m.APIVersion = flattenPlatformHubDockerAPIVersion(feed.APIVersion, m.APIVersion)
			m.RegistryPath = platformHubFeedString(feed.RegistryPath)
			m.Username = platformHubFeedString(feed.Username)
			m.DownloadAttempts = types.Int64Value(int64(feed.DownloadAttempts))
			m.DownloadRetryBackoffSeconds = types.Int64Value(int64(feed.DownloadRetryBackoffSeconds))
			m.OidcAuthentication = flattenPlatformHubGoogleOidc(feed.OidcAuthentication, m.OidcAuthentication)
		},
	})
}

func NewPlatformHubAwsElasticContainerRegistryFeedResource() resource.Resource {
	return newPlatformHubFeedResource(platformHubFeed[schemas.PlatformHubAwsElasticContainerRegistryFeedModel, *platformhubfeeds.PlatformHubAwsElasticContainerRegistryFeed]{
		resourceName: schemas.PlatformHubAwsElasticContainerRegistryFeedResourceName,
		schema:       schemas.PlatformHubAwsElasticContainerRegistryFeedSchema{}.GetResourceSchema,
		expand: func(m *schemas.PlatformHubAwsElasticContainerRegistryFeedModel) (*platformhubfeeds.PlatformHubAwsElasticContainerRegistryFeed, error) {
			feed, err := platformhubfeeds.NewPlatformHubAwsElasticContainerRegistryFeed(m.Name.ValueString(), m.Region.ValueString(), false)
			if err != nil {
				return nil, err
			}
			feed.AccessKey = m.AccessKey.ValueString()
			feed.SecretKey = platformHubFeedSecret(m.SecretKey)
			if oidc := m.OidcAuthentication; oidc != nil {
				feed.OidcAuthentication = &feeds.AwsElasticContainerRegistryOidcAuthentication{
					Audience:        oidc.Audience.ValueString(),
					RoleArn:         oidc.RoleArn.ValueString(),
					SessionDuration: oidc.SessionDuration.ValueString(),
					SubjectKeys:     util.ExpandStringList(oidc.SubjectKey),
				}
			}
			return feed, nil
		},
		flatten: func(feed *platformhubfeeds.PlatformHubAwsElasticContainerRegistryFeed, m *schemas.PlatformHubAwsElasticContainerRegistryFeedModel) {
			m.ID = types.StringValue(feed.GetID())
			m.Name = types.StringValue(feed.Name)
			m.Region = types.StringValue(feed.Region)
			m.AccessKey = platformHubFeedString(feed.AccessKey)
			m.PackageAcquisitionLocationOptions = platformHubFeedAcquisitionLocations(feed.PackageAcquisitionLocationOptions)

			oidc := feed.OidcAuthentication
			if oidc == nil || (oidc.Audience == "" && oidc.RoleArn == "" && oidc.SessionDuration == "" && len(oidc.SubjectKeys) == 0) {
				m.OidcAuthentication = nil
				return
			}
			prior := m.OidcAuthentication
			if prior == nil {
				prior = &schemas.EcrOidcAuthenticationResourceModel{SubjectKey: types.ListNull(types.StringType)}
			}
			m.OidcAuthentication = &schemas.EcrOidcAuthenticationResourceModel{
				Audience:        types.StringValue(oidc.Audience),
				RoleArn:         types.StringValue(oidc.RoleArn),
				SessionDuration: types.StringValue(oidc.SessionDuration),
				SubjectKey:      platformHubFeedStringList(prior.SubjectKey, oidc.SubjectKeys),
			}
		},
	})
}

func expandPlatformHubDockerRegistry(feed *platformhubfeeds.PlatformHubDockerFeed, apiVersion types.String, downloadAttempts types.Int64, downloadRetryBackoffSeconds types.Int64, password types.String, registryPath types.String, username types.String) {
	feed.APIVersion = apiVersion.ValueString()
	feed.DownloadAttempts = int(downloadAttempts.ValueInt64())
	feed.DownloadRetryBackoffSeconds = int(downloadRetryBackoffSeconds.ValueInt64())
	feed.Password = platformHubFeedSecret(password)
	feed.RegistryPath = registryPath.ValueString()
	feed.Username = username.ValueString()
}

func expandPlatformHubGoogleOidc(oidc *schemas.GoogleContainerRegistryOidcAuthenticationResourceModel) *feeds.GoogleContainerRegistryOidcAuthentication {
	if oidc == nil {
		return nil
	}
	return &feeds.GoogleContainerRegistryOidcAuthentication{
		Audience:    oidc.Audience.ValueString(),
		SubjectKeys: util.ExpandStringList(oidc.SubjectKey),
	}
}

// flattenPlatformHubGoogleOidc flattens the OIDC settings of Google feeds. The server returns an empty object once
// OIDC has been removed.
func flattenPlatformHubGoogleOidc(oidc *feeds.GoogleContainerRegistryOidcAuthentication, prior *schemas.GoogleContainerRegistryOidcAuthenticationResourceModel) *schemas.GoogleContainerRegistryOidcAuthenticationResourceModel {
	if oidc == nil || (oidc.Audience == "" && len(oidc.SubjectKeys) == 0) {
		return nil
	}
	if prior == nil {
		prior = &schemas.GoogleContainerRegistryOidcAuthenticationResourceModel{SubjectKey: types.ListNull(types.StringType)}
	}
	return &schemas.GoogleContainerRegistryOidcAuthenticationResourceModel{
		Audience:   types.StringValue(oidc.Audience),
		SubjectKey: platformHubFeedStringList(prior.SubjectKey, oidc.SubjectKeys),
	}
}

// flattenPlatformHubDockerAPIVersion keeps the configured API version when the server returns none. The server clears
// the API version whenever the feed URI changes, as it does for space Docker feeds, and the space resources keep the
// configured value in the same way.
func flattenPlatformHubDockerAPIVersion(apiVersion string, prior types.String) types.String {
	if apiVersion == "" && !prior.IsNull() && !prior.IsUnknown() {
		return prior
	}
	return platformHubFeedString(apiVersion)
}

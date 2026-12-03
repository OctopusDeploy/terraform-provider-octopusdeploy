package schemas

import (
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	PlatformHubDockerContainerRegistryFeedResourceName     = "platform_hub_docker_container_registry_feed"
	PlatformHubAzureContainerRegistryFeedResourceName      = "platform_hub_azure_container_registry_feed"
	PlatformHubGoogleContainerRegistryFeedResourceName     = "platform_hub_google_container_registry_feed"
	PlatformHubAwsElasticContainerRegistryFeedResourceName = "platform_hub_aws_elastic_container_registry_feed"
)

// dockerRegistryAttributes are the attributes of the Docker, Azure and Google container registry feeds.
func dockerRegistryAttributes() map[string]resourceSchema.Attribute {
	return map[string]resourceSchema.Attribute{
		"api_version":                    resourceSchema.StringAttribute{Optional: true, Description: "The Docker registry API version."},
		"download_attempts":              GetDownloadAttemptsResourceSchema(),
		"download_retry_backoff_seconds": GetDownloadRetryBackoffSecondsResourceSchema(),
		"feed_uri":                       resourceSchema.StringAttribute{Required: true, Description: "The URL of the registry."},
		"password":                       GetPasswordResourceSchema(false),
		"registry_path":                  resourceSchema.StringAttribute{Optional: true, Description: "The path of the registry, when it is not at the root of the URL."},
		"username":                       GetUsernameResourceSchema(false),
	}
}

type PlatformHubDockerContainerRegistryFeedSchema struct{}

var _ EntitySchema = PlatformHubDockerContainerRegistryFeedSchema{}

type PlatformHubDockerContainerRegistryFeedModel struct {
	Name                              types.String `tfsdk:"name"`
	APIVersion                        types.String `tfsdk:"api_version"`
	DownloadAttempts                  types.Int64  `tfsdk:"download_attempts"`
	DownloadRetryBackoffSeconds       types.Int64  `tfsdk:"download_retry_backoff_seconds"`
	FeedUri                           types.String `tfsdk:"feed_uri"`
	PackageAcquisitionLocationOptions types.List   `tfsdk:"package_acquisition_location_options"`
	Password                          types.String `tfsdk:"password"`
	RegistryPath                      types.String `tfsdk:"registry_path"`
	Username                          types.String `tfsdk:"username"`

	ResourceModel
}

func (PlatformHubDockerContainerRegistryFeedSchema) GetResourceSchema() resourceSchema.Schema {
	attributes := dockerRegistryAttributes()
	attributes["package_acquisition_location_options"] = getPlatformHubFeedPackageAcquisitionLocationOptionsSchema()
	return platformHubFeedSchema("Docker Container Registry feed", attributes)
}

func (PlatformHubDockerContainerRegistryFeedSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return platformHubFeedNoDatasource()
}

type PlatformHubAzureContainerRegistryFeedSchema struct{}

var _ EntitySchema = PlatformHubAzureContainerRegistryFeedSchema{}

type PlatformHubAzureContainerRegistryFeedModel struct {
	Name                        types.String                                           `tfsdk:"name"`
	APIVersion                  types.String                                           `tfsdk:"api_version"`
	DownloadAttempts            types.Int64                                            `tfsdk:"download_attempts"`
	DownloadRetryBackoffSeconds types.Int64                                            `tfsdk:"download_retry_backoff_seconds"`
	FeedUri                     types.String                                           `tfsdk:"feed_uri"`
	OidcAuthentication          *AzureContainerRegistryOidcAuthenticationResourceModel `tfsdk:"oidc_authentication"`
	Password                    types.String                                           `tfsdk:"password"`
	RegistryPath                types.String                                           `tfsdk:"registry_path"`
	Username                    types.String                                           `tfsdk:"username"`

	ResourceModel
}

func (PlatformHubAzureContainerRegistryFeedSchema) GetResourceSchema() resourceSchema.Schema {
	attributes := dockerRegistryAttributes()
	attributes["oidc_authentication"] = spaceFeedAttribute(AzureContainerRegistryFeedSchema{}, "oidc_authentication")
	return platformHubFeedSchema("Azure Container Registry feed", attributes)
}

func (PlatformHubAzureContainerRegistryFeedSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return platformHubFeedNoDatasource()
}

type PlatformHubGoogleContainerRegistryFeedSchema struct{}

var _ EntitySchema = PlatformHubGoogleContainerRegistryFeedSchema{}

type PlatformHubGoogleContainerRegistryFeedModel struct {
	Name                        types.String                                            `tfsdk:"name"`
	APIVersion                  types.String                                            `tfsdk:"api_version"`
	DownloadAttempts            types.Int64                                             `tfsdk:"download_attempts"`
	DownloadRetryBackoffSeconds types.Int64                                             `tfsdk:"download_retry_backoff_seconds"`
	FeedUri                     types.String                                            `tfsdk:"feed_uri"`
	OidcAuthentication          *GoogleContainerRegistryOidcAuthenticationResourceModel `tfsdk:"oidc_authentication"`
	Password                    types.String                                            `tfsdk:"password"`
	RegistryPath                types.String                                            `tfsdk:"registry_path"`
	Username                    types.String                                            `tfsdk:"username"`

	ResourceModel
}

func (PlatformHubGoogleContainerRegistryFeedSchema) GetResourceSchema() resourceSchema.Schema {
	attributes := dockerRegistryAttributes()
	attributes["oidc_authentication"] = spaceFeedAttribute(GoogleContainerRegistryFeedSchema{}, "oidc_authentication")
	return platformHubFeedSchema("Google Container Registry feed", attributes)
}

func (PlatformHubGoogleContainerRegistryFeedSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return platformHubFeedNoDatasource()
}

type PlatformHubAwsElasticContainerRegistryFeedSchema struct{}

var _ EntitySchema = PlatformHubAwsElasticContainerRegistryFeedSchema{}

type PlatformHubAwsElasticContainerRegistryFeedModel struct {
	Name                              types.String                        `tfsdk:"name"`
	AccessKey                         types.String                        `tfsdk:"access_key"`
	OidcAuthentication                *EcrOidcAuthenticationResourceModel `tfsdk:"oidc_authentication"`
	PackageAcquisitionLocationOptions types.List                          `tfsdk:"package_acquisition_location_options"`
	Region                            types.String                        `tfsdk:"region"`
	SecretKey                         types.String                        `tfsdk:"secret_key"`

	ResourceModel
}

func (PlatformHubAwsElasticContainerRegistryFeedSchema) GetResourceSchema() resourceSchema.Schema {
	space := AwsElasticContainerRegistrySchema{}
	return platformHubFeedSchema("AWS Elastic Container Registry feed", map[string]resourceSchema.Attribute{
		"access_key":                           spaceFeedAttribute(space, "access_key"),
		"oidc_authentication":                  spaceFeedAttribute(space, "oidc_authentication"),
		"package_acquisition_location_options": getPlatformHubFeedPackageAcquisitionLocationOptionsSchema(),
		"region":                               spaceFeedAttribute(space, "region"),
		"secret_key":                           spaceFeedAttribute(space, "secret_key"),
	})
}

func (PlatformHubAwsElasticContainerRegistryFeedSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return platformHubFeedNoDatasource()
}

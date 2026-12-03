package schemas

import (
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	PlatformHubArtifactoryGenericFeedResourceName = "platform_hub_artifactory_generic_feed"
	PlatformHubGitHubRepositoryFeedResourceName   = "platform_hub_github_repository_feed"
	PlatformHubHelmFeedResourceName               = "platform_hub_helm_feed"
	PlatformHubMavenFeedResourceName              = "platform_hub_maven_feed"
	PlatformHubNpmFeedResourceName                = "platform_hub_npm_feed"
	PlatformHubNuGetFeedResourceName              = "platform_hub_nuget_feed"
	PlatformHubOciRegistryFeedResourceName        = "platform_hub_oci_registry_feed"
	PlatformHubPyPiFeedResourceName               = "platform_hub_pypi_feed"
)

// uriFeedAttributes are the attributes of feeds with a URL and an optional username and password.
func uriFeedAttributes() map[string]resourceSchema.Attribute {
	return map[string]resourceSchema.Attribute{
		"feed_uri": resourceSchema.StringAttribute{Required: true, Description: "The URL of the feed."},
		"password": GetPasswordResourceSchema(false),
		"username": GetUsernameResourceSchema(false),
	}
}

// PlatformHubPackageFeedSchema is the schema of the GitHub repository, Maven, npm and PyPI feeds, which have the same
// attributes.
type PlatformHubPackageFeedSchema struct {
	// Kind names the feed in the resource description.
	Kind string
}

var _ EntitySchema = PlatformHubPackageFeedSchema{}

type PlatformHubPackageFeedModel struct {
	Name                              types.String `tfsdk:"name"`
	DownloadAttempts                  types.Int64  `tfsdk:"download_attempts"`
	DownloadRetryBackoffSeconds       types.Int64  `tfsdk:"download_retry_backoff_seconds"`
	FeedUri                           types.String `tfsdk:"feed_uri"`
	PackageAcquisitionLocationOptions types.List   `tfsdk:"package_acquisition_location_options"`
	Password                          types.String `tfsdk:"password"`
	Username                          types.String `tfsdk:"username"`

	ResourceModel
}

func (s PlatformHubPackageFeedSchema) GetResourceSchema() resourceSchema.Schema {
	attributes := uriFeedAttributes()
	attributes["download_attempts"] = GetDownloadAttemptsResourceSchema()
	attributes["download_retry_backoff_seconds"] = GetDownloadRetryBackoffSecondsResourceSchema()
	attributes["package_acquisition_location_options"] = getPlatformHubFeedPackageAcquisitionLocationOptionsSchema()
	return platformHubFeedSchema(s.Kind, attributes)
}

func (PlatformHubPackageFeedSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return platformHubFeedNoDatasource()
}

type PlatformHubNuGetFeedSchema struct{}

var _ EntitySchema = PlatformHubNuGetFeedSchema{}

type PlatformHubNuGetFeedModel struct {
	Name                              types.String `tfsdk:"name"`
	DownloadAttempts                  types.Int64  `tfsdk:"download_attempts"`
	DownloadRetryBackoffSeconds       types.Int64  `tfsdk:"download_retry_backoff_seconds"`
	FeedUri                           types.String `tfsdk:"feed_uri"`
	IsEnhancedMode                    types.Bool   `tfsdk:"is_enhanced_mode"`
	PackageAcquisitionLocationOptions types.List   `tfsdk:"package_acquisition_location_options"`
	Password                          types.String `tfsdk:"password"`
	Username                          types.String `tfsdk:"username"`

	ResourceModel
}

func (PlatformHubNuGetFeedSchema) GetResourceSchema() resourceSchema.Schema {
	attributes := PlatformHubPackageFeedSchema{}.GetResourceSchema().Attributes
	attributes["is_enhanced_mode"] = spaceFeedAttribute(NugetFeedSchema{}, "is_enhanced_mode")
	return platformHubFeedSchema("NuGet feed", attributes)
}

func (PlatformHubNuGetFeedSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return platformHubFeedNoDatasource()
}

type PlatformHubHelmFeedSchema struct{}

var _ EntitySchema = PlatformHubHelmFeedSchema{}

type PlatformHubHelmFeedModel struct {
	Name                              types.String `tfsdk:"name"`
	FeedUri                           types.String `tfsdk:"feed_uri"`
	PackageAcquisitionLocationOptions types.List   `tfsdk:"package_acquisition_location_options"`
	Password                          types.String `tfsdk:"password"`
	Username                          types.String `tfsdk:"username"`

	ResourceModel
}

func (PlatformHubHelmFeedSchema) GetResourceSchema() resourceSchema.Schema {
	attributes := uriFeedAttributes()
	attributes["package_acquisition_location_options"] = getPlatformHubFeedPackageAcquisitionLocationOptionsSchema()
	return platformHubFeedSchema("Helm feed", attributes)
}

func (PlatformHubHelmFeedSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return platformHubFeedNoDatasource()
}

type PlatformHubOciRegistryFeedSchema struct{}

var _ EntitySchema = PlatformHubOciRegistryFeedSchema{}

type PlatformHubOciRegistryFeedModel struct {
	Name     types.String `tfsdk:"name"`
	FeedUri  types.String `tfsdk:"feed_uri"`
	Password types.String `tfsdk:"password"`
	Username types.String `tfsdk:"username"`

	ResourceModel
}

func (PlatformHubOciRegistryFeedSchema) GetResourceSchema() resourceSchema.Schema {
	return platformHubFeedSchema("OCI Registry feed", uriFeedAttributes())
}

func (PlatformHubOciRegistryFeedSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return platformHubFeedNoDatasource()
}

type PlatformHubArtifactoryGenericFeedSchema struct{}

var _ EntitySchema = PlatformHubArtifactoryGenericFeedSchema{}

type PlatformHubArtifactoryGenericFeedModel struct {
	Name                              types.String `tfsdk:"name"`
	FeedUri                           types.String `tfsdk:"feed_uri"`
	LayoutRegex                       types.String `tfsdk:"layout_regex"`
	PackageAcquisitionLocationOptions types.List   `tfsdk:"package_acquisition_location_options"`
	Password                          types.String `tfsdk:"password"`
	Repository                        types.String `tfsdk:"repository"`
	Username                          types.String `tfsdk:"username"`

	ResourceModel
}

func (PlatformHubArtifactoryGenericFeedSchema) GetResourceSchema() resourceSchema.Schema {
	attributes := uriFeedAttributes()
	attributes["layout_regex"] = resourceSchema.StringAttribute{Optional: true, Description: "The regular expression that matches package IDs and versions in the repository layout."}
	attributes["package_acquisition_location_options"] = getPlatformHubFeedPackageAcquisitionLocationOptionsSchema()
	attributes["repository"] = resourceSchema.StringAttribute{Required: true, Description: "The name of the Artifactory repository."}
	return platformHubFeedSchema("Artifactory Generic feed", attributes)
}

func (PlatformHubArtifactoryGenericFeedSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return platformHubFeedNoDatasource()
}

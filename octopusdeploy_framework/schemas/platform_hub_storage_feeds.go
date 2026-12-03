package schemas

import (
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	PlatformHubGcsStorageFeedResourceName = "platform_hub_gcs_storage_feed"
	PlatformHubS3FeedResourceName         = "platform_hub_s3_feed"
)

type PlatformHubS3FeedSchema struct{}

var _ EntitySchema = PlatformHubS3FeedSchema{}

type PlatformHubS3FeedModel struct {
	Name                  types.String `tfsdk:"name"`
	AccessKey             types.String `tfsdk:"access_key"`
	SecretKey             types.String `tfsdk:"secret_key"`
	UseMachineCredentials types.Bool   `tfsdk:"use_machine_credentials"`

	ResourceModel
}

// GetResourceSchema returns the attributes of octopusdeploy_s3_feed apart from space_id, username and password, which
// S3 feeds do not use and Platform Hub S3 feeds do not have.
func (PlatformHubS3FeedSchema) GetResourceSchema() resourceSchema.Schema {
	space := S3FeedSchema{}
	return platformHubFeedSchema("Amazon S3 Bucket feed", map[string]resourceSchema.Attribute{
		"access_key":              spaceFeedAttribute(space, "access_key"),
		"secret_key":              spaceFeedAttribute(space, "secret_key"),
		"use_machine_credentials": spaceFeedAttribute(space, "use_machine_credentials"),
	})
}

func (PlatformHubS3FeedSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return platformHubFeedNoDatasource()
}

type PlatformHubGcsStorageFeedSchema struct{}

var _ EntitySchema = PlatformHubGcsStorageFeedSchema{}

type PlatformHubGcsStorageFeedModel struct {
	Name                        types.String                                            `tfsdk:"name"`
	DownloadAttempts            types.Int64                                             `tfsdk:"download_attempts"`
	DownloadRetryBackoffSeconds types.Int64                                             `tfsdk:"download_retry_backoff_seconds"`
	OidcAuthentication          *GoogleContainerRegistryOidcAuthenticationResourceModel `tfsdk:"oidc_authentication"`
	Project                     types.String                                            `tfsdk:"project"`
	ServiceAccountJsonKey       types.String                                            `tfsdk:"service_account_json_key"`
	UseServiceAccountKey        types.Bool                                              `tfsdk:"use_service_account_key"`

	ResourceModel
}

func (PlatformHubGcsStorageFeedSchema) GetResourceSchema() resourceSchema.Schema {
	space := GcsStorageFeedSchema{}
	return platformHubFeedSchema("Google Cloud Storage feed", map[string]resourceSchema.Attribute{
		"download_attempts":              GetDownloadAttemptsResourceSchema(),
		"download_retry_backoff_seconds": GetDownloadRetryBackoffSecondsResourceSchema(),
		"oidc_authentication":            spaceFeedAttribute(space, "oidc_authentication"),
		"project":                        spaceFeedAttribute(space, "project"),
		"service_account_json_key":       spaceFeedAttribute(space, "service_account_json_key"),
		"use_service_account_key":        spaceFeedAttribute(space, "use_service_account_key"),
	})
}

func (PlatformHubGcsStorageFeedSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return platformHubFeedNoDatasource()
}

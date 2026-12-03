package octopusdeploy_framework

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Importing the ID of a Platform Hub feed of another type must report an error, not crash the provider.
func TestAccPlatformHubFeedImportOfAnotherTypeIsRejected(t *testing.T) {
	targets := map[string]string{
		"octopusdeploy_platform_hub_aws_elastic_container_registry_feed": `region = "us-east-1"`,
		"octopusdeploy_platform_hub_azure_container_registry_feed":       `feed_uri = "https://example.azurecr.io"`,
		"octopusdeploy_platform_hub_docker_container_registry_feed":      `feed_uri = "https://index.docker.io"`,
		"octopusdeploy_platform_hub_google_container_registry_feed":      `feed_uri = "https://gcr.io"`,
		"octopusdeploy_platform_hub_artifactory_generic_feed":            "feed_uri = \"https://example.jfrog.io\"\n  repository = \"generic-local\"",
		"octopusdeploy_platform_hub_github_repository_feed":              `feed_uri = "https://api.github.com"`,
		"octopusdeploy_platform_hub_helm_feed":                           `feed_uri = "https://charts.example.com"`,
		"octopusdeploy_platform_hub_maven_feed":                          `feed_uri = "https://repo.maven.apache.org/maven2/"`,
		"octopusdeploy_platform_hub_npm_feed":                            `feed_uri = "https://registry.npmjs.org"`,
		"octopusdeploy_platform_hub_nuget_feed":                          `feed_uri = "https://api.nuget.org/v3/index.json"`,
		"octopusdeploy_platform_hub_oci_registry_feed":                   `feed_uri = "oci://registry-1.docker.io"`,
		"octopusdeploy_platform_hub_pypi_feed":                           `feed_uri = "https://pypi.org"`,
		"octopusdeploy_platform_hub_gcs_storage_feed":                    `use_service_account_key = false`,
		"octopusdeploy_platform_hub_s3_feed":                             `use_machine_credentials = true`,
	}

	for resourceType, attributes := range targets {
		t.Run(resourceType, func(t *testing.T) {
			// A Docker feed, or an Azure Container Registry feed when importing into the Docker feed resource.
			otherType, otherFeedType := "octopusdeploy_platform_hub_docker_container_registry_feed", "Docker"
			if resourceType == otherType {
				otherType, otherFeedType = "octopusdeploy_platform_hub_azure_container_registry_feed", "AzureContainerRegistry"
			}
			other := fmt.Sprintf("resource %q \"other\" {\n  name     = %q\n  feed_uri = \"https://other.example.com\"\n}\n",
				otherType, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha))

			resource.Test(t, resource.TestCase{
				CheckDestroy:             testPlatformHubFeedCheckDestroy,
				PreCheck:                 func() { TestAccPreCheck(t) },
				ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
				Steps: []resource.TestStep{
					{Config: other},
					{
						Config:       other + fmt.Sprintf("resource %q \"imported\" {\n  name = \"imported\"\n  %s\n}\n", resourceType, attributes),
						ResourceName: resourceType + ".imported",
						ImportState:  true,
						ImportStateIdFunc: func(s *terraform.State) (string, error) {
							return s.RootModule().Resources[otherType+".other"].Primary.ID, nil
						},
						ExpectError: regexp.MustCompile(fmt.Sprintf(`is a %s feed`, otherFeedType)),
					},
				},
			})
		})
	}
}

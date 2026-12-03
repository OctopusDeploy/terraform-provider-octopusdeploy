package octopusdeploy_framework

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// An API key cannot create a GitHub App connection, so this only reads the empty list of a new space.
func TestAccDataSourceGitHubAppConnections(t *testing.T) {
	t.Parallel()
	space := NewTestSpace(t)
	address := "data.octopusdeploy_github_app_connections.connections"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`data "octopusdeploy_github_app_connections" "connections" {
  space_id = %q
}`, space.ID),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "space_id", space.ID),
					resource.TestCheckResourceAttr(address, "connections.#", "0"),
					resource.TestCheckResourceAttrSet(address, "id"),
				),
			},
			{
				// Without space_id, the provider's space is used.
				Config: space.ProviderConfig() + `data "octopusdeploy_github_app_connections" "connections" {}`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(address, "space_id", space.ID),
					resource.TestCheckResourceAttr(address, "connections.#", "0"),
				),
			},
		},
	})
}

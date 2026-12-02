package octopusdeploy_framework

import (
	"fmt"
	"regexp"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Resources that had no test.

func TestAccTentacleCertificate(t *testing.T) {
	prefix := "octopusdeploy_tentacle_certificate.certificate"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{{
			Config: `resource "octopusdeploy_tentacle_certificate" "certificate" {}`,
			Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttrSet(prefix, "id"),
				resource.TestMatchResourceAttr(prefix, "thumbprint", regexp.MustCompile(`^[0-9A-F]{40}$`)),
			),
		}},
	})
}

func TestAccProjectDeploymentFreeze(t *testing.T) {
	name := acctest.RandStringFromCharSet(20, acctest.CharSetAlpha)
	prefix := "octopusdeploy_project_deployment_freeze.freeze"
	start := time.Now().UTC().AddDate(0, 0, 7).Truncate(time.Hour)
	end := start.Add(4 * time.Hour)

	config := func(freezeName string) string {
		return fmt.Sprintf(`
			resource "octopusdeploy_environment" "environment" {
				name = "environment %[1]s"
			}

			resource "octopusdeploy_project" "project" {
				name             = "project %[1]s"
				lifecycle_id     = "Lifecycles-1"
				project_group_id = "ProjectGroups-1"
			}

			resource "octopusdeploy_project_deployment_freeze" "freeze" {
				owner_id        = octopusdeploy_project.project.id
				name            = "%[2]s"
				start           = "%[3]s"
				end             = "%[4]s"
				environment_ids = [octopusdeploy_environment.environment.id]
			}`, name, freezeName, start.Format(time.RFC3339), end.Format(time.RFC3339))
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config("freeze " + name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(prefix, "id"),
					resource.TestCheckResourceAttr(prefix, "name", "freeze "+name),
					resource.TestCheckResourceAttrPair(prefix, "owner_id", "octopusdeploy_project.project", "id"),
					resource.TestCheckResourceAttr(prefix, "environment_ids.#", "1"),
				),
			},
			{
				Config: config("renamed " + name),
				Check:  resource.TestCheckResourceAttr(prefix, "name", "renamed "+name),
			},
		},
	})
}

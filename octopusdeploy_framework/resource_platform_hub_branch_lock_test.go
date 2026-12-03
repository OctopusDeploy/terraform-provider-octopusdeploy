package octopusdeploy_framework

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Policies, process templates and a project template written to one branch in one apply. Terraform creates and
// destroys them in parallel, and Octopus fails a commit that races another commit to the branch ("cannot lock ref"),
// so the provider serialises them.
func TestAccPlatformHubParallelCommitsToOneBranch(t *testing.T) {
	t.Parallel()
	branch := usePlatformHubGitea(t)

	config := ""
	for i := 0; i < 3; i++ {
		policy := newPlatformHubPolicyTestConfig(branch)
		config += policy.hcl()
		// Parameters are a second commit after the template is created.
		config += fmt.Sprintf(`
resource "octopusdeploy_platform_hub_process_template" "template%[1]d" {
  git_ref = %[2]q
  name    = "tf %[3]s"
  parameters = [
    {
      name             = "Message"
      display_settings = { "Octopus.ControlType" = "SingleLineText" }
      default_values   = [{ value = "hello" }]
    },
  ]
}
`, i, branch, strings.ToLower(acctest.RandStringFromCharSet(16, acctest.CharSetAlpha)))
	}
	config += newPlatformHubProjectTemplateTestConfig(branch).hcl()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("octopusdeploy_platform_hub_process_template.template0", "parameters.#", "1"),
					resource.TestCheckResourceAttr("octopusdeploy_platform_hub_process_template.template1", "parameters.#", "1"),
					resource.TestCheckResourceAttr("octopusdeploy_platform_hub_process_template.template2", "parameters.#", "1"),
				),
			},
			{
				Config:   config,
				PlanOnly: true,
			},
		},
	})
}

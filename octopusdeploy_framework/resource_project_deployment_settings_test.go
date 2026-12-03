package octopusdeploy_framework

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
)

// A failure to read a database project's deployment settings must be reported, not silently leave the state as it was.
func TestAccProjectDeploymentSettingsReadErrorIsReported(t *testing.T) {
	space := NewTestSpace(t)
	realURL := os.Getenv("OCTOPUS_URL")
	target, err := url.Parse(realURL)
	if err != nil {
		t.Fatal(err)
	}
	failing := regexp.MustCompile(`/projects/[^/]+/deploymentsettings$`)
	proxy := httputil.NewSingleHostReverseProxy(target)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && failing.MatchString(r.URL.Path) {
			http.Error(w, `{"ErrorMessage":"deployment settings unavailable"}`, http.StatusInternalServerError)
			return
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)

	config := space.ProviderConfig() + fmt.Sprintf(`
resource "octopusdeploy_project" "test" {
  name             = "%s"
  lifecycle_id     = "%s"
  project_group_id = "%s"
}
`, acctest.RandStringFromCharSet(20, acctest.CharSetAlpha), space.LifecycleID, space.ProjectGroupID)

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { TestAccPreCheck(t) },
		ProtoV6ProviderFactories: ProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{Config: config},
			{
				PreConfig:   func() { t.Setenv("OCTOPUS_URL", server.URL) },
				Config:      config,
				ExpectError: regexp.MustCompile(`error reading deployment settings`),
			},
			{
				PreConfig: func() { t.Setenv("OCTOPUS_URL", realURL) },
				Config:    config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}

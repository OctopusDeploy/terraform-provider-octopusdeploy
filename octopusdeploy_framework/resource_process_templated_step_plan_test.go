package octopusdeploy_framework

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/client"
	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/schemas"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/stretchr/testify/require"
)

type templatedStepPlanTransport func(*http.Request) (*http.Response, error)

func (roundTrip templatedStepPlanTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return roundTrip(req)
}

func TestProcessTemplatedStepModifyPlanTemplateVersion(t *testing.T) {
	const scriptBody = "Octopus.Action.Script.ScriptBody"

	ctx := context.Background()
	schema := schemas.ProcessTemplatedStepSchema{}.GetResourceSchema()
	object := schema.Type().TerraformType(ctx).(tftypes.Object)
	fields := make(map[string]tftypes.Value, len(object.AttributeTypes))
	for name, fieldType := range object.AttributeTypes {
		fields[name] = tftypes.NewValue(fieldType, nil)
	}
	prior := tfsdk.Plan{Schema: schema, Raw: tftypes.NewValue(object, fields)}
	require.False(t, prior.SetAttribute(ctx, path.Root("space_id"), types.StringValue("Spaces-1")).HasError())
	require.False(t, prior.SetAttribute(ctx, path.Root("template_id"), types.StringValue("ActionTemplates-1")).HasError())
	require.False(t, prior.SetAttribute(ctx, path.Root("template_version"), types.Int32Value(1)).HasError())
	require.False(t, prior.SetAttribute(ctx, path.Root("template_properties"), types.MapValueMust(
		types.StringType, map[string]attr.Value{scriptBody: types.StringValue("old script")},
	)).HasError())
	require.False(t, prior.SetAttribute(ctx, path.Root("parameters"), types.MapValueMust(types.StringType, nil)).HasError())
	require.False(t, prior.SetAttribute(ctx, path.Root("execution_properties"), types.MapValueMust(types.StringType, nil)).HasError())

	var templateRequests []string
	httpClient := &http.Client{Transport: templatedStepPlanTransport(func(req *http.Request) (*http.Response, error) {
		body := "{}"
		switch strings.TrimSuffix(req.URL.Path, "/") {
		case "/api", "/api/Spaces-1":
		case "/api/Spaces-1/actiontemplates/ActionTemplates-1/versions/0":
			templateRequests = append(templateRequests, req.URL.Path)
			body = `{"Properties":{"Octopus.Action.Script.ScriptBody":"old script"}}`
		case "/api/Spaces-1/actiontemplates/ActionTemplates-1/versions/2":
			templateRequests = append(templateRequests, req.URL.Path)
			body = `{"Properties":{"Octopus.Action.Script.ScriptBody":"new script"}}`
		default:
			t.Fatalf("unexpected request: %s", req.URL.Path)
		}
		return &http.Response{StatusCode: http.StatusOK, ContentLength: int64(len(body)), Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	octopusClient, err := client.NewClientWithCredentials(
		httpClient, &url.URL{Scheme: "https", Host: "example.invalid"}, &client.ApiKey{}, "Spaces-1", "test",
	)
	require.NoError(t, err)
	step := &processTemplatedStepResource{Config: &Config{Client: octopusClient}}

	for _, test := range []struct {
		name    string
		version types.Int32
	}{
		{"unknown version", types.Int32Unknown()},
		{"known new version", types.Int32Value(2)},
	} {
		t.Run(test.name, func(t *testing.T) {
			templateRequests = nil
			plan := prior
			require.False(t, plan.SetAttribute(ctx, path.Root("template_version"), test.version).HasError())
			require.False(t, plan.SetAttribute(ctx, path.Root("template_properties"), types.MapUnknown(types.StringType)).HasError())
			resp := resource.ModifyPlanResponse{Plan: plan}
			step.ModifyPlan(ctx, resource.ModifyPlanRequest{
				Plan: plan, State: tfsdk.State{Schema: schema, Raw: prior.Raw},
			}, &resp)
			require.False(t, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)

			var properties types.Map
			require.False(t, resp.Plan.GetAttribute(ctx, path.Root("template_properties"), &properties).HasError())
			if test.version.IsUnknown() {
				require.True(t, properties.IsUnknown(), "unexpected concrete plan: %v (template requests: %v)", properties, templateRequests)
				require.Empty(t, templateRequests)
			} else {
				require.Equal(t, types.StringValue("new script"), properties.Elements()[scriptBody])
				require.Equal(t, []string{"/api/Spaces-1/actiontemplates/ActionTemplates-1/versions/2"}, templateRequests)
			}
		})
	}
}

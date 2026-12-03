package main

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

const providerTypeName = "octopusdeploy"

// loadDocBlocks returns, for each generated docs page (such as "resources/machine_policy.md"), the limits of every
// list and set block in that schema, keyed by dotted block path.
func loadDocBlocks(ctx context.Context) map[string]map[string]limits {
	p := octopusdeploy_framework.NewOctopusDeployFrameworkProvider()
	pages := map[string]map[string]limits{}

	for _, newResource := range p.Resources(ctx) {
		r := newResource()
		var metadata resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: providerTypeName}, &metadata)
		var response resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &response)

		blocks := map[string]limits{}
		collectResourceBlocks(ctx, "", response.Schema.Blocks, blocks)
		pages["resources/"+docName(metadata.TypeName)] = blocks
	}

	for _, newDataSource := range p.DataSources(ctx) {
		d := newDataSource()
		var metadata datasource.MetadataResponse
		d.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: providerTypeName}, &metadata)
		var response datasource.SchemaResponse
		d.Schema(ctx, datasource.SchemaRequest{}, &response)

		blocks := map[string]limits{}
		collectDataSourceBlocks(ctx, "", response.Schema.Blocks, blocks)
		pages["data-sources/"+docName(metadata.TypeName)] = blocks
	}
	return pages
}

func docName(typeName string) string {
	return strings.TrimPrefix(typeName, providerTypeName+"_") + ".md"
}

func collectResourceBlocks(ctx context.Context, prefix string, blocks map[string]resourceschema.Block, into map[string]limits) {
	for name, block := range blocks {
		path := prefix + name
		switch b := block.(type) {
		case resourceschema.ListNestedBlock:
			into[path] = listLimits(ctx, b.Validators)
			collectResourceBlocks(ctx, path+".", b.NestedObject.Blocks, into)
		case resourceschema.SetNestedBlock:
			into[path] = setLimits(ctx, b.Validators)
			collectResourceBlocks(ctx, path+".", b.NestedObject.Blocks, into)
		case resourceschema.SingleNestedBlock:
			collectResourceBlocks(ctx, path+".", b.Blocks, into)
		}
	}
}

func collectDataSourceBlocks(ctx context.Context, prefix string, blocks map[string]datasourceschema.Block, into map[string]limits) {
	for name, block := range blocks {
		path := prefix + name
		switch b := block.(type) {
		case datasourceschema.ListNestedBlock:
			into[path] = listLimits(ctx, b.Validators)
			collectDataSourceBlocks(ctx, path+".", b.NestedObject.Blocks, into)
		case datasourceschema.SetNestedBlock:
			into[path] = setLimits(ctx, b.Validators)
			collectDataSourceBlocks(ctx, path+".", b.NestedObject.Blocks, into)
		case datasourceschema.SingleNestedBlock:
			collectDataSourceBlocks(ctx, path+".", b.Blocks, into)
		}
	}
}

func listLimits(ctx context.Context, validators []validator.List) limits {
	var descriptions []string
	for _, v := range validators {
		descriptions = append(descriptions, v.Description(ctx))
	}
	return limitsFromDescriptions(descriptions)
}

func setLimits(ctx context.Context, validators []validator.Set) limits {
	var descriptions []string
	for _, v := range validators {
		descriptions = append(descriptions, v.Description(ctx))
	}
	return limitsFromDescriptions(descriptions)
}

// Descriptions of listvalidator and setvalidator SizeAtLeast, SizeAtMost and SizeBetween.
var (
	atLeastDescription = regexp.MustCompile(`^(?:list|set) must contain at least (\d+) elements`)
	atMostDescription  = regexp.MustCompile(`^(?:list|set) must contain (?:at least \d+ elements and )?at most (\d+) elements$`)
)

// limitsFromDescriptions combines size validator descriptions into the tightest Min and Max.
func limitsFromDescriptions(descriptions []string) limits {
	var result limits
	for _, description := range descriptions {
		if match := atLeastDescription.FindStringSubmatch(description); match != nil {
			if n, _ := strconv.Atoi(match[1]); n > result.Min {
				result.Min = n
			}
		}
		if match := atMostDescription.FindStringSubmatch(description); match != nil {
			if n, _ := strconv.Atoi(match[1]); result.Max == 0 || n < result.Max {
				result.Max = n
			}
		}
	}
	return result
}

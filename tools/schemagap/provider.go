package main

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

// providerResource is one resource type the provider registers.
type providerResource struct {
	Type string
	// Attributes holds every attribute and block name at any nesting depth. The provider often flattens API
	// objects or nests API properties, so a property counts as covered wherever its name appears.
	Attributes map[string]bool
	// ResourceFile and SchemaFile are repository-relative paths, empty when not found.
	ResourceFile string
	SchemaFile   string
}

// loadProviderResources reads the registered resources and their schemas from the provider in this repository.
// sourceDir is the provider package directory, used to locate each resource's source files.
func loadProviderResources(ctx context.Context, sourceDir string) (map[string]*providerResource, error) {
	declarations, err := findStructDeclarations(sourceDir)
	if err != nil {
		return nil, err
	}

	p := octopusdeploy_framework.NewOctopusDeployFrameworkProvider()
	resources := map[string]*providerResource{}
	for _, newResource := range p.Resources(ctx) {
		r := newResource()

		var metadata resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "octopusdeploy"}, &metadata)

		var schemaResponse resource.SchemaResponse
		r.Schema(ctx, resource.SchemaRequest{}, &schemaResponse)

		attributes := map[string]bool{}
		collectAttributes(schemaResponse.Schema.Attributes, schemaResponse.Schema.Blocks, attributes)

		pr := &providerResource{Type: metadata.TypeName, Attributes: attributes}
		pr.ResourceFile, pr.SchemaFile = locateSources(r, declarations)
		resources[metadata.TypeName] = pr
	}
	return resources, nil
}

func collectAttributes(attributes map[string]schema.Attribute, blocks map[string]schema.Block, into map[string]bool) {
	for name, attribute := range attributes {
		into[name] = true
		switch a := attribute.(type) {
		case schema.SingleNestedAttribute:
			collectAttributes(a.Attributes, nil, into)
		case schema.ListNestedAttribute:
			collectAttributes(a.NestedObject.Attributes, nil, into)
		case schema.SetNestedAttribute:
			collectAttributes(a.NestedObject.Attributes, nil, into)
		case schema.MapNestedAttribute:
			collectAttributes(a.NestedObject.Attributes, nil, into)
		}
	}
	for name, block := range blocks {
		into[name] = true
		switch b := block.(type) {
		case schema.SingleNestedBlock:
			collectAttributes(b.Attributes, b.Blocks, into)
		case schema.ListNestedBlock:
			collectAttributes(b.NestedObject.Attributes, b.NestedObject.Blocks, into)
		case schema.SetNestedBlock:
			collectAttributes(b.NestedObject.Attributes, b.NestedObject.Blocks, into)
		}
	}
}

var (
	structDeclaration = regexp.MustCompile(`(?m)^type (\w+) struct`)
	schemaReference   = regexp.MustCompile(`schemas\.(\w+)\{\}`)
)

// findStructDeclarations maps each struct type name declared under dir to the file declaring it.
func findStructDeclarations(dir string) (map[string]string, error) {
	declarations := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".go" || regexp.MustCompile(`_test\.go$`).MatchString(path) {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, match := range structDeclaration.FindAllStringSubmatch(string(content), -1) {
			declarations[match[1]] = path
		}
		return nil
	})
	return declarations, err
}

// locateSources finds the file declaring the resource's type and the file declaring the schema type it uses.
func locateSources(r resource.Resource, declarations map[string]string) (resourceFile, schemaFile string) {
	t := reflect.TypeOf(r)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	resourceFile = declarations[t.Name()]
	if resourceFile == "" {
		return "", ""
	}
	content, err := os.ReadFile(resourceFile)
	if err != nil {
		return resourceFile, ""
	}
	for _, match := range schemaReference.FindAllStringSubmatch(string(content), -1) {
		if file, ok := declarations[match[1]]; ok {
			return resourceFile, file
		}
	}
	return resourceFile, ""
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

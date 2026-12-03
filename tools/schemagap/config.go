package main

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// config is the ignore file: what the provider deliberately does not support, and property names that differ.
type config struct {
	// Resources are server objects the provider should not manage. API is a create model ("CreateDeploymentCommand")
	// or one type of a polymorphic object ("FeedResource.FeedType=BuiltIn").
	Resources []ignoredResource `yaml:"resources"`
	// Properties are API properties a provider resource should not expose. Resource "*" matches every resource.
	Properties []ignoredProperty `yaml:"properties"`
	// Aliases name the attribute that covers a property whose name differs. Resource "*" matches every resource.
	Aliases []alias `yaml:"aliases"`
}

type ignoredResource struct {
	API    string `yaml:"api"`
	Reason string `yaml:"reason"`
	used   bool
}

type ignoredProperty struct {
	Resource string `yaml:"resource"`
	Property string `yaml:"property"`
	Reason   string `yaml:"reason"`
	used     bool
}

type alias struct {
	Resource  string `yaml:"resource"`
	Property  string `yaml:"property"`
	Attribute string `yaml:"attribute"`
	used      bool
}

func loadConfig(path string) (*config, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c config
	if err := yaml.Unmarshal(content, &c); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	for _, r := range c.Resources {
		if r.API == "" || r.Reason == "" {
			return nil, fmt.Errorf("%s: every resources entry needs api and reason (got %+v)", path, r)
		}
	}
	for _, p := range c.Properties {
		if p.Resource == "" || p.Property == "" || p.Reason == "" {
			return nil, fmt.Errorf("%s: every properties entry needs resource, property and reason (got %+v)", path, p)
		}
	}
	for _, a := range c.Aliases {
		if a.Resource == "" || a.Property == "" || a.Attribute == "" {
			return nil, fmt.Errorf("%s: every aliases entry needs resource, property and attribute (got %+v)", path, a)
		}
	}
	return &c, nil
}

func (c *config) resourceIgnored(api string) (string, bool) {
	for i := range c.Resources {
		if c.Resources[i].API == api {
			c.Resources[i].used = true
			return c.Resources[i].Reason, true
		}
	}
	return "", false
}

func (c *config) propertyIgnored(resource, property string) bool {
	ignored := false
	for i := range c.Properties {
		p := &c.Properties[i]
		if p.Property == property && (p.Resource == resource || p.Resource == "*") {
			p.used = true
			ignored = true
		}
	}
	return ignored
}

// aliasesFor returns the attribute names configured to cover property on resource.
func (c *config) aliasesFor(resource, property string) []string {
	var attributes []string
	for i := range c.Aliases {
		a := &c.Aliases[i]
		if a.Property == property && (a.Resource == resource || a.Resource == "*") {
			attributes = append(attributes, a.Attribute)
		}
	}
	return attributes
}

// markAliasUsed records that an alias covered a property, so it is not reported as stale.
func (c *config) markAliasUsed(resource, property, attribute string) {
	for i := range c.Aliases {
		a := &c.Aliases[i]
		if a.Property == property && a.Attribute == attribute && (a.Resource == resource || a.Resource == "*") {
			a.used = true
		}
	}
}

// staleEntries lists entries that matched nothing in this run: the gap was fixed, or the server or mapping changed.
func (c *config) staleEntries() []string {
	var stale []string
	for _, r := range c.Resources {
		if !r.used {
			stale = append(stale, fmt.Sprintf("resources: api %q", r.API))
		}
	}
	for _, p := range c.Properties {
		if !p.used {
			stale = append(stale, fmt.Sprintf("properties: resource %q, property %q", p.Resource, p.Property))
		}
	}
	for _, a := range c.Aliases {
		if !a.used {
			stale = append(stale, fmt.Sprintf("aliases: resource %q, property %q, attribute %q", a.Resource, a.Property, a.Attribute))
		}
	}
	return stale
}

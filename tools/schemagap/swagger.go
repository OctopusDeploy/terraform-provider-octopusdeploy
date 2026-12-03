package main

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// swaggerDocument is the subset of the server's Swagger 2.0 document (/api/swagger.json) this tool reads.
type swaggerDocument struct {
	Info struct {
		Version string `json:"version"`
	} `json:"info"`
	Paths       map[string]map[string]json.RawMessage `json:"paths"`
	Definitions map[string]swaggerModel               `json:"definitions"`
}

type swaggerModel struct {
	Properties map[string]swaggerProperty `json:"properties"`
	Required   []string                   `json:"required"`
}

type swaggerProperty struct {
	Type        string           `json:"type"`
	Format      string           `json:"format"`
	Description string           `json:"description"`
	Enum        []string         `json:"enum"`
	ReadOnly    bool             `json:"readOnly"`
	Ref         string           `json:"$ref"`
	Items       *swaggerProperty `json:"items"`
}

type swaggerOperation struct {
	OperationID string `json:"operationId"`
	Parameters  []struct {
		In     string `json:"in"`
		Schema struct {
			Ref string `json:"$ref"`
		} `json:"schema"`
	} `json:"parameters"`
	Responses map[string]struct {
		Schema struct {
			Ref string `json:"$ref"`
		} `json:"schema"`
	} `json:"responses"`
}

// api is the parsed swagger document.
type api struct {
	Version string
	Models  map[string]swaggerModel
	// Endpoints lists "METHOD path" for every operation that takes or returns each model.
	Endpoints map[string][]string
	// CreateModels are the request bodies of create operations: each is a kind of object the server can create.
	CreateModels []string
}

var createModelName = regexp.MustCompile(`^(Create|Register)\w*Command(V\d+)?$`)

// alwaysIgnoredProperties are bookkeeping properties every resource has.
var alwaysIgnoredProperties = map[string]bool{"Id": true, "Links": true, "LastModifiedOn": true, "LastModifiedBy": true}

func parseSwagger(content []byte) (*api, error) {
	var doc swaggerDocument
	if err := json.Unmarshal(content, &doc); err != nil {
		return nil, fmt.Errorf("parsing swagger document: %w", err)
	}

	a := &api{Version: doc.Info.Version, Models: doc.Definitions, Endpoints: map[string][]string{}}
	creates := map[string]bool{}
	for path, operations := range doc.Paths {
		for method, raw := range operations {
			var op swaggerOperation
			if json.Unmarshal(raw, &op) != nil {
				continue // path-level parameters, not an operation
			}
			endpoint := strings.ToUpper(method) + " " + path
			for _, parameter := range op.Parameters {
				if parameter.In != "body" {
					continue
				}
				model := refName(parameter.Schema.Ref)
				if model == "" {
					continue
				}
				a.Endpoints[model] = append(a.Endpoints[model], endpoint)
				if method == "post" && createModelName.MatchString(model) {
					creates[model] = true
				}
			}
			for code, response := range op.Responses {
				if model := refName(response.Schema.Ref); model != "" && strings.HasPrefix(code, "2") {
					a.Endpoints[model] = append(a.Endpoints[model], endpoint)
				}
			}
		}
	}
	for model := range a.Endpoints {
		sort.Strings(a.Endpoints[model])
		a.Endpoints[model] = compactStrings(a.Endpoints[model])
	}
	a.CreateModels = sortedKeys(creates)
	return a, nil
}

// writableProperties returns the model's properties a client can set, by name.
func (a *api) writableProperties(model string) map[string]swaggerProperty {
	properties := map[string]swaggerProperty{}
	for name, property := range a.Models[model].Properties {
		if !property.ReadOnly && !alwaysIgnoredProperties[name] {
			properties[name] = property
		}
	}
	return properties
}

// enumValues returns the values of an enum property, given as "Model.Property".
func (a *api) enumValues(modelProperty string) ([]string, bool) {
	model, property, ok := strings.Cut(modelProperty, ".")
	if !ok {
		return nil, false
	}
	p, ok := a.Models[model].Properties[property]
	if !ok || len(p.Enum) == 0 {
		return nil, false
	}
	return p.Enum, true
}

// describeType renders a property's type for the report, such as "array of string" or "ProjectResource".
func describeType(p swaggerProperty) string {
	if p.Ref != "" {
		return refName(p.Ref)
	}
	if p.Type == "array" && p.Items != nil {
		return "array of " + describeType(*p.Items)
	}
	if p.Format != "" {
		return p.Type + " (" + p.Format + ")"
	}
	return p.Type
}

func refName(ref string) string {
	if i := strings.LastIndex(ref, "/"); i >= 0 {
		return ref[i+1:]
	}
	return ref
}

func compactStrings(values []string) []string {
	out := values[:0]
	for i, v := range values {
		if i == 0 || v != values[i-1] {
			out = append(out, v)
		}
	}
	return out
}

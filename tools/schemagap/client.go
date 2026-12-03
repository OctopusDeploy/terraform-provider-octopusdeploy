package main

import (
	"reflect"
	"strings"
)

// clientField is a JSON field of a go-octopusdeploy struct.
type clientField struct {
	JSONName string
	GoName   string
	GoType   string
	Struct   string // package-qualified struct name, such as "accounts.AzureOIDCAccount"
}

// clientFields returns the JSON fields of a go-octopusdeploy struct value, including fields of embedded structs.
func clientFields(value any) []clientField {
	t := reflect.TypeOf(value)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	var fields []clientField
	collectClientFields(t, structName(t), &fields)
	return fields
}

func collectClientFields(t reflect.Type, owner string, into *[]clientField) {
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			continue
		}
		if f.Anonymous && name == "" {
			embedded := f.Type
			if embedded.Kind() == reflect.Pointer {
				embedded = embedded.Elem()
			}
			if embedded.Kind() == reflect.Struct {
				collectClientFields(embedded, owner, into)
			}
			continue
		}
		if !f.IsExported() {
			continue
		}
		if name == "" {
			name = f.Name
		}
		if alwaysIgnoredProperties[name] {
			continue
		}
		*into = append(*into, clientField{JSONName: name, GoName: f.Name, GoType: f.Type.String(), Struct: owner})
	}
}

func structName(t reflect.Type) string {
	pkg := t.PkgPath()
	if i := strings.LastIndex(pkg, "/"); i >= 0 {
		pkg = pkg[i+1:]
	}
	return pkg + "." + t.Name()
}

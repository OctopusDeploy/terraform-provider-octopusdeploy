package main

import (
	"context"
	"flag"
	"log"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

//go:generate go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs
//go:generate go run ./tools/docsblocklimits

func main() {
	var debugMode bool
	flag.BoolVar(&debugMode, "debug", false, "set to true to run the provider with support for debuggers like delve")
	flag.Parse()

	address := "registry.terraform.io/OctopusDeploy/octopusdeploy"
	if debugMode {
		address = "octopus.com/com/octopusdeploy"
	}

	err := providerserver.Serve(context.Background(), func() provider.Provider {
		return octopusdeploy_framework.NewOctopusDeployFrameworkProvider()
	}, providerserver.ServeOpts{
		Address: address,
		Debug:   debugMode,
	})
	if err != nil {
		log.Fatal(err)
	}
}

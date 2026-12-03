package schemas

import (
	"context"
	"regexp"

	"github.com/OctopusDeploy/terraform-provider-octopusdeploy/octopusdeploy_framework/util"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	datasourceSchema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	resourceSchema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ProjectSchema struct{}

var _ EntitySchema = ProjectSchema{}

const ProjectResourceName = "project"
const ProjectDataSourceName = "projects"

func (p ProjectSchema) GetResourceSchema() resourceSchema.Schema {
	return resourceSchema.Schema{
		Description: "This resource manages projects in Octopus Deploy.",
		Attributes: map[string]resourceSchema.Attribute{
			"id":                                   GetIdResourceSchema(),
			"space_id":                             GetSpaceIdResourceSchema(ProjectResourceName),
			"name":                                 GetNameResourceSchema(true),
			"description":                          GetDescriptionResourceSchema(ProjectResourceName),
			"allow_deployments_to_no_targets":      util.ResourceBool().Optional().Deprecated("This value is only valid for an associated connectivity policy and should not be specified here.").Build(),
			"auto_create_release":                  util.ResourceBool().Optional().Computed().PlanModifiers(boolplanmodifier.UseStateForUnknown()).Deprecated("This attribute is deprecated in favor of resource octopusdeploy_project_auto_create_release.").Build(),
			"cloned_from_project_id":               util.ResourceString().Optional().Description("The ID of the project this project was cloned from.").Build(),
			"default_guided_failure_mode":          util.ResourceString().Optional().Computed().PlanModifiers(stringplanmodifier.UseStateForUnknown()).Build(),
			"default_to_skip_if_already_installed": util.ResourceBool().Optional().Computed().PlanModifiers(boolplanmodifier.UseStateForUnknown()).Build(),
			"deprovisioning_runbook_id":            util.ResourceString().Optional().Description("The ID of the runbook to run when deprovisioning an ephemeral environment for this project.").Build(),
			"deployment_changes_template":          util.ResourceString().Optional().Computed().PlanModifiers(stringplanmodifier.UseStateForUnknown()).Build(),
			"discrete_channel_release":             util.ResourceBool().Deprecated("use is_discrete_channel_release instead").Optional().Computed().PlanModifiers(boolplanmodifier.UseStateForUnknown()).Description("Treats releases of different channels to the same environment as a separate deployment dimension").Build(),
			"is_disabled":                          util.ResourceBool().Optional().Computed().PlanModifiers(boolplanmodifier.UseStateForUnknown()).Build(),
			"is_discrete_channel_release":          util.ResourceBool().Optional().Computed().PlanModifiers(boolplanmodifier.UseStateForUnknown()).Validators(stringvalidator.ConflictsWith(path.Expressions{path.MatchRoot("discrete_channel_release")}...)).Description("Treats releases of different channels to the same environment as a separate deployment dimension").Build(),
			"is_version_controlled":                util.ResourceBool().Optional().Computed().PlanModifiers(boolplanmodifier.UseStateForUnknown()).Build(),
			"lifecycle_id":                         util.ResourceString().Required().Description("The lifecycle ID associated with this project.").Build(),
			"project_group_id":                     util.ResourceString().Required().Description("The project group ID associated with this project.").Build(),
			"provisioning_runbook_id":              util.ResourceString().Optional().Description("The ID of the runbook to run when provisioning an ephemeral environment for this project.").Build(),
			"tenanted_deployment_participation":    util.ResourceString().Optional().Computed().PlanModifiers(stringplanmodifier.UseStateForUnknown()).Description("The tenanted deployment mode of the resource. Valid account types are `Untenanted`, `TenantedOrUntenanted`, or `Tenanted`.").Build(),
			"included_library_variable_sets":       util.ResourceSet(types.StringType).Optional().Computed().PlanModifiers(setplanmodifier.UseStateForUnknown()).Description("The list of included library variable set IDs.").Build(),
			"release_notes_template":               util.ResourceString().Optional().Computed().PlanModifiers(stringplanmodifier.UseStateForUnknown()).Build(),
			"slug":                                 util.ResourceString().Optional().Computed().PlanModifiers(stringplanmodifier.UseStateForUnknown()).Description("A human-readable, unique identifier, used to identify a project.").Build(),
			"deployment_process_id":                util.ResourceString().Computed().PlanModifiers(stringplanmodifier.UseStateForUnknown()).Build(),
			"variable_set_id":                      util.ResourceString().Computed().PlanModifiers(stringplanmodifier.UseStateForUnknown()).Build(),
			"project_tags": resourceSchema.SetAttribute{
				Description: "A list of project tags associated with this resource.",
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
			},
			"project_template": getProjectTemplateResourceAttribute(),
		},
		Blocks: map[string]resourceSchema.Block{
			// This is correct object that return from api for project object not a list string.
			"auto_deploy_release_overrides": resourceSchema.ListNestedBlock{
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"environment_id": util.ResourceString().Optional().Build(),
						"release_id":     util.ResourceString().Optional().Build(),
						"tenant_id":      util.ResourceString().Optional().Build(),
					},
				},
			},
			"connectivity_policy": resourceSchema.ListNestedBlock{
				NestedObject: resourceSchema.NestedBlockObject{
					PlanModifiers: []planmodifier.Object{
						objectplanmodifier.UseStateForUnknown(),
					},
					Attributes: map[string]resourceSchema.Attribute{
						"allow_deployments_to_no_targets": util.ResourceBool().Optional().Computed().Default(false).PlanModifiers(boolplanmodifier.UseStateForUnknown()).Build(),
						"exclude_unhealthy_targets":       util.ResourceBool().Optional().Computed().Default(false).PlanModifiers(boolplanmodifier.UseStateForUnknown()).Build(),
						"skip_machine_behavior":           util.ResourceString().Optional().Computed().Default("None").PlanModifiers(stringplanmodifier.UseStateForUnknown()).Build(),
						"target_roles":                    util.ResourceList(types.StringType).Optional().Computed().PlanModifiers(listplanmodifier.UseStateForUnknown()).Build(),
					},
				},
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"git_anonymous_persistence_settings": resourceSchema.ListNestedBlock{
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"url":                util.ResourceString().Required().Description("The URL associated with these version control settings.").Build(),
						"base_path":          util.ResourceString().Optional().Computed().Default(".octopus").Description("The base path associated with these version control settings.").Build(),
						"default_branch":     util.ResourceString().Optional().Description("The default branch associated with these version control settings.").Build(),
						"protected_branches": util.ResourceSet(types.StringType).Optional().Computed().PlanModifiers(setplanmodifier.UseStateForUnknown()).Description("A list of protected branch patterns.").Build(),
					},
				},
				Description: "Provides Git-related persistence settings for a version-controlled project.",
			},
			"git_github_app_persistence_settings": resourceSchema.ListNestedBlock{
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"github_connection_id": util.ResourceString().Required().Description("The ID of the GitHub App connection to use for authenticating with the Git repository.").Build(),
						"url":                  util.ResourceString().Required().Description("The URL associated with these version control settings.").Build(),
						"base_path":            util.ResourceString().Optional().Computed().Default(".octopus").Description("The base path associated with these version control settings.").Build(),
						"default_branch":       util.ResourceString().Optional().Description("The default branch associated with these version control settings.").Build(),
						"protected_branches":   util.ResourceSet(types.StringType).Optional().Computed().PlanModifiers(setplanmodifier.UseStateForUnknown()).Description("A list of protected branch patterns.").Build(),
					},
				},
				Description: "Provides Git-related persistence settings for a version-controlled project, authenticating via a GitHub App connection.",
			},
			"git_library_persistence_settings": resourceSchema.ListNestedBlock{
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"git_credential_id":  util.ResourceString().Required().Build(),
						"url":                util.ResourceString().Required().Description("The URL associated with these version control settings.").Build(),
						"base_path":          util.ResourceString().Optional().Computed().Default(".octopus").Description("The base path associated with these version control settings.").Build(),
						"default_branch":     util.ResourceString().Optional().Description("The default branch associated with these version control settings.").Build(),
						"protected_branches": util.ResourceSet(types.StringType).Optional().Computed().PlanModifiers(setplanmodifier.UseStateForUnknown()).Description("A list of protected branch patterns.").Build(),
					},
				},
				Description: "Provides Git-related persistence settings for a version-controlled project.",
			},
			"git_username_password_persistence_settings": resourceSchema.ListNestedBlock{
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"url":                util.ResourceString().Required().Description("The URL associated with these version control settings.").Build(),
						"username":           util.ResourceString().Required().Description("The username for the Git credential.").Build(),
						"password":           util.ResourceString().Sensitive().Required().Description("The password for the Git credential").Build(), //util.GetPasswordResourceSchema(false),
						"base_path":          util.ResourceString().Optional().Computed().Default(".octopus").Description("The base path associated with these version control settings.").Build(),
						"default_branch":     util.ResourceString().Optional().Description("The default branch associated with these version control settings.").Build(),
						"protected_branches": util.ResourceSet(types.StringType).Optional().Computed().PlanModifiers(setplanmodifier.UseStateForUnknown()).Description("A list of protected branch patterns.").Build(),
					},
				},
				Description: "Provides Git-related persistence settings for a version-controlled project.",
			},
			"jira_service_management_extension_settings": resourceSchema.ListNestedBlock{
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"connection_id":             util.ResourceString().Required().Description("The connection identifier associated with the extension settings.").Build(),
						"is_enabled":                util.ResourceBool().Required().Description("Specifies whether or not this extension is enabled for this project.").Build(),
						"service_desk_project_name": util.ResourceString().Required().Description("The project name associated with this extension.").Build(),
					},
				},
				Description: "Provides extension settings for the Jira Service Management (JSM) integration for this project.",
			},
			"servicenow_extension_settings": resourceSchema.ListNestedBlock{
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"connection_id":                       util.ResourceString().Required().Description("The connection identifier associated with the extension settings.").Build(),
						"is_enabled":                          util.ResourceBool().Required().Description("Specifies whether or not this extension is enabled for this project.").Build(),
						"is_state_automatically_transitioned": util.ResourceBool().Required().Description("Specifies whether or not this extension will automatically transition the state of a deployment for this project.").Build(),
						"standard_change_template_name":       util.ResourceString().Optional().Description("The name of the standard change template associated with this extension. If provided, deployments will create a standard change based on the provided template, otherwise a normal change will be created.").Build(),
					},
				},
				Description: "Provides extension settings for the ServiceNow integration for this project.",
			},
			"template": resourceSchema.ListNestedBlock{
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"id":            util.ResourceString().Optional().Computed().PlanModifiers(stringplanmodifier.UseStateForUnknown()).Description("The ID of the template parameter.").Build(),
						"name":          util.ResourceString().Required().Description("The name of the variable set by the parameter. The name can contain letters, digits, dashes and periods.").Build(),
						"label":         util.ResourceString().Optional().Description("The label shown beside the parameter when presented in the deployment process.").Build(),
						"help_text":     util.ResourceString().Optional().Description("The help presented alongside the parameter input.").Build(),
						"default_value": util.ResourceString().Optional().Description("A default value for the parameter, if applicable. This can be a hard-coded value or a variable reference.").Build(),
						"display_settings": resourceSchema.MapAttribute{
							Description: "The display settings for the parameter.",
							ElementType: types.StringType,
							Optional:    true,
						},
					},
				},
			},
			"versioning_strategy": resourceSchema.ListNestedBlock{
				DeprecationMessage: "octopusdeploy_project.versioning_strategy is deprecated in favor of resource octopusdeploy_project_versioning_strategy. See https://oc.to/deprecation-tfp-project-versioning-strategy for more info and migration guidance.",
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"donor_package_step_id": util.ResourceString().Optional().Build(),
						"template":              util.ResourceString().Optional().Computed().Build(),
					},
					Blocks: map[string]resourceSchema.Block{
						"donor_package": resourceSchema.ListNestedBlock{
							NestedObject: resourceSchema.NestedBlockObject{
								Attributes: map[string]resourceSchema.Attribute{
									"deployment_action": util.ResourceString().Optional().Build(),
									"package_reference": util.ResourceString().Optional().Build(),
								},
							},
						},
					},
				},
			},
			"release_creation_strategy": resourceSchema.ListNestedBlock{
				DeprecationMessage: "octopusdeploy_project.release_creation_strategy is deprecated in favor of resource octopusdeploy_project_auto_create_release. See https://oc.to/deprecation-tfp-project-auto-create-release for more info and migration guidance.",
				NestedObject: resourceSchema.NestedBlockObject{
					Attributes: map[string]resourceSchema.Attribute{
						"channel_id":                       util.ResourceString().Optional().Build(),
						"release_creation_package_step_id": util.ResourceString().Optional().Build(),
					},
					Blocks: map[string]resourceSchema.Block{
						"release_creation_package": resourceSchema.ListNestedBlock{
							NestedObject: resourceSchema.NestedBlockObject{
								Attributes: map[string]resourceSchema.Attribute{
									"deployment_action": util.ResourceString().Optional().Build(),
									"package_reference": util.ResourceString().Optional().Build(),
								},
							},
						},
					},
				},
			},
		},
	}
}

func (p ProjectSchema) GetDatasourceSchema() datasourceSchema.Schema {
	return datasourceSchema.Schema{
		Description: "Provides information about existing Octopus Deploy projects.",
		Attributes: map[string]datasourceSchema.Attribute{
			"id":                     util.DataSourceString().Computed().Description("An auto-generated identifier that includes the timestamp when this data source was last modified.").Build(),
			"cloned_from_project_id": util.DataSourceString().Optional().Description("A filter to search for cloned resources by a project ID.").Build(),
			"ids":                    GetQueryIDsDatasourceSchema(),
			"is_clone":               util.DataSourceBool().Optional().Description("A filter to search for cloned resources.").Build(),
			"name":                   util.DataSourceString().Optional().Description("A filter to search by name").Build(),
			"partial_name":           GetQueryPartialNameDatasourceSchema(),
			"skip":                   GetQuerySkipDatasourceSchema(),
			"space_id":               util.DataSourceString().Optional().Description("A Space ID to filter by. Will revert what is specified on the provider if not set").Build(),
			"take":                   GetQueryTakeDatasourceSchema(),
			"projects":               getProjectsDataSourceAttribute(),
		},
	}
}

func getProjectsDataSourceAttribute() datasourceSchema.ListNestedAttribute {
	return datasourceSchema.ListNestedAttribute{
		Description: "A list of projects that match the filter(s).",
		Computed:    true,
		Optional:    false,
		NestedObject: datasourceSchema.NestedAttributeObject{
			Attributes: map[string]datasourceSchema.Attribute{
				"allow_deployments_to_no_targets":      util.DataSourceBool().Computed().Deprecated("Allow deployments to be created when there are no targets.").Build(),
				"auto_create_release":                  util.DataSourceBool().Computed().Build(),
				"auto_deploy_release_overrides":        getAutoDeployReleaseOverrides(),
				"cloned_from_project_id":               util.DataSourceString().Computed().Build(),
				"default_guided_failure_mode":          util.DataSourceString().Computed().Build(),
				"default_to_skip_if_already_installed": util.DataSourceBool().Computed().Build(),
				"deprovisioning_runbook_id":            util.DataSourceString().Computed().Description("The ID of the runbook to run when deprovisioning an ephemeral environment for this project.").Build(),
				"deployment_changes_template":          util.DataSourceString().Computed().Build(),
				"deployment_process_id":                util.DataSourceString().Computed().Build(),
				"description":                          util.DataSourceString().Computed().Description("The description of this project").Build(),
				"discrete_channel_release":             util.DataSourceBool().Deprecated("use is_discrete_channel_release instead").Computed().Description("Treats releases of different channels to the same environment as a separate deployment dimension").Build(),
				"id":                                   util.DataSourceString().Computed().Build(),
				"included_library_variable_sets":       util.DataSourceSet(types.StringType).Computed().Build(),
				"is_disabled":                          util.DataSourceBool().Computed().Build(),
				"is_discrete_channel_release":          util.DataSourceBool().Computed().Description("Treats releases of different channels to the same environment as a separate deployment dimension").Build(),
				"is_version_controlled":                util.DataSourceBool().Computed().Build(),
				"lifecycle_id":                         util.DataSourceString().Computed().Description("The lifecycle ID associated with this project").Build(),
				"name":                                 util.DataSourceString().Computed().Description("The name of the project in Octopus Deploy. This name must be unique.").Build(),
				"project_group_id":                     util.DataSourceString().Computed().Description("The project group ID associated with this project.").Build(),
				"provisioning_runbook_id":              util.DataSourceString().Computed().Description("The ID of the runbook to run when provisioning an ephemeral environment for this project.").Build(),
				"release_notes_template":               util.DataSourceString().Computed().Description("The template to use for release notes.").Build(),
				"slug":                                 util.DataSourceString().Computed().Description("A human-readable, unique identifier, used to identify a project.").Build(),
				"space_id":                             util.DataSourceString().Computed().Description("The space ID associated with this project.").Build(),
				"tenanted_deployment_participation":    util.DataSourceString().Computed().Description("The tenanted deployment mode of the project.").Build(),
				"variable_set_id":                      util.DataSourceString().Computed().Description("The ID of the variable set associated with this project.").Build(),
				"project_tags": datasourceSchema.SetAttribute{
					Computed:    true,
					Description: "A list of project tags associated with this resource.",
					ElementType: types.StringType,
				},
				"connectivity_policy":                        getDataSourceConnectivityPolicyAttribute(),
				"git_library_persistence_settings":           getDataSourceGitPersistenceSettingsAttribute("library"),
				"git_username_password_persistence_settings": getDataSourceGitPersistenceSettingsAttribute("username_password"),
				"git_anonymous_persistence_settings":         getDataSourceGitPersistenceSettingsAttribute("anonymous"),
				"git_github_app_persistence_settings":        getDataSourceGitPersistenceSettingsAttribute("github_app"),
				"jira_service_management_extension_settings": getDataSourceJSMExtensionSettingsAttribute(),
				"servicenow_extension_settings":              getDataSourceServiceNowExtensionSettingsAttribute(),
				"versioning_strategy":                        getDataSourceVersioningStrategyAttribute(),
				"release_creation_strategy":                  getDataSourceReleaseCreationStrategyAttribute(),
				"template":                                   getDataSourceTemplateAttribute(),
			},
		},
	}
}

// This is correct object that return from api for project object not a list string.
func getAutoDeployReleaseOverrides() datasourceSchema.ListNestedAttribute {
	return datasourceSchema.ListNestedAttribute{
		Computed: true,
		NestedObject: datasourceSchema.NestedAttributeObject{
			Attributes: map[string]datasourceSchema.Attribute{
				"environment_id": util.DataSourceString().Computed().Description("The environment ID for the auto deploy release override.").Build(),
				"release_id":     util.DataSourceString().Computed().Description("The release ID for the auto deploy release override.").Build(),
				"tenant_id":      util.DataSourceString().Computed().Description("The tenant ID for the auto deploy release override.").Build(),
			},
		},
	}
}

func getDataSourceConnectivityPolicyAttribute() datasourceSchema.ListNestedAttribute {
	return datasourceSchema.ListNestedAttribute{
		Computed: true,
		NestedObject: datasourceSchema.NestedAttributeObject{
			Attributes: map[string]datasourceSchema.Attribute{
				"allow_deployments_to_no_targets": util.DataSourceBool().Computed().Description("Allow deployments to be created when there are no targets.").Build(),
				"exclude_unhealthy_targets":       util.DataSourceBool().Computed().Description("Exclude unhealthy targets from deployments.").Build(),
				"skip_machine_behavior":           util.DataSourceString().Computed().Description("The behavior when a machine is skipped.").Build(),
				"target_roles":                    util.DataSourceList(types.StringType).Computed().Description("The target roles for the connectivity policy.").Build(),
			},
		},
	}
}

func getDataSourceGitPersistenceSettingsAttribute(settingType string) datasourceSchema.ListNestedAttribute {
	attributes := map[string]datasourceSchema.Attribute{
		"base_path":          util.DataSourceString().Computed().Description("The base path associated with these version control settings.").Build(),
		"default_branch":     util.DataSourceString().Computed().Description("The default branch associated with these version control settings.").Build(),
		"protected_branches": util.DataSourceSet(types.StringType).Computed().Description("A list of protected branch patterns.").Build(),
		"url":                util.DataSourceString().Computed().Description("The URL associated with these version control settings.").Build(),
	}

	switch settingType {
	case "library":
		attributes["git_credential_id"] = util.DataSourceString().Computed().Description("The ID of the Git credential.").Build()
	case "username_password":
		attributes["username"] = util.DataSourceString().Computed().Description("The username for the Git credential.").Build()
		attributes["password"] = util.DataSourceString().Computed().Sensitive().Description("The password for the Git credential.").Build()
	case "anonymous":
		// No additional attributes for anonymous
	case "github_app":
		attributes["github_connection_id"] = util.DataSourceString().Computed().Description("The ID of the GitHub App connection used for authenticating with the Git repository.").Build()
	}

	return datasourceSchema.ListNestedAttribute{
		Description: "Git-related persistence settings for a version-controlled project using " + settingType + " authentication.",
		Computed:    true,
		NestedObject: datasourceSchema.NestedAttributeObject{
			Attributes: attributes,
		},
	}
}

func getDataSourceJSMExtensionSettingsAttribute() datasourceSchema.ListNestedAttribute {
	return datasourceSchema.ListNestedAttribute{
		Description: "Extension settings for the Jira Service Management (JSM) integration.",
		Computed:    true,
		NestedObject: datasourceSchema.NestedAttributeObject{
			Attributes: map[string]datasourceSchema.Attribute{
				"connection_id":             util.DataSourceString().Computed().Description("The connection identifier for JSM.").Build(),
				"is_enabled":                util.DataSourceBool().Computed().Description("Whether the JSM extension is enabled.").Build(),
				"service_desk_project_name": util.DataSourceString().Computed().Description("The JSM service desk project name.").Build(),
			},
		},
	}
}

func getDataSourceServiceNowExtensionSettingsAttribute() datasourceSchema.ListNestedAttribute {
	return datasourceSchema.ListNestedAttribute{
		Description: "Extension settings for the ServiceNow integration.",
		Computed:    true,
		NestedObject: datasourceSchema.NestedAttributeObject{
			Attributes: map[string]datasourceSchema.Attribute{
				"connection_id":                       util.DataSourceString().Computed().Description("The connection identifier for ServiceNow.").Build(),
				"is_enabled":                          util.DataSourceBool().Computed().Description("Whether the ServiceNow extension is enabled.").Build(),
				"is_state_automatically_transitioned": util.DataSourceBool().Computed().Description("Whether state is automatically transitioned in ServiceNow.").Build(),
				"standard_change_template_name":       util.DataSourceString().Computed().Description("The name of the standard change template in ServiceNow.").Build(),
			},
		},
	}
}

func getDataSourceVersioningStrategyAttribute() datasourceSchema.ListNestedAttribute {
	return datasourceSchema.ListNestedAttribute{
		Description: "The versioning strategy for the project.",
		Computed:    true,
		NestedObject: datasourceSchema.NestedAttributeObject{
			Attributes: map[string]datasourceSchema.Attribute{
				"donor_package_step_id": util.DataSourceString().Computed().Description("The ID of the step containing the donor package.").Build(),
				"donor_package": datasourceSchema.ListNestedAttribute{
					Computed: true,
					NestedObject: datasourceSchema.NestedAttributeObject{
						Attributes: map[string]datasourceSchema.Attribute{
							"deployment_action": util.DataSourceString().Computed().Description("The deployment action for the donor package.").Build(),
							"package_reference": util.DataSourceString().Computed().Description("The package reference for the donor package.").Build(),
						},
					},
				},
				"template": util.DataSourceString().Computed().Description("The template to use for version numbers.").Build(),
			},
		},
	}
}

func getDataSourceReleaseCreationStrategyAttribute() datasourceSchema.ListNestedAttribute {
	return datasourceSchema.ListNestedAttribute{
		Description: "The release creation strategy for the project.",
		Computed:    true,
		NestedObject: datasourceSchema.NestedAttributeObject{
			Attributes: map[string]datasourceSchema.Attribute{
				"channel_id": util.DataSourceString().Computed().Description("The ID of the channel to use for release creation.").Build(),
				"release_creation_package": datasourceSchema.ListNestedAttribute{
					Description: "Details of the package used for release creation.",
					Computed:    true,
					NestedObject: datasourceSchema.NestedAttributeObject{
						Attributes: map[string]datasourceSchema.Attribute{
							"deployment_action": util.DataSourceString().Computed().Description("The deployment action for the release creation package.").Build(),
							"package_reference": util.DataSourceString().Computed().Description("The package reference for the release creation package.").Build(),
						},
					},
				},
				"release_creation_package_step_id": util.DataSourceString().Computed().Description("The ID of the step containing the package for release creation.").Build(),
			},
		},
	}
}

func getDataSourceTemplateAttribute() datasourceSchema.ListNestedAttribute {
	return datasourceSchema.ListNestedAttribute{
		Description: "Template parameters for the project.",
		Computed:    true,
		NestedObject: datasourceSchema.NestedAttributeObject{
			Attributes: map[string]datasourceSchema.Attribute{
				"id":               util.DataSourceString().Computed().Description("The ID of the template parameter.").Build(),
				"name":             util.DataSourceString().Computed().Description("The name of the variable set by the parameter.").Build(),
				"label":            util.DataSourceString().Computed().Description("The label shown beside the parameter.").Build(),
				"help_text":        util.DataSourceString().Computed().Description("The help text for the parameter.").Build(),
				"default_value":    util.DataSourceString().Computed().Description("The default value for the parameter.").Build(),
				"display_settings": util.DataSourceMap(types.StringType).Computed().Description("The display settings for the parameter.").Build(),
			},
		},
	}
}

// ProjectTemplateAttributeTypes are the attributes of the project_template of a project.
func ProjectTemplateAttributeTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"slug":                            types.StringType,
		"version_mask":                    types.StringType,
		"is_shared":                       types.BoolType,
		"managed_channels_and_lifecycles": types.BoolType,
	}
}

func getProjectTemplateResourceAttribute() resourceSchema.SingleNestedAttribute {
	return resourceSchema.SingleNestedAttribute{
		Description: "Creates the project from a Platform Hub project template. The template must have a published version that matches `version_mask` " +
			"(`octopusdeploy_platform_hub_project_template_version`) and be shared with the project's space (`octopusdeploy_platform_hub_project_template_share`). " +
			"Set the values of the template's parameters with `octopusdeploy_project_template_parameter_values`. Changing `version_mask` moves the project to another " +
			"version in place; setting this on an existing project, or changing `slug`, replaces the project, since Octopus cannot change the template of a project. " +
			"Removing it from the configuration leaves the project on its template. When the template manages channels and lifecycles, Octopus takes the project's " +
			"lifecycle from the template, so set `lifecycle_id` to the slug of the template's lifecycle (the template's `lifecycle_slug`).",
		Optional: true,
		Computed: true,
		PlanModifiers: []planmodifier.Object{
			objectplanmodifier.UseStateForUnknown(),
			objectplanmodifier.RequiresReplaceIf(projectTemplateRequiresReplace,
				"Octopus cannot change the template of an existing project.",
				"Octopus cannot change the template of an existing project."),
		},
		Attributes: map[string]resourceSchema.Attribute{
			"slug": util.ResourceString().
				Required().
				Validators(stringvalidator.LengthAtLeast(1)).
				Description("The slug of the project template.").
				Build(),
			"version_mask": util.ResourceString().
				Required().
				Validators(stringvalidator.RegexMatches(regexp.MustCompile(`^(\d+\.x|\d+\.\d+\.x|prerelease)$`), "must be like 1.x, 1.2.x or prerelease")).
				Description("The published versions the project uses: the latest `1.x`, the latest `1.2.x`, or the latest including pre-releases (`prerelease`).").
				Build(),
			"is_shared": util.ResourceBool().
				Computed().
				PlanModifiers(boolplanmodifier.UseStateForUnknown()).
				Description("Whether the template is still shared with the project's space.").
				Build(),
			"managed_channels_and_lifecycles": util.ResourceBool().
				Computed().
				PlanModifiers(boolplanmodifier.UseStateForUnknown()).
				Description("Whether the project gets its channels and lifecycles from the template.").
				Build(),
		},
	}
}

// projectTemplateRequiresReplace replaces a project when project_template is configured and the project was not created
// from that template. A project_template removed from the configuration keeps the state, so it never replaces.
func projectTemplateRequiresReplace(ctx context.Context, req planmodifier.ObjectRequest, resp *objectplanmodifier.RequiresReplaceIfFuncResponse) {
	if req.State.Raw.IsNull() || req.ConfigValue.IsNull() || req.PlanValue.IsUnknown() {
		return
	}
	if req.StateValue.IsNull() || req.StateValue.IsUnknown() {
		resp.RequiresReplace = true
		return
	}
	stateSlug, _ := req.StateValue.Attributes()["slug"].(types.String)
	planSlug, _ := req.PlanValue.Attributes()["slug"].(types.String)
	resp.RequiresReplace = !stateSlug.Equal(planSlug)
}

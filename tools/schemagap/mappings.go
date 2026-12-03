package main

import (
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/accounts"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/feeds"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/machines"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubaccounts"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/platformhubfeeds"
	"github.com/OctopusDeploy/go-octopusdeploy/v2/pkg/workerpools"
)

// mapping ties a provider resource to what the server says about the object it manages. Every resource the
// provider registers needs an entry; the report lists resources without one.
type mapping struct {
	Resource string
	// Models are swagger models whose writable properties the resource should expose (usually the create and modify
	// commands). Leave empty when the swagger document cannot describe the resource usefully, and say why.
	Models []string
	// Covers are further create models this resource handles, so they are not reported as missing resources.
	Covers []string
	// Types are the values of a type property this resource manages, as "Model.Property=Value", for objects such
	// as accounts and feeds where one API endpoint serves many provider resources.
	Types []string
	// Client are go-octopusdeploy structs for the resource. The swagger document leaves out the type-specific
	// properties of accounts, feeds, deployment targets and workers; these structs fill that in.
	Client []any
}

func (m mapping) types() []string { return m.Types }

// discriminators are the type properties whose values each need a provider resource, or an ignore entry.
var discriminators = []string{
	"AccountResource.AccountType",
	"FeedResource.FeedType",
	"EndpointResource.CommunicationStyle",
	"WorkerPoolResource.WorkerPoolType",
	"TriggerFilterResource.FilterType",
	"GitCredentialDetailsResource.Type",
}

var (
	accountModels = []string{"CreateAccountCommand", "ModifyAccountCommand"}
	feedModels    = []string{"CreateFeedCommand", "ModifyFeedCommand"}
	targetModels  = []string{"CreateDeploymentTargetCommand", "ModifyDeploymentTargetCommand"}
	workerModels  = []string{"CreateWorkerCommand", "ModifyWorkerCommand"}
	poolModels    = []string{"CreateWorkerPoolCommand", "ModifyWorkerPoolCommand"}
	triggerModels = []string{"CreateProjectTriggerCommand", "ModifyProjectTriggerCommand"}
	hubAccount    = []string{"CreatePlatformHubAccountCommand", "ModifyPlatformHubAccountCommand"}
	hubFeed       = []string{"CreatePlatformHubFeedCommand", "ModifyPlatformHubFeedCommand"}
	stepModels    = []string{"DeploymentStepResource", "DeploymentActionResource"}
)

func account(resource, accountType string, client any) mapping {
	return mapping{Resource: resource, Models: accountModels, Types: []string{"AccountResource.AccountType=" + accountType}, Client: []any{client}}
}

func feed(resource, feedType string, client any) mapping {
	return mapping{Resource: resource, Models: feedModels, Types: []string{"FeedResource.FeedType=" + feedType}, Client: []any{client}}
}

func target(resource, style string, endpoint any) mapping {
	return mapping{Resource: resource, Models: targetModels, Types: []string{"EndpointResource.CommunicationStyle=" + style}, Client: []any{machines.DeploymentTarget{}, endpoint}}
}

func worker(resource, style string, endpoint any) mapping {
	return mapping{Resource: resource, Models: workerModels, Types: []string{"EndpointResource.CommunicationStyle=" + style}, Client: []any{machines.Worker{}, endpoint}}
}

func trigger(resource string, filterTypes ...string) mapping {
	m := mapping{Resource: resource, Models: triggerModels}
	for _, t := range filterTypes {
		m.Types = append(m.Types, "TriggerFilterResource.FilterType="+t)
	}
	return m
}

var mappings = []mapping{
	// Accounts
	account("octopusdeploy_aws_account", "AmazonWebServicesAccount", accounts.AmazonWebServicesAccount{}),
	account("octopusdeploy_aws_openid_connect_account", "AmazonWebServicesOidcAccount", accounts.AwsOIDCAccount{}),
	account("octopusdeploy_azure_openid_connect", "AzureOidc", accounts.AzureOIDCAccount{}),
	account("octopusdeploy_azure_service_principal", "AzureServicePrincipal", accounts.AzureServicePrincipalAccount{}),
	account("octopusdeploy_azure_subscription_account", "AzureSubscription", accounts.AzureSubscriptionAccount{}),
	account("octopusdeploy_gcp_account", "GoogleCloudAccount", accounts.GoogleCloudPlatformAccount{}),
	account("octopusdeploy_generic_oidc_account", "GenericOidcAccount", accounts.GenericOIDCAccount{}),
	account("octopusdeploy_ssh_key_account", "SshKeyPair", accounts.SSHKeyAccount{}),
	account("octopusdeploy_token_account", "Token", accounts.TokenAccount{}),
	account("octopusdeploy_username_password_account", "UsernamePassword", accounts.UsernamePasswordAccount{}),

	// Platform Hub accounts: the swagger document has no type property for these, so only the client structs say
	// what each type holds.
	{Resource: "octopusdeploy_platform_hub_aws_account", Models: hubAccount, Client: []any{platformhubaccounts.PlatformHubAwsAccount{}}},
	{Resource: "octopusdeploy_platform_hub_aws_openid_connect_account", Models: hubAccount, Client: []any{platformhubaccounts.PlatformHubAwsOIDCAccount{}}},
	{Resource: "octopusdeploy_platform_hub_azure_oidc_account", Models: hubAccount, Client: []any{platformhubaccounts.PlatformHubAzureOidcAccount{}}},
	{Resource: "octopusdeploy_platform_hub_azure_service_principal_account", Models: hubAccount, Client: []any{platformhubaccounts.PlatformHubAzureServicePrincipalAccount{}}},
	{Resource: "octopusdeploy_platform_hub_gcp_account", Models: hubAccount, Client: []any{platformhubaccounts.PlatformHubGcpAccount{}}},
	{Resource: "octopusdeploy_platform_hub_generic_oidc_account", Models: hubAccount, Client: []any{platformhubaccounts.PlatformHubGenericOidcAccount{}}},
	{Resource: "octopusdeploy_platform_hub_username_password_account", Models: hubAccount, Client: []any{platformhubaccounts.PlatformHubUsernamePasswordAccount{}}},
	{Resource: "octopusdeploy_platform_hub_git_credential", Models: []string{"CreatePlatformHubGitCredentialCommand", "ModifyPlatformHubGitCredentialCommand"}, Covers: []string{"CreatePlatformHubGitCredentialCommandV2"}},
	{Resource: "octopusdeploy_platform_hub_version_control_anonymous_settings", Models: []string{"ModifyPlatformHubVersionControlSettingsCommand"}},
	{Resource: "octopusdeploy_platform_hub_version_control_username_password_settings", Models: []string{"ModifyPlatformHubVersionControlSettingsCommand"}},
	{Resource: "octopusdeploy_platform_hub_certificate", Models: []string{"CreatePlatformHubCertificateCommand", "ModifyPlatformHubCertificateCommand"}},
	{Resource: "octopusdeploy_platform_hub_policy", Models: []string{"CreateCompliancePolicyCommand", "ModifyCompliancePolicyCommand"}},
	{Resource: "octopusdeploy_platform_hub_policy_version", Models: []string{"PublishCompliancePolicyCommand", "ModifyCompliancePolicyVersionActivationStatusCommand"}},
	{Resource: "octopusdeploy_platform_hub_process_template", Models: []string{"CreateProcessTemplateCommand", "ModifyProcessTemplateCommand"}},
	{Resource: "octopusdeploy_platform_hub_process_template_version", Models: []string{"CreateProcessTemplateVersionCommand"}},
	{Resource: "octopusdeploy_platform_hub_process_template_share", Models: []string{"ShareProcessTemplateCommand"}},
	// The server marks every project template route except sharing as experimental and leaves them out of the swagger
	// document, so only the share command can be compared.
	{Resource: "octopusdeploy_platform_hub_project_template"},
	{Resource: "octopusdeploy_platform_hub_project_template_process"},
	{Resource: "octopusdeploy_platform_hub_project_template_parameters"},
	{Resource: "octopusdeploy_platform_hub_project_template_variables"},
	{Resource: "octopusdeploy_platform_hub_project_template_sensitive_variables"},
	{Resource: "octopusdeploy_platform_hub_project_template_version"},
	{Resource: "octopusdeploy_platform_hub_project_template_share", Models: []string{"ShareProjectTemplateCommand"}},
	{Resource: "octopusdeploy_platform_hub_project_template_channel"},
	{Resource: "octopusdeploy_platform_hub_project_template_lifecycle"},
	{Resource: "octopusdeploy_project_template_parameter_values"},

	// Platform Hub feeds: the swagger document has one feed model without the type-specific properties, so the client
	// structs say what each type holds.
	{Resource: "octopusdeploy_platform_hub_artifactory_generic_feed", Models: hubFeed, Client: []any{platformhubfeeds.PlatformHubArtifactoryGenericFeed{}}},
	{Resource: "octopusdeploy_platform_hub_aws_elastic_container_registry_feed", Models: hubFeed, Client: []any{platformhubfeeds.PlatformHubAwsElasticContainerRegistryFeed{}}},
	{Resource: "octopusdeploy_platform_hub_azure_container_registry_feed", Models: hubFeed, Client: []any{platformhubfeeds.PlatformHubAzureContainerRegistryFeed{}}},
	{Resource: "octopusdeploy_platform_hub_docker_container_registry_feed", Models: hubFeed, Client: []any{platformhubfeeds.PlatformHubDockerFeed{}}},
	{Resource: "octopusdeploy_platform_hub_gcs_storage_feed", Models: hubFeed, Client: []any{platformhubfeeds.PlatformHubGcsStorageFeed{}}},
	{Resource: "octopusdeploy_platform_hub_github_repository_feed", Models: hubFeed, Client: []any{platformhubfeeds.PlatformHubGitHubFeed{}}},
	{Resource: "octopusdeploy_platform_hub_google_container_registry_feed", Models: hubFeed, Client: []any{platformhubfeeds.PlatformHubGoogleContainerRegistryFeed{}}},
	{Resource: "octopusdeploy_platform_hub_helm_feed", Models: hubFeed, Client: []any{platformhubfeeds.PlatformHubHelmFeed{}}},
	{Resource: "octopusdeploy_platform_hub_maven_feed", Models: hubFeed, Client: []any{platformhubfeeds.PlatformHubMavenFeed{}}},
	{Resource: "octopusdeploy_platform_hub_npm_feed", Models: hubFeed, Client: []any{platformhubfeeds.PlatformHubNpmFeed{}}},
	{Resource: "octopusdeploy_platform_hub_nuget_feed", Models: hubFeed, Client: []any{platformhubfeeds.PlatformHubNuGetFeed{}}},
	{Resource: "octopusdeploy_platform_hub_oci_registry_feed", Models: hubFeed, Client: []any{platformhubfeeds.PlatformHubOciRegistryFeed{}}},
	{Resource: "octopusdeploy_platform_hub_pypi_feed", Models: hubFeed, Client: []any{platformhubfeeds.PlatformHubPyPiFeed{}}},
	{Resource: "octopusdeploy_platform_hub_s3_feed", Models: hubFeed, Client: []any{platformhubfeeds.PlatformHubS3Feed{}}},

	// Feeds
	feed("octopusdeploy_artifactory_generic_feed", "ArtifactoryGeneric", feeds.ArtifactoryGenericFeed{}),
	feed("octopusdeploy_aws_elastic_container_registry", "AwsElasticContainerRegistry", feeds.AwsElasticContainerRegistry{}),
	feed("octopusdeploy_azure_container_registry", "AzureContainerRegistry", feeds.AzureContainerRegistry{}),
	feed("octopusdeploy_docker_container_registry", "Docker", feeds.DockerContainerRegistry{}),
	feed("octopusdeploy_gcs_storage_feed", "GcsStorage", feeds.GcsStorageFeed{}),
	feed("octopusdeploy_github_repository_feed", "GitHub", feeds.GitHubRepositoryFeed{}),
	feed("octopusdeploy_google_container_registry", "GoogleContainerRegistry", feeds.GoogleContainerRegistry{}),
	feed("octopusdeploy_helm_feed", "Helm", feeds.HelmFeed{}),
	feed("octopusdeploy_maven_feed", "Maven", feeds.MavenFeed{}),
	feed("octopusdeploy_npm_feed", "Npm", feeds.NpmFeed{}),
	feed("octopusdeploy_nuget_feed", "NuGet", feeds.NuGetFeed{}),
	feed("octopusdeploy_oci_registry_feed", "OciRegistry", feeds.OCIRegistryFeed{}),
	feed("octopusdeploy_pypi_feed", "PyPi", feeds.PyPiFeed{}),
	feed("octopusdeploy_s3_feed", "S3", feeds.S3Feed{}),

	// Deployment targets
	target("octopusdeploy_aws_ecs_cluster_deployment_target", "AwsEcsCluster", machines.AwsEcsClusterEndpoint{}),
	target("octopusdeploy_azure_cloud_service_deployment_target", "AzureCloudService", machines.AzureCloudServiceEndpoint{}),
	target("octopusdeploy_azure_service_fabric_cluster_deployment_target", "AzureServiceFabricCluster", machines.AzureServiceFabricEndpoint{}),
	target("octopusdeploy_azure_web_app_deployment_target", "AzureWebApp", machines.AzureWebAppEndpoint{}),
	target("octopusdeploy_cloud_region_deployment_target", "None", machines.CloudRegionEndpoint{}),
	target("octopusdeploy_kubernetes_agent_deployment_target", "KubernetesTentacle", machines.KubernetesTentacleEndpoint{}),
	target("octopusdeploy_kubernetes_cluster_deployment_target", "Kubernetes", machines.KubernetesEndpoint{}),
	target("octopusdeploy_listening_tentacle_deployment_target", "TentaclePassive", machines.ListeningTentacleEndpoint{}),
	target("octopusdeploy_offline_package_drop_deployment_target", "OfflineDrop", machines.OfflinePackageDropEndpoint{}),
	target("octopusdeploy_polling_tentacle_deployment_target", "TentacleActive", machines.PollingTentacleEndpoint{}),
	target("octopusdeploy_ssh_connection_deployment_target", "Ssh", machines.SSHEndpoint{}),

	// Workers and worker pools
	worker("octopusdeploy_kubernetes_agent_worker", "KubernetesTentacle", machines.KubernetesTentacleEndpoint{}),
	worker("octopusdeploy_listening_tentacle_worker", "TentaclePassive", machines.ListeningTentacleEndpoint{}),
	worker("octopusdeploy_polling_tentacle_worker", "TentacleActive", machines.PollingTentacleEndpoint{}),
	worker("octopusdeploy_ssh_connection_worker", "Ssh", machines.SSHEndpoint{}),
	{Resource: "octopusdeploy_static_worker_pool", Models: poolModels, Types: []string{"WorkerPoolResource.WorkerPoolType=StaticWorkerPool"}, Client: []any{workerpools.StaticWorkerPool{}}},
	{Resource: "octopusdeploy_dynamic_worker_pool", Models: poolModels, Types: []string{"WorkerPoolResource.WorkerPoolType=DynamicWorkerPool"}, Client: []any{workerpools.DynamicWorkerPool{}}},

	// Project triggers
	trigger("octopusdeploy_built_in_trigger", "ArcFeedFilter"),
	trigger("octopusdeploy_external_feed_create_release_trigger", "FeedFilter"),
	trigger("octopusdeploy_git_trigger", "GitFilter"),
	trigger("octopusdeploy_project_deployment_target_trigger", "MachineFilter"),
	trigger("octopusdeploy_project_scheduled_trigger", "DailySchedule", "DaysPerWeekSchedule", "DaysPerMonthSchedule", "CronExpressionSchedule", "OnceDailySchedule", "ContinuousDailySchedule"),
	trigger("octopusdeploy_webhook_trigger", "WebhookFilter"),

	// Projects and processes
	{Resource: "octopusdeploy_project", Models: []string{"CreateProjectCommand", "ModifyProjectCommand"}},
	{Resource: "octopusdeploy_project_group", Models: []string{"CreateProjectGroupCommand", "ModifyProjectGroupCommand"}},
	{Resource: "octopusdeploy_channel", Models: []string{"CreateChannelCommand", "ModifyChannelCommand"}},
	{Resource: "octopusdeploy_runbook", Models: []string{"CreateOrCloneRunbookInDatabaseCommand", "ModifyRunbookInDatabaseCommand"}, Covers: []string{"CreateRunbookInDatabaseCommandV2", "CreateRunbookInGitCommandV2"}},
	{Resource: "octopusdeploy_project_versioning_strategy", Models: []string{"VersioningStrategyResource"}},
	{Resource: "octopusdeploy_project_auto_create_release", Models: []string{"ReleaseCreationStrategyResource"}},
	{Resource: "octopusdeploy_process", Models: []string{"DeploymentProcessResource"}},
	{Resource: "octopusdeploy_process_step", Models: stepModels},
	{Resource: "octopusdeploy_process_templated_step", Models: stepModels},
	{Resource: "octopusdeploy_process_child_step", Models: []string{"DeploymentActionResource"}},
	{Resource: "octopusdeploy_process_templated_child_step", Models: []string{"DeploymentActionResource"}},
	// Ordering resources only hold the order of steps, which the swagger models do not describe separately.
	{Resource: "octopusdeploy_process_steps_order"},
	{Resource: "octopusdeploy_process_child_steps_order"},
	{Resource: "octopusdeploy_step_template", Models: []string{"CreateActionTemplateCommand", "ModifyActionTemplateCommand"}},
	// Installs a template from the community library; the server copies it, so there is nothing to configure.
	{Resource: "octopusdeploy_community_step_template"},

	// Variables
	{Resource: "octopusdeploy_variable", Models: []string{"VariableResource"}},
	{Resource: "octopusdeploy_library_variable_set", Models: []string{"CreateLibraryVariableSetsCommand", "ModifyLibraryVariableSetCommand"}},
	// A library variable set with ContentType ScriptModule; its script is stored as variables.
	{Resource: "octopusdeploy_script_module"},
	// Tenant variables are values keyed by template; the swagger models only describe the bulk update payloads.
	{Resource: "octopusdeploy_tenant_common_variable"},
	{Resource: "octopusdeploy_tenant_project_variable"},

	// Environments, lifecycles and freezes
	{Resource: "octopusdeploy_environment", Models: []string{"CreateEnvironmentCommand", "ModifyEnvironmentCommand"}},
	{Resource: "octopusdeploy_parent_environment", Models: []string{"CreateParentEnvironmentCommand", "ModifyParentEnvironmentCommand"}},
	{Resource: "octopusdeploy_lifecycle", Models: []string{"CreateLifecycleCommand", "ModifyLifecycleCommand"}},
	{Resource: "octopusdeploy_deployment_freeze", Models: []string{"CreateDeploymentFreezeCommand", "ModifyDeploymentFreezeCommand"}},
	// Scope entries of a deployment freeze, managed through the freeze's project and tenant scope lists.
	{Resource: "octopusdeploy_deployment_freeze_project"},
	{Resource: "octopusdeploy_deployment_freeze_tenant"},
	// A deployment freeze owned by a project; same API as octopusdeploy_deployment_freeze, which reports its gaps.
	{Resource: "octopusdeploy_project_deployment_freeze"},

	// Spaces, teams and users
	{Resource: "octopusdeploy_space", Models: []string{"CreateSpaceCommandV1", "ModifySpaceCommandV1"}},
	{Resource: "octopusdeploy_team", Models: []string{"CreateTeamCommand", "ModifyTeamCommand"}},
	{Resource: "octopusdeploy_user", Models: []string{"CreateUserCommand", "ModifyUserCommand"}},
	{Resource: "octopusdeploy_user_role", Models: []string{"CreateUserRoleCommand", "ModifyUserRoleCommand"}},
	{Resource: "octopusdeploy_scoped_user_role", Models: []string{"CreateScopedUserRoleCommand", "ModifyScopedUserRoleCommand"}},
	{Resource: "octopusdeploy_service_account_oidc_identity", Models: []string{"CreateServiceAccountOidcIdentityCommandV1", "ModifyServiceAccountOidcIdentityCommandV1"}},
	{Resource: "octopusdeploy_subscription", Models: []string{"CreateSubscriptionCommand", "ModifySubscriptionCommand"}},

	// Tenants and tags
	{Resource: "octopusdeploy_tenant", Models: []string{"CreateTenantCommand", "ModifyTenantCommand"}},
	// Connects a tenant to a project and environments, stored in the tenant's ProjectEnvironments.
	{Resource: "octopusdeploy_tenant_project"},
	{Resource: "octopusdeploy_tag_set", Models: []string{"CreateTagSetCommand", "ModifyTagSetCommand"}},
	{Resource: "octopusdeploy_tag", Models: []string{"TagResource"}},

	// Infrastructure and other configuration
	{Resource: "octopusdeploy_certificate", Models: []string{"CreateCertificateCommand", "ModifyCertificateCommand"}},
	{Resource: "octopusdeploy_git_credential", Models: []string{"CreateGitCredentialCommand", "ModifyGitCredentialCommand"}, Covers: []string{"CreateGitCredentialCommandV2"}, Types: []string{"GitCredentialDetailsResource.Type=UsernamePassword"}},
	{Resource: "octopusdeploy_machine_policy", Models: []string{"CreateMachinePolicyCommand", "ModifyMachinePolicyCommand"}},
	{Resource: "octopusdeploy_machine_proxy", Models: []string{"CreateProxyCommand", "ModifyProxyCommand"}},
	{Resource: "octopusdeploy_kubernetes_monitor", Models: []string{"RegisterKubernetesMonitorCommand"}},
	{Resource: "octopusdeploy_built_in_rate_limiting_policy", Models: []string{"ModifyRateLimitingPolicyCommand"}},
	{Resource: "octopusdeploy_space_default_lifecycle_release_retention_policy", Models: []string{"SpaceDefaultRetentionPolicyResource"}},
	{Resource: "octopusdeploy_space_default_lifecycle_tentacle_retention_policy", Models: []string{"SpaceDefaultRetentionPolicyResource"}},
	{Resource: "octopusdeploy_space_default_runbook_retention_policy", Models: []string{"SpaceDefaultRetentionPolicyResource"}},
	// Generated locally for a polling Tentacle and a Tentacle's certificate; there is no server object.
	{Resource: "octopusdeploy_polling_subscription_id"},
	{Resource: "octopusdeploy_tentacle_certificate"},
}

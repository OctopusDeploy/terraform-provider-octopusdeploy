# Platform Hub end-to-end check

A local, re-runnable check that the Platform Hub resources work together the way a customer would wire them: version
control, accounts, feeds, a certificate, a policy, a process template and a project template, and projects that use
the templates and deploy. It is not a CI test.

## Run it

```bash
LICENSE=<base64 Octopus licence> scripts/e2e/platform-hub/run.sh
```

Needs Docker, Go, Terraform 1.5 or later, curl, jq and openssl. A full run takes about 3 minutes once the server image
is pulled. On a busy machine the first start of the Octopus Server alone can take 10 minutes.

`run.sh` starts its own Docker Compose project (`tfp-e2e`: Octopus on port 18090, Gitea on 13090) from
`scripts/testacc/docker-compose.yml` plus `docker-compose.override.yml` in this folder, which turns on these feature
toggles:

- `project-template-lifecycles`
- `project-templates-managed-lifecycles-and-channels`
- `retiring-templates-and-policies`
- `flexible-project-templates` (process slots)

It never touches the shared acceptance test project. It checks the toggles through
`/api/configuration/feature-toggles`, turns the built-in worker on (the image's `container-bootstrap` turns it off), then
builds the provider from this repository into `.work/bin` and points Terraform at it with a CLI configuration that has
`dev_overrides` for `octopusdeploy/octopusdeploy`.

| Option | What it does |
| --- | --- |
| `--keep-stack` | Leave the containers running at the end. |
| `--skip-destroy` | Stop after stage 4 and keep the state and the containers. |
| `--destroy-only` | Run only stage 5 on the state of an earlier `--skip-destroy` run. |
| `--down` | `docker compose down -v` and delete `.work`. |

| Variable | Default |
| --- | --- |
| `OCTOTESTVERSION` | `latest` (the newest server has the current retiring and delete behaviour) |
| `OCTOTESTIMAGEURL` | `docker.packages.octopushq.com/octopusdeploy/octopusdeploy` |
| `E2E_OCTOPUS_PORT`, `E2E_GITEA_PORT` | `18090`, `13090` |
| `E2E_COMPOSE_PROJECT` | `tfp-e2e` |

The stack is taken down at the end of a passing run. When a stage fails, `run.sh` stops and leaves the stack and
`.work` (state, task logs, plan output) in place so you can look; finish with `--destroy-only` and then `--down`.

## Stages

1. `terraform apply` of the configuration in this folder.
2. A second `terraform plan -detailed-exitcode` shows no changes.
3. Through the API: creates a release of each project and deploys it to Development (the templated project untenanted
   and to its tenant), waits for success on the server's built-in worker, checks the task logs for the lines each
   template step prints (parameter values, the template variable scoped to an Environments parameter, sensitive
   values by length, the Platform Hub account's username and certificate's thumbprint), and checks Octopus recorded a
   `CompliancePolicyEvaluatedNonCompliantWarned` event for each deployment.
4. Changes a project variable and the template descriptions through Terraform, then checks the plan is empty and
   the new values reached Octopus.
5. `terraform destroy` in the order Terraform chooses, then checks through the API and Gitea that the space, the
   Platform Hub accounts, feeds, certificate and Git credential, the templates, their published versions and the
   policy are gone, and that no files for them are left on the branch.

## What the configuration covers

| File | Resources |
| --- | --- |
| `space.tf` | A space with environments, a lifecycle, project groups, a username/password account, a NuGet feed and a machine policy |
| `platform_hub.tf` | Version control pointed at the stack's Gitea, a Git credential, a username/password and an AWS account, a Docker and a NuGet feed, a certificate (a self-signed PFX `run.sh` makes) |
| `policies.tf` | A `warn` policy scoped to the space and an active version |
| `process_template.tf` | A process template with worker pool, text, sensitive, account and certificate parameters and two script steps, a published version, shared with the space |
| `project_template.tf` | A project template that manages channels and lifecycles: parameters, a process with a step and a slot, variables, sensitive variables, a lifecycle and a channel, a published version, shared with the space |
| `projects.tf` | A project created from the project template with parameter values and a connected tenant; an ordinary project whose process uses the process template and has a script step, with project variables and a disabled scheduled trigger |

### Process template usages

A project uses a process template through a step with action type `Octopus.ProcessTemplate`, which
`octopusdeploy_process_step` can express. Its `execution_properties` name the template
(`Octopus.Action.ProcessTemplate.Reference.Slug`), the versions it may use
(`Octopus.Action.ProcessTemplate.Reference.VersionMask`, such as `1.X`) and the value of each template parameter, keyed
by parameter name. `execution_properties` cannot hold a sensitive value, so a sensitive parameter is bound to a
sensitive project variable (`"#{ProjectSecret}"`); package parameters are not covered.

## Not covered

- Steps a project puts in the project template's slot. Octopus only has an internal (BFF) API for that, and the
  provider has no resource for it, so the templated project deploys with the slot empty.
- Package parameters of process templates (see above), and the Platform Hub feeds and Git credential are created but
  no step uses them.
- Projects that keep their settings in Git.

## What Octopus keeps after destroy

- The commits in the Platform Hub repository's history. Destroy deletes the files from the branch in new commits.
- The Platform Hub version control settings. Octopus has no API to clear them, so destroying the resource only removes
  it from state.

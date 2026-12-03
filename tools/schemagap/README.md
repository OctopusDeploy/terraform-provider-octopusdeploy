# Provider gap report

`schemagap` compares the provider with an Octopus Server and reports what the server supports that the provider
does not:

- **Missing resources**: objects the server can create (a `Create…Command` in its API) and types of accounts, feeds,
  targets, worker pools, triggers and Git credentials that no provider resource manages.
- **Missing properties**: settable properties of the object a provider resource manages that the resource does not
  expose.

The `Provider gap report` workflow runs it weekly against the newest server image and uploads `schema-gaps.md` and
`schema-gaps.json` as artifacts. The Markdown report explains how to work through it with Claude.

## Sources

- The server's API description, `/api/swagger.json`, for resources and the properties of simple resources.
- go-octopusdeploy structs, for the type-specific properties of accounts, feeds, deployment targets and workers,
  which the API description leaves out. A gap found only in the server needs a go-octopusdeploy change first; the
  report says when the client struct lacks a property.
- The provider's own schemas, read in process.

## Files

- `mappings.go`: which server models, types and client structs each provider resource manages. Every resource the
  provider registers needs an entry; the report lists those without one, and entries pointing at models the server
  no longer has.
- `schema-gaps.yaml`: what the provider deliberately does not support, each with a reason, and property names that
  differ between the API and the provider. Entries that match nothing are reported as stale.

## Running it locally

```bash
make testacc-up    # local Octopus Server, needs LICENSE
make schema-gaps   # writes schema-gaps.md and schema-gaps.json
```

Or against any server: `OCTOPUS_APIKEY=API-… go run ./tools/schemagap -swagger https://…/api/swagger.json`.

## Limits

- Properties are compared by name at the top level of each server model. A provider attribute anywhere in the
  resource's schema counts, since the provider flattens or nests API objects.
- Nested objects (such as a lifecycle's phases) are not compared field by field.
- Data sources are not checked.

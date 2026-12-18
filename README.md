# OpenAPI Provider Spec Generator

> _[Terraform Provider Code Generation](https://developer.hashicorp.com/terraform/plugin/code-generation) is currently in tech preview. If you have general questions or feedback about provider code generation, please create a new topic in the [Plugin Development Community Forum](https://discuss.hashicorp.com/c/terraform-providers/tf-plugin-sdk)._

## Overview

The OpenAPI Provider Spec Generator is a CLI tool that transforms an [OpenAPI 3.x](https://www.openapis.org/) Specification (OAS) into a [Provider Code Specification](https://developer.hashicorp.com/terraform/plugin/code-generation/specification). 

A Provider Code Specification can be used to generate [Terraform Provider](https://developer.hashicorp.com/terraform/plugin) code, for example, with the [Plugin Framework Code Generator](https://developer.hashicorp.com/terraform/plugin/code-generation/framework-generator).

## Documentation

Full usage info, examples, and config file documentation live on the HashiCorp developer site: https://developer.hashicorp.com/terraform/plugin/code-generation/openapi-generator

For more in-depth details about the design and internals of the OpenAPI Provider Spec Generator, see [`DESIGN.md`](./DESIGN.md).

## Usage

### Installation

To install this fork from your checkout, run the following command.

```shell-session
go install ./cmd/tfplugingen-openapi
```

### Generate

The primary `generate` command requires a [generator config](https://developer.hashicorp.com/terraform/plugin/code-generation/openapi-generator#generator-config) and an OpenAPI 3.x specification:

```shell-session
tfplugingen-openapi generate \
  --config <path/to/generator_config.yml> \
  --output <output/for/provider_code_spec.json> \
  <path/to/openapi_spec.json>
```

### Write-only resource arguments

The generator automatically maps `writeOnly: true` in create and update request
properties to `write_only: true` in the [DoiT codegen spec](https://github.com/doitintl/terraform-plugin-codegen-spec/tree/fefd1b8f3f2550ba6cf05d1d3be6d75553486c11/spec/v0.2).
It emits IR version `0.2` for these documents and keeps `0.1` for all others.
Both generators should pin the same spec commit from [go.mod](go.mod).
Use a framework generator that supports [write-only resource attributes](https://github.com/doitintl/terraform-plugin-codegen-framework/issues/22).

A property required on create stays required. Other write-only arguments,
including update-only inputs, are optional. Defaults are ignored. The
`format: password` annotation independently controls sensitivity.

Each outermost write-only argument gets one ordinary integer sibling named
`<argument>_version` with the same requiredness and a minimum of 1. For
example, the [connection fixture](internal/cmd/testdata/writeonly) produces
the following pair of arguments.

```hcl
credentials = {
  api_key = { key = var.api_key }
}
credentials_version = 1
```

Terraform stores the version in state. To rotate the credentials, supply the
new value and increment the version. Changing only the secret produces no
diff. Provider CRUD must read the secret from `req.Config`, send the value on
create and when the version changes, and keep the version out of API requests.
See [HashiCorp’s write-only argument guidance](https://developer.hashicorp.com/terraform/plugin/framework/resources/write-only-arguments#best-practices).

All children of a write-only nested attribute must be explicitly write-only.
Sets and computed parents cannot contain write-only attributes. Mark the
collection itself when its element values are write-only. Invalid placements
and version name collisions stop generation before the output file is opened.

### Examples

Example generator configs, OpenAPI specifications, and Provider Code Specification output can be found in the [`./internal/cmd/testdata/`](./internal/cmd/testdata/) folder. Here is an example running `petstore3`, built from source:

```shell-session
go run ./cmd/tfplugingen-openapi generate \
	--config ./internal/cmd/testdata/petstore3/generator_config.yml \
	--output ./internal/cmd/testdata/petstore3/provider_code_spec.json \
	./internal/cmd/testdata/petstore3/openapi_spec.json
```

## License

Refer to [Mozilla Public License v2.0](./LICENSE).

## Experimental Status

By using the software in this repository (the "Software"), you acknowledge that: (1) the Software is still in development, may change, and has not been released as a commercial product by HashiCorp and is not currently supported in any way by HashiCorp; (2) the Software is provided on an "as-is" basis, and may include bugs, errors, or other issues; (3) the Software is NOT INTENDED FOR PRODUCTION USE, use of the Software may result in unexpected results, loss of data, or other unexpected results, and HashiCorp disclaims any and all liability resulting from use of the Software; and (4) HashiCorp reserves all rights to make all decisions about the features, functionality and commercial release (or non-release) of the Software, at any time and without any obligation or liability whatsoever.

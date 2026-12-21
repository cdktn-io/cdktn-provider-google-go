# CDKTN Go bindings for hashicorp/google provider version 8.12.0

This repo builds and publishes the [Terraform google provider](https://registry.terraform.io/providers/hashicorp/google/8.12.0/docs) bindings for [CDK Terrain](https://cdktn.io).

## Go Package

The go package is generated into the [`github.com/cdktn-io/cdktn-provider-google-go`](https://github.com/cdktn-io/cdktn-provider-google-go) package.

`go get github.com/cdktn-io/cdktn-provider-google-go/google/<version>`

Where `<version>` is the version of the prebuilt provider you would like to use e.g. `v11`. The full module name can be found
within the [go.mod](https://github.com/cdktn-io/cdktn-provider-google-go/blob/main/google/go.mod#L1) file.

That module holds the provider itself. Resources and data sources are published as one module per group, each in its own top-level directory of the [Go repository](https://github.com/cdktn-io/cdktn-provider-google-go):

`go get github.com/cdktn-io/cdktn-provider-google-go/<group>/<version>`

and imported as `github.com/cdktn-io/cdktn-provider-google-go/<group>/<version>/<resource>`.

Keep the provider module and every group module you use on the same version. They share the provider's JavaScript assembly, which ships in the provider module, so a group module from another release may not match it at runtime.

## Docs

Find auto-generated docs for this provider [here](https://github.com/cdktn-io/cdktn-provider-google/blob/main/docs/API.go.md).


## Versioning

This project is explicitly not tracking the Terraform google provider version 1:1. In fact, it always tracks `latest` of `~> 8.0` with every release. If there are scenarios where you explicitly have to pin your provider version, you can do so by [generating the provider constructs manually](https://cdktn.io/docs/concepts/providers#import-providers).

These are the upstream dependencies:

* [CDK Terrain](https://cdktn.io) - Last official release
* [Terraform google provider](https://registry.terraform.io/providers/hashicorp/google/8.12.0)
* [Terraform Engine](https://terraform.io)

If there are breaking changes (backward incompatible) in any of the above, the major version of this project will be bumped.

## Features / Issues / Bugs

Please report bugs and issues to the [CDK Terrain](https://cdktn.io) project:

* [Create bug report](https://github.com/open-constructs/cdk-terrain/issues)
* [Create feature request](https://github.com/open-constructs/cdk-terrain/issues)

## Contributing

### Projen

This is mostly based on [Projen](https://projen.io), which takes care of generating the entire repository.

### cdktn-provider-project based on Projen

There's a custom [project builder](https://github.com/cdktn-io/cdktn-provider-project) which encapsulate the common settings for all `cdktn` prebuilt providers.


### Repository Management

The repository is managed by [CDKTN Repository Manager](https://github.com/cdktn-io/cdktn-repository-manager/).

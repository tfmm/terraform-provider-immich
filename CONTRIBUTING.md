# Contributing to Terraform Provider Immich

We love your contributions! Here's a quick guide on how to help out.

## Development Requirements

- [Go](https://golang.org/doc/install) >= 1.21
- [OpenTofu](https://opentofu.org/docs/intro/install/) >= 1.6 or [Terraform](https://www.terraform.io/downloads.html) >= 1.0

## Building

```shell
go build .
```

## Running Tests

To run the full suite of acceptance tests, you will need a running Immich instance.

```shell
# Set environment variables for the test instance
export IMMICH_ENDPOINT=http://localhost:2283/api
export IMMICH_API_KEY=your-admin-api-key

# Run acceptance tests (using go test)
TF_ACC=1 go test ./... -v
```

## Documentation

Documentation is generated using [tfplugindocs](https://github.com/hashicorp/terraform-plugin-docs).

```shell
go generate ./...
```

## Releasing

Releases are cut from GitHub by the repository owner only:

1. Make sure the changes are merged to `main` and CI is green.
2. Go to **Actions → Release → Run workflow**, choose `main`, and enter the version (for example `v0.3.0`, or `v0.3.0-rc.1` for a pre-release).
3. Leave **Dry run** ticked first. It runs the tests and a GoReleaser snapshot build without tagging, signing or publishing.
4. Run it again with **Dry run** unticked. The workflow validates the version, runs the tests, creates and pushes the tag, then builds, GPG-signs and publishes the GitHub release. The Terraform and OpenTofu registries pick the release up from there.

The workflow refuses to run for anyone other than the repository owner, from any branch other than `main`, or for a tag that already exists at a different commit. If the publish step fails after the tag was pushed, use **Re-run failed jobs**; the tag step is skipped when the tag already points at the same commit.

One-time setup: the `GPG_PRIVATE_KEY` and `GPG_PASSPHRASE` secrets must exist. For an extra gate, create a `release` environment (Settings → Environments), add yourself as a required reviewer, and move those two secrets into it.

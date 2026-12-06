# AGENTS.md

This file guides coding agents and contributors working in this repository.

## Project

Terraform and OpenTofu provider for Poweradmin, built on the Terraform Plugin Framework (not the legacy SDK). Go code lives in `internal/provider/`, the entrypoint is `main.go`, generated docs are in `docs/`, and examples are in `examples/`. See `DEVELOPMENT.md` and `CONTRIBUTING.md` for more.

## Commands

```bash
make build       # build the provider
make install     # install the provider locally for testing
make fmt         # gofmt -s
make lint        # golangci-lint
make test        # unit tests
make testacc     # acceptance tests (needs API credentials)
make generate    # copyright headers, terraform fmt on examples, docs via tfplugindocs (needs the terraform binary)

# Regenerate provider docs without the terraform binary:
cd tools && go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs generate --provider-dir .. -provider-name poweradmin
```

Acceptance tests need `TF_ACC=1`, `POWERADMIN_API_URL`, and either `POWERADMIN_API_KEY` or `POWERADMIN_USERNAME` plus `POWERADMIN_PASSWORD`. CI runs `make generate` (the docs and headers must be up to date) and the test suite under Terraform 1.5 and later and OpenTofu; the `TestAcc*` tests skip there because no Poweradmin instance is configured.

## Conventions

- Every Go file starts with this header (`make generate` adds missing ones):

    ```go
    // Copyright Poweradmin Development Team 2025, 2026
    // SPDX-License-Identifier: MPL-2.0
    ```

- Only the Poweradmin v2 API is supported. The current provider needs Poweradmin 4.3.0+; see the README compatibility table for per-feature floors.
- Unit tests use an `httptest.Server` mock through the `newTestClient()` helper. Acceptance tests use `testAccPreCheck(t)` and `testAccProtoV6ProviderFactories`, and their functions are named `TestAcc*`.
- Resources follow `user_resource.go`: a struct with `client *Client` and the methods Metadata, Schema, Configure, Create, Read, Update, Delete, ImportState. Log with `tflog.Debug` and use `IsNotFoundError(err)` to detect a 404 in Read.
- Association resources use composite IDs in `group_id/user_id` form, parsed with `parseImportIDPair`. The exception is `poweradmin_record`, which imports with `parseRecordImportID` because the record part is a verbatim string (PowerDNS API backend IDs are encoded and may contain `/`).
- Record IDs are strings (`RecordID` in `models.go`). They decode from JSON numbers (SQL backends) or strings (PowerDNS API backend). Always `url.PathEscape` them in URL paths and never model them as int.
- Client hardening, do not regress: redirects are never followed (`ErrUseLastResponse`; a followed 3xx silently no-ops writes and leaks credential headers) and response reads are capped at 1 MiB.
- Trailing-dot normalization (`normalizeRecordContent` / `recordContentEqual` in `normalize.go`) applies to `poweradmin_record` and `poweradmin_rrset`, because real records round-trip through the PowerDNS backend, which can strip terminating dots in CNAME/MX/NS/PTR/SRV targets. Do not add it to `poweradmin_zone_template_record`: Poweradmin stores template content in its own `zone_templ_records` table and only auto-quotes TXT, with no dot stripping.
- Update `README.md` (including its compatibility table) when adding resources or data sources, changing provider configuration, or changing requirements.
- Code comments: 2-3 lines at most.

## Releases and versioning

Releases are automated with release-please. Merged conventional commits produce a Release PR with the version bump and `CHANGELOG.md`; merging it creates the `v*` tag and GoReleaser publishes signed artifacts. Do not edit the version or `CHANGELOG.md` by hand. A schema-visible breaking change needs `fix!:` or `feat!:`.

## Commits

- Semantic format, title only: `type(scope): short description`. Types: `feat`, `fix`, `docs`, `chore`, `ci`, `deps`. Scope is optional.
- A Co-Authored-By trailer for an AI assistant is welcome.

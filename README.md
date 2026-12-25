# Terraform Provider for Poweradmin

Manage DNS zones, records, RRSets, users, groups, and zone templates in [Poweradmin](https://www.poweradmin.org/) using Terraform or OpenTofu.

## Features

- **Zone Management**: Create, update, and delete DNS zones (MASTER, SLAVE, NATIVE types)
- **Record Management**: Full CRUD for all DNS record types (A, AAAA, CNAME, MX, TXT, SRV, NS, PTR, CAA, and more)
- **RRSet Management**: Manage multiple records with same name/type as a single atomic unit
- **User Management**: Create and manage Poweradmin users with permission templates
- **Group Management**: Organize users into groups with zone access control (Poweradmin 4.2.0+)
- **Zone Templates**: Define reusable record sets that can be applied to new zones and shared with user groups (Poweradmin 4.2.0+; group sharing 4.6.0+)
- **DNSSEC**: Sign zones and manage DNSSEC keys, with DS records for the registrar (Poweradmin 4.5.0+)
- **Zone Metadata**: Manage PowerDNS zone metadata kinds such as `ALLOW-AXFR-FROM` and `ALSO-NOTIFY` (Poweradmin 4.3.0+)
- **Data Sources**: Query zones, records, RRSets, permissions, groups, zone templates, DNSSEC status and keys, zone metadata
- **Dual Authentication**: API key or HTTP basic authentication
- **OpenTofu Compatible**: Works with both Terraform and OpenTofu

## Version Compatibility

| Provider Version | Poweradmin Version | Terraform | OpenTofu | Go (dev) |
|---|---|---|---|---|
| 0.10.x | 4.3.0+ as 0.9.x; importing a DNSSEC private key (`private_key_wo`) requires 4.6.0+ | >= 1.5 (1.11+ for `private_key_wo`) | >= 1.6 (1.11+ for `private_key_wo`) | >= 1.27.5 |
| 0.9.x | 4.3.0+ as 0.8.x; sharing zone templates with groups requires 4.6.0+ | >= 1.5 | >= 1.6 | >= 1.27.4 |
| 0.8.x | 4.3.0+ as 0.7.x | >= 1.5 | >= 1.6 | >= 1.27.3 |
| 0.7.x | 4.3.0+ as 0.6.x; DNSSEC resources and data sources require 4.5.0+ with the PowerDNS API configured | >= 1.5 | >= 1.6 | >= 1.26.5 |
| 0.6.x | 4.3.0 - 4.4.x incl. PowerDNS API backend (string record IDs); zone templates require 4.2.0+; on 4.5.0+ deleting a group that still owns zones needs `force_destroy` | >= 1.5 | >= 1.6 | >= 1.26.5 |
| 0.5.0 | 4.3.0+ (wrapped API responses), zone templates require 4.2.0+ | >= 1.5 | >= 1.6 | >= 1.26 |
| 0.4.0 | 4.3.0+ (wrapped API responses) | >= 1.5 | >= 1.6 | >= 1.26 |
| 0.3.0 | 4.2.0+ (groups), 4.1.0+ (core) | >= 1.5 | >= 1.6 | >= 1.26 |
| 0.2.0 | 4.1.0+ | >= 1.0 | >= 1.6 | >= 1.25 |
| 0.1.x | 4.1.0+ | >= 1.0 | >= 1.6 | >= 1.24 |

## Quick Start

### Installation

```hcl
terraform {
  required_providers {
    poweradmin = {
      source  = "poweradmin/poweradmin"
      version = "~> 0.10"
    }
  }
}

provider "poweradmin" {
  api_url = "https://dns.example.com"
  api_key = var.poweradmin_api_key
}
```

The provider is available on both the [Terraform Registry](https://registry.terraform.io/providers/poweradmin/poweradmin) and the [OpenTofu Registry](https://search.opentofu.org/provider/poweradmin/poweradmin).

### Minimal Example

```hcl
# Create a zone and add a record
resource "poweradmin_zone" "example" {
  name = "example.com"
  type = "MASTER"
}

resource "poweradmin_record" "www" {
  zone_id = poweradmin_zone.example.id
  name    = "www"
  type    = "A"
  content = "192.0.2.100"
  ttl     = 3600
}
```

## Guides

Detailed guides with examples for each feature area:

- **[Zone Management](examples/guides/zone-management.md)** - Master/Slave/Native zones, templates, accounts, imports
- **[Record Management](examples/guides/record-management.md)** - All DNS record types, priorities, TTLs, disabled records
- **[RRSet Management](examples/guides/rrset-management.md)** - Atomic multi-record sets, load balancing, partial disabling
- **[User Management](examples/guides/user-management.md)** - Users, permissions, LDAP, deactivation
- **[Group Management](examples/guides/group-management.md)** - Groups, memberships, zone assignments, MFA enforcement (4.2.0+)
- **[Zone Templates](examples/guides/zone-templates.md)** - Reusable record sets, placeholders, sharing with groups (4.2.0+)
- **[Zone Metadata](examples/guides/zone-metadata.md)** - AXFR, NOTIFY and other PowerDNS metadata kinds (4.3.0+)
- **[DNSSEC](examples/guides/dnssec.md)** - Signing zones, keys, rollovers, importing private keys, DS records (4.5.0+)
- **[Data Sources](examples/guides/data-sources.md)** - Querying zones, records, RRSets, permissions, groups, templates, metadata, DNSSEC

## Resources and Data Sources

### Resources

| Resource | Description | Min Poweradmin |
|----------|-------------|----------------|
| `poweradmin_zone` | DNS zones (MASTER, SLAVE, NATIVE) | 4.1.0 |
| `poweradmin_record` | Individual DNS records | 4.1.0 |
| `poweradmin_rrset` | Resource Record Sets (atomic multi-record) | 4.1.0 |
| `poweradmin_user` | Users with permission templates | 4.1.0 |
| `poweradmin_group` | User groups with MFA enforcement | 4.2.0 |
| `poweradmin_group_membership` | Group member associations | 4.2.0 |
| `poweradmin_group_zone_assignment` | Group zone access associations | 4.2.0 |
| `poweradmin_zone_template` | Reusable zone templates | 4.2.0 |
| `poweradmin_zone_template_record` | Records inside a zone template | 4.2.0 |
| `poweradmin_zone_metadata` | One PowerDNS metadata kind of a zone, such as `ALLOW-AXFR-FROM` | 4.3.0 |
| `poweradmin_zone_dnssec` | DNSSEC signing of a zone | 4.5.0* |
| `poweradmin_dnssec_key` | DNSSEC keys of a zone | 4.5.0* |

### Data Sources

| Data Source | Description | Min Poweradmin |
|-------------|-------------|----------------|
| `poweradmin_zone` | Look up zone by ID or name | 4.1.0 |
| `poweradmin_records` | List records with optional type filter | 4.1.0 |
| `poweradmin_rrsets` | List RRSets with optional type filter | 4.1.0 |
| `poweradmin_permission` | Look up permission by ID or name | 4.1.0 |
| `poweradmin_group` | Look up group by ID or name | 4.2.0 |
| `poweradmin_zone_template` | Look up zone template (with records) by ID or name | 4.2.0 |
| `poweradmin_zone_templates` | List all zone templates visible to the caller | 4.2.0 |
| `poweradmin_zone_metadata` | Values of one metadata kind of a zone | 4.3.0 |
| `poweradmin_zone_metadata_entries` | All metadata kinds of a zone with their values | 4.3.0 |
| `poweradmin_zone_dnssec` | DNSSEC status of a zone, with DS records and DNSKEY | 4.5.0* |
| `poweradmin_dnssec_keys` | DNSSEC keys of a zone | 4.5.0* |

\* DNSSEC resources and data sources need the PowerDNS API configured in Poweradmin.

## Provider Configuration

| Argument | Type | Required | Description |
|----------|------|----------|-------------|
| `api_url` | string | Yes | Poweradmin API base URL (e.g., `https://dns.example.com`) |
| `api_key` | string | No* | API key for authentication (recommended) |
| `username` | string | No* | Username for HTTP basic authentication |
| `password` | string | No* | Password for HTTP basic authentication |
| `api_version` | string | No | API version: only `v2` supported. Defaults to `v2` |
| `insecure` | bool | No | Skip TLS verification (default: `false`) |

\* Either `api_key` OR both `username` and `password` must be provided.

### Authentication Methods

```hcl
# API Key (recommended)
provider "poweradmin" {
  api_url = "https://dns.example.com"
  api_key = var.poweradmin_api_key
}

# Basic Auth
provider "poweradmin" {
  api_url  = "https://dns.example.com"
  username = var.poweradmin_username
  password = var.poweradmin_password
}
```

## Poweradmin API Setup

Enable the API in your Poweradmin `config/settings.php`:

```php
'api' => [
    'enabled' => true,
    'basic_auth_enabled' => true,  // Optional: for basic auth
]
```

To create an API key: log in as admin, navigate to API Keys, create a new key, and store it securely:

```bash
export TF_VAR_poweradmin_api_key="your-api-key-here"
```

A key without operation limits works for every resource. If you limit the key to selected operations, give it `view`, `create`, `update` and `delete`: changing zone owners, group members, group zone assignments, DNSSEC keys or zone metadata needs `update`, and removing them also needs `delete` (Poweradmin 4.5.2 and later).

## Development

See [DEVELOPMENT.md](DEVELOPMENT.md) for the full development guide and release process.

```bash
make build       # Build provider
make test        # Unit tests
make testacc     # Acceptance tests (requires API credentials)
make generate    # Generate docs
make lint        # Run linter
```

## Documentation

- [Provider Documentation](docs/index.md) (auto-generated schema reference)
- [Poweradmin Documentation](https://docs.poweradmin.org/)
- [Poweradmin API Documentation](https://docs.poweradmin.org/configuration/api/)
- [Poweradmin GitHub](https://github.com/poweradmin/poweradmin)

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development setup, testing, and code style guidelines.

## License

MPL-2.0 - see [LICENSE](LICENSE).

## Support

- [GitHub Issues](https://github.com/poweradmin/terraform-provider-poweradmin/issues)

## Sponsors

<a href="https://www.stepping-stone.ch/">
  <img src=".github/stepping_stone_logo.svg" alt="stepping stone AG" height="60">
</a>

We thank [stepping stone AG](https://www.stepping-stone.ch/) for their support of this project.

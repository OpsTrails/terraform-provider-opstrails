# OpsTrails Terraform Provider

Terraform provider for tracking infrastructure events in [OpsTrails](https://opstrails.dev).

## Provider Configuration

```hcl
provider "opstrails" {
  api_key = var.opstrails_api_key  # or set OPSTRAILS_API_KEY env var
  api_url = "https://api.opstrails.dev"  # optional
}
```

| Attribute | Required | Default | Description |
|-----------|----------|---------|-------------|
| `api_key` | Yes | `$OPSTRAILS_API_KEY` | OpsTrails API key |
| `api_url` | No | `https://api.opstrails.dev` | API base URL |

## Resources

### `opstrails_event`

Creates an immutable event in OpsTrails. Events cannot be updated or deleted — changes to any field will recreate the resource (creating a new event).

```hcl
resource "opstrails_event" "deploy" {
  type     = "deployment"
  source   = "//terraform/my-infra"
  subject  = "production"
  version  = var.app_version
  severity = "LOW"

  data = {
    description = "Terraform apply completed"
  }
}
```

#### Arguments

| Attribute | Required | Description |
|-----------|----------|-------------|
| `type` | Yes | Event type (e.g. `deployment`, `rollback`) |
| `source` | Yes | Event source URI |
| `subject` | No | Event subject (e.g. environment) |
| `version` | No | Version string |
| `severity` | No | `LOW`, `MINOR`, `MAJOR`, or `CRITICAL` |
| `data` | No | Map of additional event data |

#### Attributes

| Attribute | Description |
|-----------|-------------|
| `event_id` | The ID of the created event |
| `event_time` | Server timestamp |

## Example Usage

```hcl
# Track a deployment after applying infrastructure changes
resource "opstrails_event" "infra_deploy" {
  type    = "deployment"
  source  = "//terraform/${terraform.workspace}"
  subject = terraform.workspace
  version = var.release_version

  data = {
    description = "Infrastructure update via Terraform"
  }
}
```

## Building

```bash
go build -o terraform-provider-opstrails
```

## License

MIT

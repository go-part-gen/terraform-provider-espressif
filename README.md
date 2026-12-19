# Terraform Provider for Espressif ESP32 Partition Generation

This provider is meant to provide a way to manage and generate NVS partition file used by the ESP32 microcontroller. It support both encrypted and plain text partition.

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.11
- [Go](https://golang.org/doc/install) >= 1.26

## Development

This repository is built on the [Terraform Plugin Framework](https://github.com/hashicorp/terraform-plugin-framework).

### Building the provider

Build the provider using the Go `install` command:

```shell
go install
```

This will build the provider and put the provider binary in the `$GOPATH/bin` directory.

### Debugging the provider

1. Build the provider:
    ```
    go build -gcflags "all=-N -l" -o terraform-provider-espressif .
   ```
2. Run w/ delve:
    ```
    dlv exec --accept-multiclient --listen=:2345 --continue --headless ./terraform-provider-espressif -- -debug`
    ```
3. Connect your IDE debugger to the delve instance (listening on port 2345).
4. The `dlv` command will output something that starts with `TF_REATTACH_PROVIDERS`; prepend that to the terraform command you're testing. For example:
    ```
   TF_REATTACH_PROVIDERS='{"registry.terraform.io/my-org/my-provider":{"Protocol":"grpc","Pid":3382870,"Test":true,"Addr":{"Network":"unix","String":"/tmp/plugin713096927"}}}' terraform plan
    ```

### Running acceptance tests

In order to run the full suite of Acceptance tests, run `make testacc`.

```shell
make testacc
```

### Updating documentation

To generate or update documentation, run `go generate`.

### Releasing the provider

The terraform registry automatically indexes all GitHub releases in this repo. To publish a new release:

First, choose the appropriate version according to semver, then:

```
git tag <version>
git push origin <version>
```

At this point a github action will create and sign the release, then the registry will index it.

## Example Usage

See 

```terraform
terraform {
  required_providers {
    espressif = {
      source  = "go-part-gen/espressif"
    }
  }
}

provider "espressif" {}

# Generate an encryption key
resource "espressif_nvs_encryption_key" "basic_key" {
  protected = false
}

# Encrypted NVS partition file
resource "espressif_nvs_partition" "credentials" {
  namespaces = ["ns1"]
  entries = [
    {
      namespace = "ns1"
      key       = "username"
      value     = "some_user"
      encoding  = "string"
    },
    {
      namespace        = "ns1"
      key              = "password"
      value_wo         = "JHVQZXJfJGVjcjM3IQ=="
      value_wo_version = 1
      encoding         = "base64"
    },
  ]
  encryption = {
    key = espressif_nvs_encryption_key.basic_key.key
  }
}

# To get the B64 encoded file content, use this path :
# espressif_nvs_partition.credentials.file
```
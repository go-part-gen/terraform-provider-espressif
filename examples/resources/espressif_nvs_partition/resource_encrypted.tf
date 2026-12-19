# With a generated encryption key
resource "espressif_nvs_encryption_key" "basic_key" {
  protected = false
}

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

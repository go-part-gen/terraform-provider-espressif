# Basic
resource "espressif_nvs_partition" "my_settings" {
  namespaces = ["ns1"]
  entries = [
    {
      namespace = "ns1"
      key       = "key1"
      encoding  = "i8"
      value     = "10"
    },
    {
      namespace = "ns1"
      key       = "key2"
      encoding  = "string"
      value     = "Hello"
    },
  ]
}

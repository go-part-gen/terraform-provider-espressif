# Basic
resource "espressif_nvs_partition" "credentials" {
  name       = ""
  namespaces = ["ns1", "ns2", "ns3"]
  entries = [
    {
      namespace = "ns1"
      key       = "key1"
      value     = "10"
      encoding  = "i8"
    },
    {
      namespace = "ns1"
      key       = "key2"
      value     = "Hello"
      encoding  = "string"
    },
    {
      namespace        = "ns2"
      key              = "key1"
      value_wo         = "SGVsbG8="
      value_wo_version = 1
      encoding         = "base64"
    },
  ]
  encryption = {
    key            = "b64data"
    key_wo         = "b64data"
    key_wo_version = 1
  }
}

# Source encryption key from Vault Key Value V2 secret engine
resource "vault_mount" "kvv2" {
  path    = "my-kvv2"
  type    = "kv"
  options = { version = "2" }
}

resource "vault_kv_secret_v2" "my_key" {
  mount = vault_mount.kvv2.path
  name  = "key_file"
  data_json_wo = jsonencode(
    {
      content = "TaAxHodCYq ... //////////w=="
    }
  )
  data_json_wo_version = 1
}

ephemeral "vault_kv_secret_v2" "key_secret" {
  mount    = vault_mount.kvv2.path
  mount_id = vault_mount.kvv2.id
  name     = vault_kv_secret_v2.my_key.name
}


resource "espressif_nvs_partition" "my_credentials" {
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
    key_wo         = tostring(ephemeral.vault_kv_secret_v2.key_secret.data.content)
    key_wo_version = 1
  }
}

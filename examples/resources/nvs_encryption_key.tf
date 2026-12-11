resource "esppartgen_nvs_encryption_key" "my_key" {
  protected       = true
  generate_hmac   = false
  hmac            = "b64data"
  hmac_wo         = "b64data"
  hmac_wo_version = 1
  key             = "b64data"
}

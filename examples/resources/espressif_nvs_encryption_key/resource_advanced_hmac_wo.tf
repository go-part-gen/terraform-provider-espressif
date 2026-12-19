# Advanced with user set HMAC write-only
resource "espressif_nvs_encryption_key" "advanced_key" {
  protected       = true
  generate_hmac   = false
  hmac_wo         = "b64data"
  hmac_wo_version = 1
}

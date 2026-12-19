# Advanced with user set HMAC
resource "espressif_nvs_encryption_key" "advanced_key" {
  protected     = true
  generate_hmac = false
  hmac          = "b64data"
}

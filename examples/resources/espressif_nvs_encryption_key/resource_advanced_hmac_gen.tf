# Advanced with HMAC generation
resource "espressif_nvs_encryption_key" "advanced_key" {
  protected     = true
  generate_hmac = true
}

# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## (Unreleased)

## [0.1.2] - 2026-12-22

### Fixed
-Resource espressif_nvs_partition "encryption" attribute key wasn't trimmed down to 64 bytes as required by XTS encryption

## [0.1.1] - 2026-12-22

### Fixed
- Resource espressif_nvs_partition "encryption" attribute had "key" field as computed=true, causing an error message when using only "key_wo" and "key_wo_version"

## [0.1.0] - 2026-12-19

### Added
- Inital release
- Resource espressif_nvs_encryption_key
- Resource espressif_nvs_partition

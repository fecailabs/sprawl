# Changelog

All notable changes to this project are documented in this file. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and this project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0]

### Added
- Passive subdomain enumeration from certificate transparency (crt.sh, CertSpotter) and
  passive sources (HackerTarget, RapidDNS, Anubis, AlienVault OTX, urlscan), all keyless.
- Active DNS brute-force with an embedded wordlist and custom wordlist support.
- Concurrent resolution with configurable resolvers and wildcard detection and filtering.
- Plain and JSON output, optional resolved IP addresses, and multiple target domains.

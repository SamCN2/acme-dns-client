# New Build Process

This document outlines the recent changes to the build process for the `acme-dns-client`.

## Centralized Constants

All static strings and constants have been moved to a central location in `pkg/client/defaults.go`. This makes it easier to manage and update default values for the application.

## Build-Time Default ACME Server

The default ACme server URL is now set at build time. This is accomplished by injecting the value of the `main.ACMEdnsServer` variable using the `-X` flag in `ldflags`.

### How to Use

To set a custom default ACME server URL at build time, you can use the following command:

```bash
go build -ldflags="-X main.ACMEdnsServer=https://your-acme-dns-server.com"
```

If you are using GoReleaser, you can modify the `.goreleaser.yml` file to change the default value.

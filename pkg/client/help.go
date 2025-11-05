package client

import (
	"fmt"
	"os"
	"path/filepath"
)

var (
	UsageExamples = map[string]string{
		"check": `
EXAMPLE USAGE:
  Check the configuration for all domains configured in the system:
    acme-dns-client check

  Check the configuration for two domains; example.org and test.example.org:
    acme-dns-client check -d 'example.org,test.example.org'
`,
		"register": `
EXAMPLE USAGE:
  Register a new acme-dns account for domain example.org, using acme-dns instance at acmedns.example.org:
    acme-dns-client register -d example.org -s auth.acmedns.example.org

  Register a new acme-dns account for domain example.org, allow updates only from 198.51.100.0/24:
    acme-dns-client register -d example.org -allow 198.51.100.0/24
`}
)

type UsageFlag struct {
	Name        string
	Description string
	Default     string
}

//PrintFlag prints out the flag name, usage string and default value
func (f *UsageFlag) PrintFlag(max_length int) {
	// Create format string, used for padding
	format := fmt.Sprintf("   -%%-%ds %%s", max_length)
	if f.Default != "" {
		format = format + " (default: %s)\n"
		fmt.Printf(format, f.Name, f.Description, f.Default)
	} else {
		format = format + "\n"
		fmt.Printf(format, f.Name, f.Description)
	}
}

func UsageCommandHeader(command, version string) {
	fmt.Printf(`acme-dns-client - v%s

Usage:	%s %s [OPTIONS]
`, version, filepath.Base(os.Args[0]), command)
}

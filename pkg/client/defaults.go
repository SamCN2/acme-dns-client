package client

const (
	// DefaultSrv is the default acme-dns server
	DefaultSrv = "https://auth.acme-dns.io"
	// DefaultNs is the default fallback DNS server
	DefaultNs = "1.1.1.1:53"
	// DefaultAllowFrom is the default allowfrom CIDR list
	DefaultAllowFrom = ""
	// DefaultStoragePath is the default path for the client storage file
	DefaultStoragePath = "/etc/acmedns/clientstorage.json"
)

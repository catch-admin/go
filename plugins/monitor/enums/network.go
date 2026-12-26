package enums

type AddressScope string

const (
	AddressInternal          AddressScope = "internal"
	AddressExternalCandidate AddressScope = "external_candidate"
	AddressOther             AddressScope = "other"
)

type AddressFamily string

const (
	IPv4 AddressFamily = "ipv4"
	IPv6 AddressFamily = "ipv6"
)

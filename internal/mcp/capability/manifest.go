package capability

// manifest is the explicit, hand-maintained export manifest, in D5 T2 order.
//
// Scope 01 (the foundation) deliberately exports NO tools: a tool is added by
// writing a Handler and a Descriptor row for a name already in Inventory, and
// the first real, service-backed tools arrive in Scope 02 (`context`). Seeding
// a placeholder here would be exactly the fabricated capability F-109-005 and
// SCN-109-004 forbid.
var manifest = []Descriptor{}

// Manifest returns the export manifest as a SLICE — never a map, because Go
// randomizes map iteration and the order is the tools/list wire contract. The
// returned slice is a copy so a caller cannot mutate the registry.
func Manifest() []Descriptor {
	out := make([]Descriptor, len(manifest))
	copy(out, manifest)
	return out
}

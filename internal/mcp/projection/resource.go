package projection

import (
	"errors"
	"fmt"
	"regexp"
)

// OpaqueID is the internal surrogate key of a thing a resource URI points at
// (spec 109 §9B R-109-RES3). It is a distinct type, so a name, an email
// address or any other string VARIABLE cannot be passed to ResourceURI: that
// is a compile error, not a review finding. The only way to obtain one from a
// runtime value is NewOpaqueID, which additionally rejects every byte a name,
// email address, street address or external identifier needs (space, '@',
// '.', ':', '/').
type OpaqueID string

// opaqueRule is the closed charset of a surrogate key. Deliberately excludes
// '@', '.', ' ', ':' and '/', so an email address, a domain, a name with a
// space and a URL can never be wrapped.
var opaqueRule = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

// NewOpaqueID wraps an internal surrogate key. It refuses anything outside the
// surrogate charset.
func NewOpaqueID(raw string) (OpaqueID, error) {
	if !opaqueRule.MatchString(raw) {
		return "", fmt.Errorf("projection: %q is not an opaque internal identifier (R-109-RES3)", truncate(raw))
	}
	return OpaqueID(raw), nil
}

func truncate(s string) string {
	if len(s) > 12 {
		return s[:12] + "..."
	}
	return s
}

// ResourceKind is the closed enum over exactly the five R-109-RES2 templates.
type ResourceKind int

const (
	ResourceArtifact ResourceKind = iota + 1
	ResourceTopic
	ResourcePerson
	ResourcePlace
	ResourceGuestHost
)

// GuestHostKind is the closed vocabulary of the `{kind}` segment of the
// guesthost template.
type GuestHostKind string

const (
	GuestHostGuest    GuestHostKind = "guest"
	GuestHostProperty GuestHostKind = "property"
	GuestHostBooking  GuestHostKind = "booking"
)

// ResourceKinds is the complete enum, in R-109-RES2 row order.
var ResourceKinds = []ResourceKind{ResourceArtifact, ResourceTopic, ResourcePerson, ResourcePlace, ResourceGuestHost}

var errUnknownKind = errors.New("projection: unknown resource kind (R-109-RES2 defines exactly five templates)")

// ResourceURI is the ONLY constructor of a smackerel:// URI. It returns one of
// the five R-109-RES2 templates and nothing else. For ResourceGuestHost use
// GuestHostURI (the template has two segments).
func ResourceURI(kind ResourceKind, id OpaqueID) (string, error) {
	if !opaqueRule.MatchString(string(id)) {
		return "", fmt.Errorf("projection: %q is not an opaque internal identifier (R-109-RES3)", truncate(string(id)))
	}
	switch kind {
	case ResourceArtifact:
		return "smackerel://artifact/" + string(id), nil
	case ResourceTopic:
		return "smackerel://topic/" + string(id), nil
	case ResourcePerson:
		return "smackerel://person/" + string(id), nil
	case ResourcePlace:
		return "smackerel://place/" + string(id), nil
	case ResourceGuestHost:
		return "", errors.New("projection: guesthost resources take a kind segment; use GuestHostURI")
	default:
		return "", errUnknownKind
	}
}

// GuestHostURI builds `smackerel://guesthost/{kind}/{opaque-id}`.
func GuestHostURI(kind GuestHostKind, id OpaqueID) (string, error) {
	switch kind {
	case GuestHostGuest, GuestHostProperty, GuestHostBooking:
	default:
		return "", fmt.Errorf("projection: guesthost kind %q is outside the closed vocabulary", kind)
	}
	if !opaqueRule.MatchString(string(id)) {
		return "", fmt.Errorf("projection: %q is not an opaque internal identifier (R-109-RES3)", truncate(string(id)))
	}
	return "smackerel://guesthost/" + string(kind) + "/" + string(id), nil
}

// resourceTemplates is the R-109-RES2 pattern set, used by MatchesTemplate.
var resourceTemplates = []*regexp.Regexp{
	regexp.MustCompile(`^smackerel://artifact/[A-Za-z0-9_-]{1,128}$`),
	regexp.MustCompile(`^smackerel://topic/[A-Za-z0-9_-]{1,128}$`),
	regexp.MustCompile(`^smackerel://person/[A-Za-z0-9_-]{1,128}$`),
	regexp.MustCompile(`^smackerel://place/[A-Za-z0-9_-]{1,128}$`),
	regexp.MustCompile(`^smackerel://guesthost/(guest|property|booking)/[A-Za-z0-9_-]{1,128}$`),
}

// MatchesTemplate reports whether uri is exactly one of the five R-109-RES2
// templates. Tests use it as the oracle over every emitted URI.
func MatchesTemplate(uri string) bool {
	for _, re := range resourceTemplates {
		if re.MatchString(uri) {
			return true
		}
	}
	return false
}

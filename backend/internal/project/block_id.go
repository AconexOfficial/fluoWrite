package project

import (
	"crypto/rand"
	"fmt"
	"regexp"
)

var canonicalBlockID = regexp.MustCompile(
	`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`,
)

// newBlockID returns a canonical RFC 4122 version 4 UUID.
func newBlockID() (string, error) {
	var value [16]byte
	_, err := rand.Read(value[:])
	if err != nil {
		return "", fmt.Errorf("generate block ID: %w", err)
	}
	value[6] = value[6]&0x0f | 0x40
	value[8] = value[8]&0x3f | 0x80

	return fmt.Sprintf(
		"%x-%x-%x-%x-%x",
		value[0:4], value[4:6], value[6:8], value[8:10], value[10:16],
	), nil
}

// validBlockID reports whether id is the lowercase, hyphenated version 4 UUID
// form stored in manifests, which keeps rename lookups exact without normalization.
func validBlockID(id string) bool {
	return canonicalBlockID.MatchString(id)
}

package chain

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
)

// encodingVersion must change whenever encode does. IDs are stored, so a silent
// change would make every known chain look new.
const encodingVersion = 1

const idSize = 16

// ID identifies a chain. Equal chains always have equal IDs, on any machine and
// after any restart.
type ID [idSize]byte

// String returns the ID in hexadecimal.
func (id ID) String() string {
	return hex.EncodeToString(id[:])
}

// ID returns the identifier of the chain: the first 128 bits of the SHA-256 of its
// encoding.
func (c Chain) ID() ID {
	sum := sha256.Sum256(c.encode())
	return ID(sum[:idSize])
}

// encode writes the length of each text before the text itself. Joining them with
// a separator would be ambiguous, since a span name can contain any character.
func (c Chain) encode() []byte {
	encoded := []byte{encodingVersion, 0}
	if c.truncated {
		encoded[1] = 1
	}
	for _, operation := range c.operations {
		encoded = appendText(encoded, operation.namespace)
		encoded = appendText(encoded, operation.service)
		encoded = appendText(encoded, operation.name)
	}
	return encoded
}

func appendText(encoded []byte, text string) []byte {
	encoded = binary.AppendUvarint(encoded, uint64(len(text)))
	return append(encoded, text...)
}

package lock

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
)

// None is the hash of a project without lock.json.
const None = "no-lock"

// Hash identifies the lock in force. Line endings of the checkout do not count.
func Hash(fsys fs.FS) string {
	data, err := fs.ReadFile(fsys, "lock.json")
	if err != nil {
		return None
	}
	return fmt.Sprintf("sha256:%x", sha256.Sum256(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))))
}

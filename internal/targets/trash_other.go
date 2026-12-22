//go:build !windows || 386

package targets

import "errors"

// CanTrash reports whether Clean can move items to the Recycle Bin.
const CanTrash = false

func trash(string) error { return errors.New("recycle bin not supported here") }

package dircachefilehash

import (
	"fmt"

	"github.com/mattkeenan/dircachefilehash/pkg/format"
)

// ValidatedEntry holds a validated binaryEntry along with its extracted path.
// This solves the problem of variable-length paths in the binary format.
type ValidatedEntry struct {
	Entry *binaryEntry
	Path  string
}

// NewValidatedEntry creates a ValidatedEntry from safe accessor validation.
// version selects the on-disk field layout (v4 vs legacy v2/v3) — pass the
// source header's version so a legacy index is read at its real field offsets
// and its Dev/Ino are widened, not misread.
func NewValidatedEntry(data []byte, entryIdx int, offset int, version uint32) (*ValidatedEntry, error) {
	// First create safe accessor to validate the entry structure
	accessor, err := format.NewSafeEntry(data, entryIdx, offset, version)
	if err != nil {
		return nil, err
	}

	// Extract the path first (before creating the entry struct)
	pathStr, err := accessor.GetPath()
	if err != nil {
		return nil, err
	}

	// Validate path is reasonable
	if len(pathStr) == 0 {
		return nil, fmt.Errorf("path is empty")
	}

	// Create the binaryEntry struct with all validated fields
	entry := &binaryEntry{}

	// Read all fields safely
	entry.Size, err = accessor.GetSize()
	if err != nil {
		return nil, err
	}

	entry.CTimeWall, err = accessor.GetCTimeWall()
	if err != nil {
		return nil, err
	}

	entry.MTimeWall, err = accessor.GetMTimeWall()
	if err != nil {
		return nil, err
	}

	entry.Dev, err = accessor.GetDev()
	if err != nil {
		return nil, err
	}

	entry.Ino, err = accessor.GetIno()
	if err != nil {
		return nil, err
	}

	entry.Mode, err = accessor.GetMode()
	if err != nil {
		return nil, err
	}

	entry.UID, err = accessor.GetUID()
	if err != nil {
		return nil, err
	}

	entry.GID, err = accessor.GetGID()
	if err != nil {
		return nil, err
	}

	entry.FileSize, err = accessor.GetFileSize()
	if err != nil {
		return nil, err
	}

	entry.EntryFlags, err = accessor.GetEntryFlags()
	if err != nil {
		return nil, err
	}

	entry.HashType, err = accessor.GetHashType()
	if err != nil {
		return nil, err
	}

	entry.Hash, err = accessor.GetHash()
	if err != nil {
		return nil, err
	}

	// Don't store the path in the Path field - it's variable length
	// We'll handle it separately in the ValidatedEntry

	return &ValidatedEntry{
		Entry: entry,
		Path:  pathStr,
	}, nil
}

// ApplyFieldFix returns a copy of the entry with one field changed. Its switch is
// the one list of what `entry edit` can do.
func (ve *ValidatedEntry) ApplyFieldFix(field, value string) (*ValidatedEntry, error) {
	// Create a copy to avoid modifying the original
	fixed := *ve.Entry

	var err error
	switch field {
	case "ctime":
		fixed.CTimeWall, err = ParseTimeValue(value)
	case "mtime":
		fixed.MTimeWall, err = ParseTimeValue(value)
	case "mode":
		fixed.Mode, err = ParseUint32(value)
	case "uid":
		fixed.UID, err = ParseUint32(value)
	case "gid":
		fixed.GID, err = ParseUint32(value)
	case "file_size":
		fixed.FileSize, err = ParseInt64(value)
	case "flag_is_deleted":
		var deleted bool
		deleted, err = ParseBoolValue(value)
		if deleted {
			fixed.EntryFlags |= EntryFlagDeleted
		} else {
			fixed.EntryFlags &^= EntryFlagDeleted
		}
	case "dev", "ino", "hash", "hash_type":
		return nil, fmt.Errorf("%s cannot be edited; replace the entry with 'entry remove' and 'entry append'", field)
	case "path":
		return nil, fmt.Errorf("path cannot be edited (would change entry identity)")
	case "size":
		return nil, fmt.Errorf("size is auto-calculated and cannot be manually edited")
	case "json":
		return nil, fmt.Errorf("entry edit json is not yet implemented")
	default:
		return nil, fmt.Errorf("unknown entry field: %q", field)
	}
	if err != nil {
		return nil, fmt.Errorf("invalid %s value: %w", field, err)
	}

	return &ValidatedEntry{
		Entry: &fixed,
		Path:  ve.Path, // Path doesn't change
	}, nil
}

// ValidateEntryEdit checks that `entry edit` can set field to value, without an
// index: it tries the edit on an empty entry.
func ValidateEntryEdit(field, value string) error {
	_, err := (&ValidatedEntry{Entry: &binaryEntry{}}).ApplyFieldFix(field, value)
	return err
}

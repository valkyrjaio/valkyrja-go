/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package constant

import "strings"

type Mode string

// The Mode values that the framework knows.
const (
	ModeRead            Mode = "r"
	ModeReadWrite       Mode = "r+"
	ModeWrite           Mode = "w"
	ModeWriteRead       Mode = "w+"
	ModeWriteEnd        Mode = "a"
	ModeWriteReadEnd    Mode = "a+"
	ModeCreateWrite     Mode = "x"
	ModeCreateWriteRead Mode = "x+"
	ModeWriteCreate     Mode = "c"
	ModeWriteReadCreate Mode = "c+"
	ModeCloseOnExec     Mode = "e"
)

// readableFlags holds each character that opens a stream for a reader.
const readableFlags = "r+"

// writableFlags holds each character that opens a stream for a writer.
const writableFlags = "xwca+"

// IsReadable reports whether a reader reads a stream that opened in the mode.
func (m Mode) IsReadable() bool {
	// A mode can carry the `b`, `t` and `e` flags too, so the check reads each character, not the whole mode.
	return strings.ContainsAny(string(m), readableFlags)
}

// IsWritable reports whether a writer writes a stream that opened in the mode.
func (m Mode) IsWritable() bool {
	return strings.ContainsAny(string(m), writableFlags)
}

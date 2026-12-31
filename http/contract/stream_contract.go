/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

//nolint:interfacebloat // Parity with the PHP reference implementation.
type StreamContract interface {
	// String returns the whole stream as a string.
	String() string

	// Close closes the stream.
	Close() error

	// Detach removes the underlying stream and returns it.
	Detach() []byte

	// GetSize returns the size of the stream in bytes.
	GetSize() int64

	// Tell returns the position of the read and write pointer.
	Tell() (int64, error)

	// IsEof reports whether the pointer is at the end of the stream.
	IsEof() bool

	// IsSeekable reports whether a caller seeks in the stream.
	IsSeekable() bool

	// Seek moves the pointer to the offset, from the point that whence names,
	// and returns the new position.
	Seek(offset int64, whence int) (int64, error)

	// Rewind moves the pointer to the start of the stream.
	Rewind() error

	// IsWritable reports whether a writer writes to the stream.
	IsWritable() bool

	// Write writes the string and returns the number of bytes that it wrote.
	Write(value string) (int, error)

	// IsReadable reports whether a reader reads the stream.
	IsReadable() bool

	// Read reads the number of bytes and returns them.
	Read(length int) (string, error)

	// GetContents returns what is left of the stream, from the pointer on.
	GetContents() (string, error)

	// GetMetadata returns every metadata item of the stream.
	GetMetadata() map[string]any

	// GetMetadataItem returns one metadata item, and nil where the stream holds
	// no item under the key.
	GetMetadataItem(key string) any
}

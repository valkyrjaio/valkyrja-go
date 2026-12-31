/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type UploadedFileContract interface {
	// GetStream returns the contents of the file as a stream.
	GetStream() StreamContract

	// MoveTo moves the file to the target path.
	MoveTo(targetPath string) error

	// HasSize reports whether the client stated the size of the file.
	HasSize() bool

	// GetSize returns the size of the file in bytes.
	GetSize() int

	// GetError returns what went wrong with the upload, and nil where nothing
	// went wrong.
	GetError() error

	// HasClientFilename reports whether the client stated a file name.
	HasClientFilename() bool

	// GetClientFilename returns the file name that the client stated.
	GetClientFilename() string

	// HasClientMediaType reports whether the client stated a media type.
	HasClientMediaType() bool

	// GetClientMediaType returns the media type that the client stated.
	GetClientMediaType() string
}

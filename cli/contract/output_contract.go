/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

import (
	"github.com/valkyrjaio/valkyrja-go/v26/cli/interaction/constant"
)

//nolint:interfacebloat // Parity with the PHP reference implementation.
type OutputContract interface {
	// GetMessages returns every message that the output holds.
	GetMessages() []MessageContract

	// GetWrittenMessages returns each message that a writer wrote already.
	GetWrittenMessages() []MessageContract

	// HasWrittenMessage reports whether a writer wrote a message already.
	HasWrittenMessage() bool

	// GetUnwrittenMessages returns each message that no writer wrote yet.
	GetUnwrittenMessages() []MessageContract

	// HasUnwrittenMessage reports whether a message is waiting to be written.
	HasUnwrittenMessage() bool

	// WithMessages returns a copy of the output with other messages.
	WithMessages(messages ...MessageContract) OutputContract

	// WithAddedMessages returns a copy of the output with the messages
	// appended.
	WithAddedMessages(messages ...MessageContract) OutputContract

	// WithAddedMessage returns a copy of the output with the message appended.
	WithAddedMessage(message MessageContract) OutputContract

	// WriteMessages writes every message that is waiting, and reports the
	// first failure that a writer raises.
	WriteMessages() (OutputContract, error)

	// WriteMessage writes one message, and reports a failure where a writer
	// does not take it.
	WriteMessage(message MessageContract) (OutputContract, error)

	// GetWriters returns each writer that the output writes through.
	GetWriters() []WriterContract

	// WithWriters returns a copy of the output with other writers.
	WithWriters(writers ...WriterContract) OutputContract

	// IsInteractive reports whether the output asks the caller a question.
	IsInteractive() bool

	// WithIsInteractive returns a copy of the output with another interactive
	// flag.
	WithIsInteractive(isInteractive bool) OutputContract

	// IsQuiet reports whether the output writes less.
	IsQuiet() bool

	// WithIsQuiet returns a copy of the output with another quiet flag.
	WithIsQuiet(isQuiet bool) OutputContract

	// IsSilent reports whether the output writes nothing.
	IsSilent() bool

	// WithIsSilent returns a copy of the output with another silent flag.
	WithIsSilent(isSilent bool) OutputContract

	// GetExitCode returns the code that the process exits with.
	GetExitCode() constant.ExitCode

	// WithExitCode returns a copy of the output for another exit code.
	WithExitCode(exitCode constant.ExitCode) OutputContract
}

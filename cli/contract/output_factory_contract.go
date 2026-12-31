/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

import (
	"io"

	"github.com/valkyrjaio/valkyrja-go/v26/cli/interaction/constant"
)

type OutputFactoryContract interface {
	// CreateOutput builds an output that writes through the default writers.
	CreateOutput(exitCode constant.ExitCode, messages ...MessageContract) OutputContract

	// CreateEmptyOutput builds an output that writes nothing.
	CreateEmptyOutput(exitCode constant.ExitCode, messages ...MessageContract) EmptyOutputContract

	// CreatePlainOutput builds an output that applies no format.
	CreatePlainOutput(exitCode constant.ExitCode, messages ...MessageContract) PlainOutputContract

	// CreateFileOutput builds an output that writes to the file.
	CreateFileOutput(
		filepath string,
		exitCode constant.ExitCode,
		messages ...MessageContract,
	) FileOutputContract

	// CreateStreamOutput builds an output that writes to the writer.
	CreateStreamOutput(
		writer io.Writer,
		exitCode constant.ExitCode,
		messages ...MessageContract,
	) StreamOutputContract
}

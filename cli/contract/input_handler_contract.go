/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type InputHandlerContract interface {
	// Handle returns the output for the input.
	Handle(input InputContract) OutputContract

	// Exit ends the process with the exit code that the output holds.
	Exit(input InputContract, output OutputContract)

	// Run handles the input and exits.
	Run(input InputContract)
}

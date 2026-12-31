/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package contract

type QuestionContract interface {
	MessageContract

	// GetCallable returns what the question runs once the caller answers.
	GetCallable() QuestionCallableFunc

	// WithCallable returns a copy of the question that runs another callable.
	WithCallable(callable QuestionCallableFunc) QuestionContract

	// GetAnswer returns the answer of the question.
	GetAnswer() AnswerContract

	// WithAnswer returns a copy of the question with another answer.
	WithAnswer(answer AnswerContract) QuestionContract

	// Ask asks the caller and returns what the caller answered.
	Ask() AnswerContract
}

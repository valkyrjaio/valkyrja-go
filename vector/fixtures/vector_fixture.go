/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package fixtures

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// VectorRunFixture calls this port's code with the input of one case, and
// returns the projected result, or the error that the code returned.
type VectorRunFixture func(input any) (any, error)

// consumerDefect marks a panic that the test raised itself, not the code under
// test.
type consumerDefect struct {
	message string
}

// VectorTestFixture is what the harness needs of a test. `*testing.T` satisfies
// it, and a test of the harness passes a double, so each report the harness
// makes is readable instead of ending the test that reads it.
type VectorTestFixture interface {
	Helper()
	TempDir() string
	Fatal(arguments ...any)
	Fatalf(format string, arguments ...any)
	Skip(arguments ...any)
}

// RunVectors runs each case of one operation as a subtest, against a function
// that calls this port's code.
func RunVectors(t *testing.T, operation string, run VectorRunFixture) {
	t.Helper()

	loader, cases := provideVectors(t, operation)

	for _, vectorCase := range cases {
		t.Run(vectorCase.ID, func(t *testing.T) {
			t.Parallel()

			runVectorCase(t, loader, vectorCase, run)
		})
	}
}

// provideVectors reads the cases of one operation, and reports a loader that
// cannot read them.
func provideVectors(t VectorTestFixture, operation string) (*VectorLoaderFixture, []VectorCaseFixture) {
	t.Helper()

	loader, err := NewVectorLoaderFixtureFromEnvironment()
	if err != nil {
		t.Fatal(err)

		return nil, nil
	}

	cases, err := loader.Provide(operation)
	if err != nil {
		t.Fatal(err)

		return nil, nil
	}

	return loader, cases
}

// runVectorCase runs one case, and reports its result as a pass, a failure or a
// gap.
func runVectorCase(
	t VectorTestFixture,
	loader *VectorLoaderFixture,
	vectorCase VectorCaseFixture,
	run VectorRunFixture,
) {
	t.Helper()

	input, err := loader.ResolveFixtures(vectorCase.Component, vectorCase.Input, t.TempDir())
	if err != nil {
		t.Fatal(err)

		return
	}

	defect, failure := checkVectorCase(vectorCase, input, run)

	outcome, failure := outcomeOfVectorCase(vectorCase.Declared, defect, failure)

	reportVectorOutcome(t, outcome, failure)
}

// reportVectorOutcome reports an outcome to the test, as a pass, a failure or a
// gap.
func reportVectorOutcome(t VectorTestFixture, outcome vectorCaseOutcome, failure error) {
	t.Helper()

	switch outcome {
	case vectorCasePasses:
		return
	case vectorCaseFails:
		t.Fatal(failure)
	case vectorCaseIsAGap:
		t.Skip("Gap: parity.json does not declare this component. " + failure.Error())
	default:
		// An outcome with no branch would pass the case, which is what a vector must never do.
		t.Fatalf("the harness does not handle the outcome %d", outcome)
	}
}

// vectorCaseOutcome is what the result of a case makes the test do.
type vectorCaseOutcome int

const (
	vectorCasePasses vectorCaseOutcome = iota
	vectorCaseFails
	vectorCaseIsAGap
)

// outcomeOfVectorCase reports what a case's result makes the test do, and the
// failure to report with it. A defect of the test fails the case. A declared
// component fails on a failing case. An undeclared one reports the failure as a
// gap, because the port does not claim the component yet.
func outcomeOfVectorCase(declared bool, defect string, failure error) (vectorCaseOutcome, error) {
	// A defect of the test is not a result of the operation, so it fails the case
	// whether or not the manifest declares the component. A gap is what the port
	// has not built, and a defect is what the test itself got wrong, so reporting
	// a defect as a gap would hide a broken consumer behind a component that the
	// port does not claim yet.
	if defect != "" {
		return vectorCaseFails, errors.New("the test itself failed, not the operation: " + defect)
	}

	switch {
	case failure == nil:
		return vectorCasePasses, nil
	case declared:
		return vectorCaseFails, failure
	default:
		return vectorCaseIsAGap, failure
	}
}

// VectorString returns the input of a case as a string.
func VectorString(input any) string {
	value, ok := input.(string)
	if !ok {
		panic(consumerDefect{message: fmt.Sprintf("the input %#v is not a string", input)})
	}

	return value
}

// VectorInt returns the input of a case as an integer.
func VectorInt(input any) int {
	number, ok := input.(json.Number)
	if !ok {
		panic(consumerDefect{message: fmt.Sprintf("the input %#v is not a number", input)})
	}

	value, err := number.Int64()
	if err != nil {
		panic(consumerDefect{message: fmt.Sprintf("the input %s is not an integer", number)})
	}

	return int(value)
}

// VectorLookup returns the value that a canonical case name maps to.
func VectorLookup[T any](values map[string]T, input any) T {
	name := VectorString(input)

	value, ok := values[name]
	if !ok {
		panic(consumerDefect{message: fmt.Sprintf("the test maps no value to the case name %q", name)})
	}

	return value
}

// checkVectorCase runs one case, and returns a defect of the test, or a
// difference between the result and the case.
func checkVectorCase(vectorCase VectorCaseFixture, input any, run VectorRunFixture) (string, error) {
	result, recovered, runErr := callVector(run, input)

	if defect, ok := recovered.(consumerDefect); ok {
		return defect.message, nil
	}

	if recovered != nil {
		return "", fmt.Errorf("the operation panicked: %v", recovered)
	}

	if vectorCase.Throws != "" {
		return "", checkVectorThrows(vectorCase.Throws, runErr)
	}

	if vectorCase.Fails {
		if runErr == nil {
			return "", fmt.Errorf("expected the operation to fail, and it returned %#v", result)
		}

		return "", nil
	}

	if runErr != nil {
		return "", fmt.Errorf("the operation returned an error: %w", runErr)
	}

	return "", compareVector(vectorCase, result)
}

// callVector calls the run function, and recovers a panic.
func callVector(run VectorRunFixture, input any) (result any, recovered any, runErr error) {
	defer func() {
		if value := recover(); value != nil {
			recovered = value
		}
	}()

	result, runErr = run(input)

	return result, nil, runErr
}

// checkVectorThrows reports whether an error matches the throwable that a case
// names.
func checkVectorThrows(throws string, runErr error) error {
	// THROWABLES.md spells the Exception suffix of a shared throwable name as Error in Go. Like errors.As, the
	// match reads the whole unwrap chain, so an error that wraps the named throwable matches it.
	expected := strings.TrimSuffix(throws, "Exception")
	if expected != throws {
		expected += "Error"
	}

	if runErr == nil {
		return fmt.Errorf("expected `%s`, and the operation returned no error", expected)
	}

	names := errorNames(runErr)
	if slices.Contains(names, expected) {
		return nil
	}

	return fmt.Errorf("expected `%s`, and the operation returned %s: %w", expected, strings.Join(names, ", "), runErr)
}

// errorNames returns the type name of an error and of each error it wraps.
func errorNames(err error) []string {
	names := []string{}
	pending := []error{err}

	for len(pending) > 0 {
		current := pending[0]
		pending = pending[1:]

		if current == nil {
			continue
		}

		errorType := reflect.TypeOf(current)
		for errorType.Kind() == reflect.Pointer {
			errorType = errorType.Elem()
		}

		names = append(names, errorType.Name())

		// The walk collects the name of each error in the chain itself, so it type-asserts rather than call errors.As.
		if multiple, ok := current.(interface{ Unwrap() []error }); ok {
			pending = append(pending, multiple.Unwrap()...)

			continue
		}

		pending = append(pending, errors.Unwrap(current))
	}

	return names
}

// compareVector reports whether a projected result equals the expected value of
// a case.
func compareVector(vectorCase VectorCaseFixture, result any) error {
	actual, err := normalizeVector(result)
	if err != nil {
		return err
	}

	if vectorCase.Compare == "subset" {
		actual = subsetOfVector(vectorCase.Expect, actual)
	}

	if reflect.DeepEqual(vectorCase.Expect, actual) {
		return nil
	}

	return fmt.Errorf("expected %s, and the operation gave %s", describeVector(vectorCase.Expect), describeVector(actual))
}

// describeVector writes neutral data as JSON for a failure message.
func describeVector(value any) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprintf("%#v", value)
	}

	return string(encoded)
}

// normalizeVector converts a projected result to the neutral data that a
// vector file decodes to.
func normalizeVector(result any) (any, error) {
	encoded, err := json.Marshal(result)
	if err != nil {
		return nil, fmt.Errorf("the result %#v is not neutral data: %w", result, err)
	}

	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()

	var normalized any

	// Marshal has no nesting limit and the decoder has one, so Marshal can write
	// JSON that a decode of its own output rejects.
	err = decoder.Decode(&normalized)
	if err != nil {
		return nil, fmt.Errorf("the result %#v is not neutral data: %w", result, err)
	}

	return normalized, nil
}

// subsetOfVector keeps only the keys of the actual result that the expected
// result lists.
func subsetOfVector(expected any, actual any) any {
	expectedMap, expectedOk := expected.(map[string]any)
	actualMap, actualOk := actual.(map[string]any)

	// A list and an empty map compare in full, so an extra element or key still fails.
	if !expectedOk || !actualOk || len(expectedMap) == 0 {
		return actual
	}

	subset := make(map[string]any, len(expectedMap))

	for key, value := range expectedMap {
		if item, ok := actualMap[key]; ok {
			subset[key] = subsetOfVector(value, item)
		}
	}

	return subset
}

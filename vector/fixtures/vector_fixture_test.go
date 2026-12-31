/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package fixtures

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	compareExact     = "exact"
	compareSubset    = "subset"
	subsetCaseID     = "it compares a subset"
	schemeKey        = "scheme"
	portKey          = "port"
	secureScheme     = "https"
	aResult          = "a result"
	missingFixture   = "missing.txt"
	probeOperation   = "message.port"
	failingCaseID    = "it fails"
	throwsVectorName = "EventInvalidEventException"
	plainTextType    = "text/plain"
	fixtureKey       = "fixture"
	fixtureName      = "body.txt"
	httpComponent    = "http"
)

// EventInvalidEventError stands for a framework throwable in the throws tests. A
// vector names the PHP spelling, and THROWABLES.md spells the suffix Error in
// Go, so the name here is what the transform must arrive at.
var errAFailure = errors.New("the operation failed")

type EventInvalidEventError struct{}

func (e EventInvalidEventError) Error() string { return "the service is not the event it names" }

func TestCheckVectorThrowsAcceptsTheNamedThrowable(t *testing.T) {
	t.Parallel()

	err := checkVectorThrows(throwsVectorName, EventInvalidEventError{})
	if err != nil {
		t.Errorf("expected the named throwable to match, and it reported: %v", err)
	}
}

func TestCheckVectorThrowsReadsTheUnwrapChain(t *testing.T) {
	t.Parallel()

	// Every framework throwable is a pointer, so the match must read through one.
	wrapped := fmt.Errorf("the dispatcher failed: %w", &EventInvalidEventError{})

	err := checkVectorThrows(throwsVectorName, wrapped)
	if err != nil {
		t.Errorf("expected a wrapped throwable to match, and it reported: %v", err)
	}
}

func TestCheckVectorThrowsRejectsNoError(t *testing.T) {
	t.Parallel()

	err := checkVectorThrows(throwsVectorName, nil)
	if err == nil {
		t.Fatal("expected an operation that returned no error to fail the case")
	}
}

func TestCheckVectorThrowsRejectsAnotherThrowable(t *testing.T) {
	t.Parallel()

	err := checkVectorThrows(throwsVectorName, errors.New("something else"))
	if err == nil {
		t.Fatal("expected a different error to fail the case")
	}
}

func TestCheckVectorCaseAcceptsAFailureThatACaseExpects(t *testing.T) {
	t.Parallel()

	vectorCase := VectorCaseFixture{ID: failingCaseID, Fails: true}

	defect, err := checkVectorCase(vectorCase, nil, func(any) (any, error) {
		return nil, errors.New("the operation failed")
	})
	if defect != "" || err != nil {
		t.Errorf("expected an expected failure to pass, and it gave defect %q and error %v", defect, err)
	}
}

func TestCheckVectorCaseRejectsASuccessThatACaseExpectsToFail(t *testing.T) {
	t.Parallel()

	vectorCase := VectorCaseFixture{ID: failingCaseID, Fails: true}

	_, err := checkVectorCase(vectorCase, nil, func(any) (any, error) {
		return aResult, nil
	})
	if err == nil {
		t.Fatal("expected a case that names fails to reject a successful operation")
	}
}

func TestCheckVectorCaseRejectsAWrongResult(t *testing.T) {
	t.Parallel()

	vectorCase := VectorCaseFixture{ID: "it compares", Compare: compareExact, Expect: plainTextType}

	_, err := checkVectorCase(vectorCase, nil, func(any) (any, error) {
		return "text/html", nil
	})
	if err == nil {
		t.Fatal("expected a wrong result to fail the case")
	}
}

func TestCheckVectorCaseAcceptsTheExpectedResult(t *testing.T) {
	t.Parallel()

	vectorCase := VectorCaseFixture{ID: "it compares", Compare: compareExact, Expect: plainTextType}

	defect, err := checkVectorCase(vectorCase, nil, func(any) (any, error) {
		return plainTextType, nil
	})
	if defect != "" || err != nil {
		t.Errorf("expected the named result to pass, and it gave defect %q and error %v", defect, err)
	}
}

func TestCompareVectorReadsANumberTheWayAVectorFileDoes(t *testing.T) {
	t.Parallel()

	// Both sides decode with UseNumber, so a number compares as json.Number. A
	// side that decoded without it would never equal the other.
	vectorCase := VectorCaseFixture{ID: "it compares a number", Compare: compareExact, Expect: json.Number("8080")}

	err := compareVector(vectorCase, 8080)
	if err != nil {
		t.Errorf("expected a number to compare equal, and it reported: %v", err)
	}
}

func TestCompareVectorSubsetIgnoresAKeyTheCaseDoesNotName(t *testing.T) {
	t.Parallel()

	vectorCase := VectorCaseFixture{
		ID:      subsetCaseID,
		Compare: compareSubset,
		Expect:  map[string]any{schemeKey: secureScheme},
	}

	err := compareVector(vectorCase, map[string]any{schemeKey: secureScheme, portKey: json.Number("443")})
	if err != nil {
		t.Errorf("expected an unnamed key to be ignored, and it reported: %v", err)
	}
}

func TestCompareVectorSubsetRejectsAWrongValueUnderANamedKey(t *testing.T) {
	t.Parallel()

	vectorCase := VectorCaseFixture{
		ID:      subsetCaseID,
		Compare: compareSubset,
		Expect:  map[string]any{schemeKey: secureScheme},
	}

	err := compareVector(vectorCase, map[string]any{schemeKey: "http", portKey: json.Number("80")})
	if err == nil {
		t.Fatal("expected a wrong value under a named key to fail the case")
	}
}

func TestCompareVectorSubsetRejectsAMissingNamedKey(t *testing.T) {
	t.Parallel()

	vectorCase := VectorCaseFixture{
		ID:      subsetCaseID,
		Compare: compareSubset,
		Expect:  map[string]any{schemeKey: secureScheme},
	}

	err := compareVector(vectorCase, map[string]any{portKey: json.Number("443")})
	if err == nil {
		t.Fatal("expected a missing named key to fail the case")
	}
}

func TestSubsetOfVectorComparesAListInFull(t *testing.T) {
	t.Parallel()

	// A list is compared whole, so an extra element still fails.
	expected := []any{"a"}

	actual, ok := subsetOfVector(expected, []any{"a", "b"}).([]any)
	if !ok {
		t.Fatal("expected the call to return the list it was given")
	}

	if len(actual) != 2 {
		t.Errorf("expected the list to stay whole, and it held %d element(s)", len(actual))
	}
}

func TestResolveFixturesCopiesTheFixtureBesideTheTest(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	fixtureDirectory := filepath.Join(architecture, "component", httpComponent, "fixtures")

	err := os.MkdirAll(fixtureDirectory, 0o750)
	if err != nil {
		t.Fatal(err)
	}

	source := filepath.Join(fixtureDirectory, fixtureName)

	err = os.WriteFile(source, []byte("a body"), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	loader := NewVectorLoaderFixture(architecture, filepath.Join(architecture, "parity.json"))

	resolved, err := loader.ResolveFixtures(httpComponent, map[string]any{fixtureKey: fixtureName}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	path, ok := resolved.(string)
	if !ok {
		t.Fatalf("expected the reference to resolve to a path, and it gave %#v", resolved)
	}

	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if string(contents) != "a body" {
		t.Errorf("expected the copy to hold the fixture, and it held %q", contents)
	}

	// A consumer reads the name of the fixture, and its extension, so the copy
	// carries the name that the vector gave.
	if filepath.Base(path) != fixtureName {
		t.Errorf("expected the copy to carry the name %q, and it carried %q", fixtureName, filepath.Base(path))
	}

	// The copy is fresh, so a test that writes to it leaves the checkout alone.
	if path == source {
		t.Error("expected a copy, and it returned the fixture of the checkout itself")
	}
}

func TestResolveFixturesResolvesAReferenceInsideAListAndAMap(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	fixtureDirectory := filepath.Join(architecture, "component", httpComponent, "fixtures")

	err := os.MkdirAll(fixtureDirectory, 0o750)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(filepath.Join(fixtureDirectory, fixtureName), []byte("a body"), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	loader := NewVectorLoaderFixture(architecture, filepath.Join(architecture, "parity.json"))

	input := map[string]any{
		"files": []any{map[string]any{fixtureKey: fixtureName}},
		"name":  "a name",
	}

	resolved, err := loader.ResolveFixtures(httpComponent, input, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	resolvedMap, ok := resolved.(map[string]any)
	if !ok {
		t.Fatalf("expected a map, and it gave %#v", resolved)
	}

	if resolvedMap["name"] != "a name" {
		t.Errorf("expected the other key to pass through, and it gave %#v", resolvedMap["name"])
	}

	files, ok := resolvedMap["files"].([]any)
	if !ok || len(files) != 1 {
		t.Fatalf("expected one resolved file, and it gave %#v", resolvedMap["files"])
	}

	_, ok = files[0].(string)
	if !ok {
		t.Errorf("expected the reference in the list to resolve to a path, and it gave %#v", files[0])
	}
}

func TestResolveFixturesReportsAFixtureThatIsNotThere(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	loader := NewVectorLoaderFixture(architecture, filepath.Join(architecture, "parity.json"))

	_, err := loader.ResolveFixtures(httpComponent, map[string]any{fixtureKey: missingFixture}, t.TempDir())
	if err == nil {
		t.Fatal("expected a missing fixture to report a failure")
	}
}

func TestResolveFixturesLeavesAValueThatNamesNoFixture(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	loader := NewVectorLoaderFixture(architecture, filepath.Join(architecture, "parity.json"))

	resolved, err := loader.ResolveFixtures(httpComponent, "plain input", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	if resolved != "plain input" {
		t.Errorf("expected the value to pass through, and it gave %#v", resolved)
	}
}

func TestGetCheckoutRevisionReportsNoRevisionOutsideACheckout(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	loader := NewVectorLoaderFixture(architecture, filepath.Join(architecture, "parity.json"))

	revision, ok := loader.GetCheckoutRevision()
	if ok {
		t.Errorf("expected no revision outside a checkout, and it gave %q", revision)
	}
}

func TestGetCheckoutRevisionReadsTheRevisionOfACheckout(t *testing.T) {
	t.Parallel()

	architecture := newGitCheckoutFixture(t)
	loader := NewVectorLoaderFixture(architecture, filepath.Join(architecture, "parity.json"))

	revision, ok := loader.GetCheckoutRevision()
	if !ok {
		t.Fatal("expected the revision of a checkout")
	}

	if len(revision) != 40 {
		t.Errorf("expected a full revision, and it gave %q", revision)
	}
}

func TestGetCheckoutChangesListsAChangeUnderComponent(t *testing.T) {
	t.Parallel()

	architecture := newGitCheckoutFixture(t)
	loader := NewVectorLoaderFixture(architecture, filepath.Join(architecture, "parity.json"))

	changes, err := loader.GetCheckoutChanges()
	if err != nil {
		t.Fatal(err)
	}

	if len(changes) != 0 {
		t.Fatalf("expected a clean checkout to report no change, and it reported %v", changes)
	}

	// A change outside `component` changes no case, so the pathspec leaves it out.
	err = os.WriteFile(filepath.Join(architecture, "README.md"), []byte("a change"), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	changes, err = loader.GetCheckoutChanges()
	if err != nil {
		t.Fatal(err)
	}

	if len(changes) != 0 {
		t.Fatalf("expected a change outside component to be left out, and it reported %v", changes)
	}

	err = os.WriteFile(filepath.Join(architecture, "component", "probe.txt"), []byte("a change"), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	changes, err = loader.GetCheckoutChanges()
	if err != nil {
		t.Fatal(err)
	}

	if len(changes) != 1 {
		t.Fatalf("expected one change under component, and it reported %v", changes)
	}
}

func TestCheckVectorCaseReportsAPanic(t *testing.T) {
	t.Parallel()

	vectorCase := VectorCaseFixture{ID: "it panics", Compare: compareExact, Expect: aResult}

	defect, err := checkVectorCase(vectorCase, nil, func(any) (any, error) {
		panic("the port blew up")
	})
	if err == nil {
		t.Fatalf("expected a panicking operation to fail the case, and it gave defect %q", defect)
	}
}

func TestProvideReadsANumberTheWayCompareVectorDoes(t *testing.T) {
	t.Parallel()

	// A number must decode the same on both sides of the comparison. This reads
	// `expect` through the loader itself, so the loader's own decoding is what
	// the case compares against.
	architecture := t.TempDir()
	vectorDirectory := filepath.Join(architecture, "component", "probe", "vectors")

	err := os.MkdirAll(vectorDirectory, 0o750)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(
		filepath.Join(vectorDirectory, "message.port.json"),
		[]byte(`{"operation":"probe.message.port","cases":[{"id":"it is 8080","expect":8080}]}`),
		0o600,
	)
	if err != nil {
		t.Fatal(err)
	}

	manifestPath := filepath.Join(architecture, "parity.json")

	err = os.WriteFile(manifestPath, []byte(`{"vectors":"abc","components":[],"adapters":{}}`), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	loader := NewVectorLoaderFixture(architecture, manifestPath)

	cases, err := loader.Provide("probe.message.port")
	if err != nil {
		t.Fatal(err)
	}

	if len(cases) != 1 {
		t.Fatalf("expected one case, and it gave %d", len(cases))
	}

	// A file that names no `compare` compares exactly, so a wrong value fails.
	if cases[0].Compare != compareExact {
		t.Errorf("expected the default comparison to be %q, and it gave %q", compareExact, cases[0].Compare)
	}

	err = compareVector(cases[0], 8080)
	if err != nil {
		t.Errorf("expected the number to compare equal, and it reported: %v", err)
	}
}

func TestProvideReportsAVectorFileThatHoldsNoCase(t *testing.T) {
	t.Parallel()

	// A file with no case would run no subtest, so the operation would read as
	// consumed while nothing asserted anything.
	for name, contents := range map[string]string{
		"an empty list": `{"operation":"probe.message.port","cases":[]}`,
		"no cases key":  `{"operation":"probe.message.port"}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			architecture := t.TempDir()
			vectorDirectory := filepath.Join(architecture, "component", "probe", "vectors")

			err := os.MkdirAll(vectorDirectory, 0o750)
			if err != nil {
				t.Fatal(err)
			}

			err = os.WriteFile(filepath.Join(vectorDirectory, "message.port.json"), []byte(contents), 0o600)
			if err != nil {
				t.Fatal(err)
			}

			manifestPath := filepath.Join(architecture, "parity.json")

			err = os.WriteFile(manifestPath, []byte(`{"vectors":"abc","components":[],"adapters":{}}`), 0o600)
			if err != nil {
				t.Fatal(err)
			}

			_, err = NewVectorLoaderFixture(architecture, manifestPath).Provide("probe.message.port")
			if !errors.Is(err, ErrNoCases) {
				t.Errorf("expected ErrNoCases, and it gave %v", err)
			}
		})
	}
}

func TestProvideMarksACaseOfADeclaredComponent(t *testing.T) {
	t.Parallel()

	// `Declared` is what sends a failure to the failure path instead of the gap
	// path, so the manifest has to reach the case.
	architecture := t.TempDir()
	vectorDirectory := filepath.Join(architecture, "component", "probe", "vectors")

	err := os.MkdirAll(vectorDirectory, 0o750)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(filepath.Join(vectorDirectory, "message.port.json"), []byte(`{"operation":"probe.message.port","cases":[{"id":"it is 8080","expect":8080}]}`), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	manifestPath := filepath.Join(architecture, "parity.json")

	err = os.WriteFile(manifestPath, []byte(`{"vectors":"abc","components":["probe"],"adapters":{}}`), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	cases, err := NewVectorLoaderFixture(architecture, manifestPath).Provide("probe.message.port")
	if err != nil {
		t.Fatal(err)
	}

	if len(cases) != 1 || cases[0].Declared != true {
		t.Fatalf("expected Declared to be true, and it gave %#v", cases)
	}
}

func TestProvideLeavesACaseOfAnUndeclaredComponentUnmarked(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	vectorDirectory := filepath.Join(architecture, "component", "probe", "vectors")

	err := os.MkdirAll(vectorDirectory, 0o750)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(filepath.Join(vectorDirectory, "message.port.json"), []byte(`{"operation":"probe.message.port","cases":[{"id":"it is 8080","expect":8080}]}`), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	manifestPath := filepath.Join(architecture, "parity.json")

	err = os.WriteFile(manifestPath, []byte(`{"vectors":"abc","components":[],"adapters":{}}`), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	cases, err := NewVectorLoaderFixture(architecture, manifestPath).Provide("probe.message.port")
	if err != nil {
		t.Fatal(err)
	}

	if len(cases) != 1 || cases[0].Declared != false {
		t.Fatalf("expected Declared to be false, and it gave %#v", cases)
	}
}

func TestCheckVectorCaseReportsAConsumerDefect(t *testing.T) {
	t.Parallel()

	// A consumer defect is the test misreading the vector, not a result of the
	// operation, so it is reported rather than compared.
	vectorCase := VectorCaseFixture{ID: "it misreads", Compare: compareExact, Expect: aResult}

	defect, err := checkVectorCase(vectorCase, nil, func(any) (any, error) {
		panic(consumerDefect{message: "the test maps no value to the case name"})
	})
	if err != nil {
		t.Fatalf("expected no failure of the operation, and it reported: %v", err)
	}

	if defect == "" {
		t.Fatal("expected the defect of the test to be reported")
	}
}

func TestCheckVectorThrowsReadsAJoinedError(t *testing.T) {
	t.Parallel()

	joined := errors.Join(errors.New("another failure"), &EventInvalidEventError{})

	err := checkVectorThrows(throwsVectorName, joined)
	if err != nil {
		t.Errorf("expected a joined throwable to match, and it reported: %v", err)
	}
}

func TestOutcomeOfVectorCasePassesWhenNothingFailed(t *testing.T) {
	t.Parallel()

	outcome, failure := outcomeOfVectorCase(true, "", nil)
	if outcome != vectorCasePasses || failure != nil {
		t.Errorf("expected a pass, and it gave outcome %d and failure %v", outcome, failure)
	}
}

func TestOutcomeOfVectorCaseFailsADeclaredComponent(t *testing.T) {
	t.Parallel()

	// This is the rule the manifest exists for: a declared component fails.
	outcome, failure := outcomeOfVectorCase(true, "", errors.New("the case failed"))
	if outcome != vectorCaseFails {
		t.Errorf("expected a declared component to fail, and it gave outcome %d", outcome)
	}

	if failure == nil {
		t.Error("expected the failure to be reported with the outcome")
	}
}

func TestOutcomeOfVectorCaseReportsAGapForAnUndeclaredComponent(t *testing.T) {
	t.Parallel()

	outcome, failure := outcomeOfVectorCase(false, "", errors.New("the case failed"))
	if outcome != vectorCaseIsAGap {
		t.Errorf("expected an undeclared component to report a gap, and it gave outcome %d", outcome)
	}

	if failure == nil {
		t.Error("expected the failure to be reported with the gap")
	}
}

func TestOutcomeOfVectorCaseReportsADefectOfTheTestItself(t *testing.T) {
	t.Parallel()

	outcome, failure := outcomeOfVectorCase(true, "the test maps no value", nil)
	if outcome != vectorCaseFails {
		t.Errorf("expected a defect of the test to fail a declared component, and it gave outcome %d", outcome)
	}

	if failure == nil {
		t.Fatal("expected the defect to be reported as the failure")
	}

	if !strings.Contains(failure.Error(), "the test itself failed") {
		t.Errorf("expected the failure to name the defect of the test, and it said %q", failure)
	}
}

// newGitCheckoutFixture makes a git checkout that holds a component directory,
// and returns its path.
func newGitCheckoutFixture(t *testing.T) string {
	t.Helper()

	directory := t.TempDir()

	err := os.MkdirAll(filepath.Join(directory, "component"), 0o750)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(filepath.Join(directory, "component", "keep.txt"), []byte("a file"), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	loader := NewVectorLoaderFixture(directory, filepath.Join(directory, "parity.json"))

	for _, arguments := range [][]string{
		{"init"},
		{"config", "user.email", "test@example.com"},
		{"config", "user.name", "test"},
		{"add", "."},
		{"commit", "-m", "a commit"},
	} {
		_, err = loader.runGit(arguments...)
		if err != nil {
			t.Fatalf("cannot prepare the checkout with git %v: %v", arguments, err)
		}
	}

	return directory
}

// recoverConsumerDefect runs a function and returns the defect it panics with.
func recoverConsumerDefect(t *testing.T, call func()) consumerDefect {
	t.Helper()

	var defect consumerDefect

	func() {
		defer func() {
			recovered := recover()

			value, ok := recovered.(consumerDefect)
			if !ok {
				t.Errorf("expected a consumer defect, and it panicked with %#v", recovered)

				return
			}

			defect = value
		}()

		call()
	}()

	return defect
}

func TestVectorStringReportsAnInputThatIsNoString(t *testing.T) {
	t.Parallel()

	defect := recoverConsumerDefect(t, func() { VectorString(42) })
	if !strings.Contains(defect.message, "is not a string") {
		t.Errorf("expected the defect to name the type, and it said %q", defect.message)
	}
}

func TestVectorIntReportsAnInputThatIsNoNumber(t *testing.T) {
	t.Parallel()

	defect := recoverConsumerDefect(t, func() { VectorInt("8080") })
	if !strings.Contains(defect.message, "is not a number") {
		t.Errorf("expected the defect to name the type, and it said %q", defect.message)
	}
}

func TestVectorIntReportsANumberThatIsNoInteger(t *testing.T) {
	t.Parallel()

	defect := recoverConsumerDefect(t, func() { VectorInt(json.Number("1.5")) })
	if !strings.Contains(defect.message, "is not an integer") {
		t.Errorf("expected the defect to name the value, and it said %q", defect.message)
	}
}

func TestVectorIntReadsAWholeNumber(t *testing.T) {
	t.Parallel()

	if value := VectorInt(json.Number("8080")); value != 8080 {
		t.Errorf("expected 8080, and it gave %d", value)
	}
}

func TestVectorLookupReportsANameTheTestDoesNotMap(t *testing.T) {
	t.Parallel()

	defect := recoverConsumerDefect(t, func() { VectorLookup(map[string]int{"a": 1}, "b") })
	if !strings.Contains(defect.message, "maps no value to the case name") {
		t.Errorf("expected the defect to name the case, and it said %q", defect.message)
	}
}

func TestVectorLookupReadsAMappedName(t *testing.T) {
	t.Parallel()

	if value := VectorLookup(map[string]int{"a": 1}, "a"); value != 1 {
		t.Errorf("expected 1, and it gave %d", value)
	}
}

func TestProvideReportsAnOperationWithNoVectorFile(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	loader := NewVectorLoaderFixture(architecture, filepath.Join(architecture, "parity.json"))

	_, err := loader.Provide("probe.message.missing")
	if !errors.Is(err, ErrNoVectors) {
		t.Errorf("expected ErrNoVectors, and it gave %v", err)
	}
}

// This test sets the environment, so it cannot run in parallel.
func TestNewVectorLoaderFixtureFromEnvironmentNeedsACheckout(t *testing.T) {
	architecture := t.TempDir()

	for name, path := range map[string]string{
		"no path":        "",
		"no component":   architecture,
		"path not there": filepath.Join(architecture, "missing"),
		"component is a file": func() string {
			directory := t.TempDir()

			err := os.WriteFile(filepath.Join(directory, "component"), []byte("not a directory"), 0o600)
			if err != nil {
				t.Fatal(err)
			}

			return directory
		}(),
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv(PathVariable, path)

			_, err := NewVectorLoaderFixtureFromEnvironment()
			if !errors.Is(err, ErrNoArchitectureCheckout) {
				t.Errorf("expected ErrNoArchitectureCheckout, and it gave %v", err)
			}
		})
	}
}

// This test sets the environment, so it cannot run in parallel.
func TestNewVectorLoaderFixtureFromEnvironmentReadsACheckout(t *testing.T) {
	architecture := t.TempDir()

	vectorDirectory := filepath.Join(architecture, "component", "probe", "vectors")

	err := os.MkdirAll(vectorDirectory, 0o750)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(
		filepath.Join(vectorDirectory, "message.port.json"),
		[]byte(`{"operation":"probe.message.port","cases":[{"id":"it is 8080","expect":8080}]}`),
		0o600,
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Setenv(PathVariable, architecture)

	loader, err := NewVectorLoaderFixtureFromEnvironment()
	if err != nil {
		t.Fatal(err)
	}

	if loader == nil {
		t.Fatal("expected a loader for a checkout that holds a component directory")
	}

	if GetRepositoryPath() == "" {
		t.Error("expected the repository that holds the manifest to be found")
	}

	// The loader reads the checkout the variable names. Only that checkout holds
	// this vector file, so finding it tells the named checkout from any other.
	cases, err := loader.Provide("probe.message.port")
	if err != nil {
		t.Fatalf("expected the loader to read the named checkout, and it gave %v", err)
	}

	if len(cases) != 1 {
		t.Errorf("expected the case of the named checkout, and it gave %#v", cases)
	}
}

func TestCheckVectorCaseDispatchesACaseThatNamesAThrowable(t *testing.T) {
	t.Parallel()

	vectorCase := VectorCaseFixture{ID: "it throws", Compare: compareExact, Throws: throwsVectorName}

	defect, err := checkVectorCase(vectorCase, nil, func(any) (any, error) {
		return nil, &EventInvalidEventError{}
	})
	if defect != "" || err != nil {
		t.Errorf("expected the named throwable to pass, and it gave defect %q and error %v", defect, err)
	}

	// A case that names a throwable compares no result, so an operation that
	// returns one without failing must still fail the case.
	_, err = checkVectorCase(vectorCase, nil, func(any) (any, error) {
		return aResult, nil
	})
	if err == nil {
		t.Fatal("expected an operation that threw nothing to fail a case that names a throwable")
	}
}

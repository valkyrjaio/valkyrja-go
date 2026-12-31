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
	"testing"
)

const (
	compareExact     = "exact"
	compareSubset    = "subset"
	subsetCaseID     = "it compares a subset"
	schemeKey        = "scheme"
	portKey          = "port"
	secureScheme     = "https"
	throwsVectorName = "EventInvalidEventException"
	plainTextType    = "text/plain"
	fixtureKey       = "fixture"
	fixtureName      = "body.txt"
	httpComponent    = "http"
)

// EventInvalidEventError stands for a framework throwable in the throws tests. A
// vector names the PHP spelling, and THROWABLES.md spells the suffix Error in
// Go, so the name here is what the transform must arrive at.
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

	vectorCase := VectorCaseFixture{ID: "it fails", Fails: true}

	defect, err := checkVectorCase(vectorCase, nil, func(any) (any, error) {
		return nil, errors.New("the operation failed")
	})
	if defect != "" || err != nil {
		t.Errorf("expected an expected failure to pass, and it gave defect %q and error %v", defect, err)
	}
}

func TestCheckVectorCaseRejectsASuccessThatACaseExpectsToFail(t *testing.T) {
	t.Parallel()

	vectorCase := VectorCaseFixture{ID: "it fails", Fails: true}

	_, err := checkVectorCase(vectorCase, nil, func(any) (any, error) {
		return "a result", nil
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

	_, err := loader.ResolveFixtures(httpComponent, map[string]any{fixtureKey: "missing.txt"}, t.TempDir())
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

	vectorCase := VectorCaseFixture{ID: "it panics", Compare: compareExact, Expect: "a result"}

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

	err = compareVector(cases[0], 8080)
	if err != nil {
		t.Errorf("expected the number to compare equal, and it reported: %v", err)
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

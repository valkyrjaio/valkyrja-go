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
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// errNoSpace stands in for the failure a full filesystem reports.
var errNoSpace = errors.New("no space left on device")

// newManifestFixture writes a manifest and returns a loader that reads it.
func newManifestFixture(t *testing.T, architecture string) *VectorLoaderFixture {
	t.Helper()

	manifestPath := filepath.Join(architecture, "parity.json")

	err := os.WriteFile(manifestPath, []byte(`{"vectors":"abc","components":[]}`), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	return NewVectorLoaderFixture(architecture, manifestPath)
}

// newVectorFileFixture writes the one vector file that these tests read.
func newVectorFileFixture(t *testing.T, architecture string, contents string) {
	t.Helper()

	directory := filepath.Join(architecture, "component", "probe", "vectors")

	err := os.MkdirAll(directory, 0o750)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(filepath.Join(directory, probeOperation+".json"), []byte(contents), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

func TestReadJSONReportsAFileItCannotRead(t *testing.T) {
	t.Parallel()

	var target map[string]any

	err := readJSON(filepath.Join(t.TempDir(), "missing.json"), &target)
	if err == nil || !strings.Contains(err.Error(), "cannot read") {
		t.Errorf("expected a read failure, and it gave %v", err)
	}
}

func TestReadJSONReportsAFileItCannotDecode(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "broken.json")

	err := os.WriteFile(path, []byte("{not json"), 0o600)
	if err != nil {
		t.Fatal(err)
	}

	var target map[string]any

	err = readJSON(path, &target)
	if err == nil || !strings.Contains(err.Error(), "cannot decode") {
		t.Errorf("expected a decode failure, and it gave %v", err)
	}
}

func TestProvideReportsAVectorFileItCannotDecode(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	newVectorFileFixture(t, architecture, "{not json")

	loader := newManifestFixture(t, architecture)

	_, err := loader.Provide("probe.message.port")
	if err == nil || !strings.Contains(err.Error(), "cannot decode") {
		t.Errorf("expected a decode failure, and it gave %v", err)
	}
}

func TestProvideReportsAManifestItCannotRead(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	newVectorFileFixture(t, architecture,
		`{"operation":"probe.message.port","cases":[{"id":"a","expect":1}]}`)

	loader := NewVectorLoaderFixture(architecture, filepath.Join(architecture, "missing.json"))

	_, err := loader.Provide("probe.message.port")
	if err == nil || !strings.Contains(err.Error(), "cannot read") {
		t.Errorf("expected a manifest read failure, and it gave %v", err)
	}
}

func TestGetPinnedRevisionReportsAManifestItCannotRead(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	loader := NewVectorLoaderFixture(architecture, filepath.Join(architecture, "missing.json"))

	_, err := loader.GetPinnedRevision()
	if err == nil {
		t.Error("expected a failure for a manifest that is not there")
	}
}

func TestGetDeclaredComponentsReportsAManifestItCannotRead(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	loader := NewVectorLoaderFixture(architecture, filepath.Join(architecture, "missing.json"))

	_, err := loader.GetDeclaredComponents()
	if err == nil {
		t.Error("expected a failure for a manifest that is not there")
	}
}

func TestGetKnownComponentsReportsACheckoutPathThatIsNoPattern(t *testing.T) {
	t.Parallel()

	// The checkout path becomes part of a glob, so a path that is no pattern
	// cannot be listed.
	loader := NewVectorLoaderFixture(filepath.Join(t.TempDir(), "["), "")

	_, err := loader.GetKnownComponents()
	if err == nil || !strings.Contains(err.Error(), "cannot list the components") {
		t.Errorf("expected a listing failure, and it gave %v", err)
	}
}

func TestGetKnownComponentsListsEveryComponentThatHoldsVectors(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	newVectorFileFixture(t, architecture,
		`{"operation":"probe.message.port","cases":[{"id":"a","expect":1}]}`)

	loader := newManifestFixture(t, architecture)

	components, err := loader.GetKnownComponents()
	if err != nil {
		t.Fatal(err)
	}

	if len(components) != 1 || components[0] != "probe" {
		t.Errorf("expected the one component that holds vectors, and it gave %v", components)
	}
}

func TestGetOperationsReportsAComponentNameThatIsNoPattern(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	loader := newManifestFixture(t, architecture)

	// The component becomes part of a glob, so a name that is no pattern cannot
	// be listed.
	_, err := loader.GetOperations("[")
	if err == nil || !strings.Contains(err.Error(), "cannot list the vectors of") {
		t.Errorf("expected a listing failure, and it gave %v", err)
	}
}

func TestGetOperationsReportsAVectorFileItCannotDecode(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	newVectorFileFixture(t, architecture, "{not json")

	loader := newManifestFixture(t, architecture)

	_, err := loader.GetOperations("probe")
	if err == nil || !strings.Contains(err.Error(), "cannot decode") {
		t.Errorf("expected a decode failure, and it gave %v", err)
	}
}

func TestGetOperationsReadsEveryVectorFileOfAComponent(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	newVectorFileFixture(t, architecture,
		`{"operation":"probe.message.port","cases":[{"id":"a","expect":1}]}`)

	loader := newManifestFixture(t, architecture)

	operations, err := loader.GetOperations("probe")
	if err != nil {
		t.Fatal(err)
	}

	if len(operations) != 1 || operations[0] != "probe.message.port" {
		t.Errorf("expected the one operation of the component, and it gave %v", operations)
	}
}

func TestGetCheckoutRevisionReportsACheckoutWithNoCommit(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	loader := NewVectorLoaderFixture(architecture, filepath.Join(architecture, "parity.json"))

	// A repository with no commit has a top level and no HEAD revision.
	_, err := loader.runGit("init")
	if err != nil {
		t.Fatal(err)
	}

	revision, ok := loader.GetCheckoutRevision()
	if ok {
		t.Errorf("expected no revision before the first commit, and it gave %q", revision)
	}
}

func TestResolveFixturesReportsAFixtureNestedInAMap(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	loader := NewVectorLoaderFixture(architecture, filepath.Join(architecture, "parity.json"))

	_, err := loader.ResolveFixtures(
		httpComponent,
		map[string]any{"body": map[string]any{fixtureKey: missingFixture}},
		t.TempDir(),
	)
	if err == nil {
		t.Error("expected the failure of a nested fixture to be reported")
	}
}

func TestResolveFixturesReportsAFixtureNestedInAList(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	loader := NewVectorLoaderFixture(architecture, filepath.Join(architecture, "parity.json"))

	_, err := loader.ResolveFixtures(
		httpComponent,
		[]any{map[string]any{fixtureKey: missingFixture}},
		t.TempDir(),
	)
	if err == nil {
		t.Error("expected the failure of a fixture in a list to be reported")
	}
}

func TestCopyFixtureReportsADirectoryItCannotCreate(t *testing.T) {
	t.Parallel()

	architecture := t.TempDir()
	loader := NewVectorLoaderFixture(architecture, filepath.Join(architecture, "parity.json"))

	// A directory that is not there holds no temporary directory for the copy.
	_, err := loader.copyFixture(httpComponent, "body.txt", filepath.Join(t.TempDir(), "missing"))
	if err == nil || !strings.Contains(err.Error(), "cannot create a directory for the fixture") {
		t.Errorf("expected a directory failure, and it gave %v", err)
	}
}

func TestCompareVectorReportsAResultItCannotNormalize(t *testing.T) {
	t.Parallel()

	vectorCase := VectorCaseFixture{ID: "it cannot normalize", Compare: compareExact, Expect: aResult}

	err := compareVector(vectorCase, make(chan int))
	if err == nil || !strings.Contains(err.Error(), "not neutral data") {
		t.Errorf("expected a normalization failure, and it gave %v", err)
	}
}

func TestDescribeVectorFallsBackForAValueItCannotEncode(t *testing.T) {
	t.Parallel()

	// A failure message must still name the value, so an unencodable one falls
	// back to the Go spelling rather than print nothing.
	described := describeVector(make(chan int))
	if !strings.Contains(described, "chan int") {
		t.Errorf("expected the Go spelling of the value, and it gave %q", described)
	}
}

func TestNormalizeVectorReportsANumberThatIsNoNumber(t *testing.T) {
	t.Parallel()

	_, err := normalizeVector(json.Number("not a number"))
	if err == nil || !strings.Contains(err.Error(), "not neutral data") {
		t.Errorf("expected a normalization failure, and it gave %v", err)
	}
}

func TestCheckVectorCaseReportsAnErrorACaseDoesNotExpect(t *testing.T) {
	t.Parallel()

	vectorCase := VectorCaseFixture{ID: "it fails unexpectedly", Compare: compareExact, Expect: aResult}

	_, err := checkVectorCase(vectorCase, nil, func(any) (any, error) {
		return nil, errAFailure
	})
	if err == nil || !strings.Contains(err.Error(), "the operation returned an error") {
		t.Errorf("expected the unexpected error to be reported, and it gave %v", err)
	}
}

func TestCopyFixtureReportsAWriteThatFails(t *testing.T) {
	// A full, read-only or failing filesystem is what fails the write, and no
	// input reaches that failure, so the test replaces the write itself. It
	// therefore does not run in parallel with another test of the copy.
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

	original := writeFixtureFile
	t.Cleanup(func() { writeFixtureFile = original })

	var mode os.FileMode

	writeFixtureFile = func(_ string, _ []byte, written os.FileMode) error {
		mode = written

		return errNoSpace
	}

	loader := NewVectorLoaderFixture(architecture, filepath.Join(architecture, "parity.json"))

	_, err = loader.copyFixture(httpComponent, fixtureName, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "cannot copy the fixture") {
		t.Errorf("expected the failed write to be reported, and it gave %v", err)
	}

	if !errors.Is(err, errNoSpace) {
		t.Errorf("expected the write failure to be wrapped, and it gave %v", err)
	}

	// gosec reads the mode of a write it can resolve, and it resolves no call
	// through a variable, so the mode is asserted here in its place.
	if mode != 0o600 {
		t.Errorf("expected the copy to be written with mode 0600, and it used %v", mode)
	}
}

func TestNormalizeVectorReportsAResultTheDecoderRejects(t *testing.T) {
	t.Parallel()

	// Marshal has no nesting limit and the decoder has one, so a result nested
	// past that limit encodes and then fails to decode.
	var deep any = "leaf"

	for range 20000 {
		deep = []any{deep}
	}

	normalized, err := normalizeVector(deep)
	if err == nil {
		t.Fatalf("expected the rejected result to be reported, and it gave %#v", normalized)
	}

	if !strings.Contains(err.Error(), "not neutral data") {
		t.Errorf("expected the failure to name the result, and it gave %v", err)
	}
}

func TestGetCheckoutRevisionReportsACheckoutNestedInAnotherRepository(t *testing.T) {
	t.Parallel()

	// A copy of the vectors inside another repository has that repository's top
	// level, so its revision belongs to that repository and not to the vectors.
	outer := newGitCheckoutFixture(t)
	nested := filepath.Join(outer, "architecture")

	err := os.MkdirAll(filepath.Join(nested, "component"), 0o750)
	if err != nil {
		t.Fatal(err)
	}

	loader := NewVectorLoaderFixture(nested, filepath.Join(nested, "parity.json"))

	revision, ok := loader.GetCheckoutRevision()
	if ok {
		t.Errorf("expected no revision for a directory inside another repository, and it gave %q", revision)
	}
}

func TestGetCheckoutRevisionReadsACheckoutReachedThroughASymbolicLink(t *testing.T) {
	t.Parallel()

	// Git reports the resolved top level, so a path that reaches the checkout
	// through a link still names the same checkout.
	checkout := newGitCheckoutFixture(t)
	link := filepath.Join(t.TempDir(), "link")

	err := os.Symlink(checkout, link)
	if err != nil {
		t.Fatal(err)
	}

	loader := NewVectorLoaderFixture(link, filepath.Join(link, "parity.json"))

	revision, ok := loader.GetCheckoutRevision()
	if !ok {
		t.Error("expected the revision of the checkout the link names")
	}

	if ok && len(revision) == 0 {
		t.Error("expected the revision to name a commit")
	}
}

func TestIsSamePathReportsAPathThatCannotBeResolved(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()
	missing := filepath.Join(directory, "missing")

	// Each operand of the comparison answers for itself, so an unresolved path on
	// either side reports no match.
	if isSamePath(missing, directory) {
		t.Error("expected no match where the first path cannot be resolved")
	}

	if isSamePath(directory, missing) {
		t.Error("expected no match where the second path cannot be resolved")
	}

	if isSamePath(missing, missing) {
		t.Error("expected no match where neither path can be resolved")
	}
}

func TestIsSamePathComparesTwoResolvedPaths(t *testing.T) {
	t.Parallel()

	first := t.TempDir()
	second := t.TempDir()

	if isSamePath(first, second) {
		t.Error("expected two different directories not to match")
	}

	if !isSamePath(first, first) {
		t.Error("expected a directory to match itself")
	}

	link := filepath.Join(t.TempDir(), "link")

	err := os.Symlink(first, link)
	if err != nil {
		t.Fatal(err)
	}

	if !isSamePath(link, first) {
		t.Error("expected a link and its target to match once resolved")
	}
}

func TestOutcomeOfVectorCaseFailsADefectOfAnUndeclaredComponent(t *testing.T) {
	t.Parallel()

	// A gap is what the port has not built. A defect of the test is not a gap, so
	// it fails even where the manifest declares nothing.
	outcome, failure := outcomeOfVectorCase(false, "the test maps no value", nil)
	if outcome != vectorCaseFails {
		t.Errorf("expected a defect of the test to fail an undeclared component, and it gave outcome %d", outcome)
	}

	if failure == nil || !strings.Contains(failure.Error(), "the test itself failed") {
		t.Errorf("expected the failure to name the defect of the test, and it gave %v", failure)
	}
}

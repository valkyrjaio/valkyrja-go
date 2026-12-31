/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package fixtures

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// vectorTestDoubleFixture records what the harness reports. `Fatal`, `Fatalf`
// and `Skip` end the flow the way the methods of `*testing.T` do, so the harness
// runs against the double exactly as it runs against a test.
type vectorTestDoubleFixture struct {
	temporaryDirectory string
	fatal              string
	skip               string
	stopped            bool
}

// vectorTestStopFixture is what the double panics with to end the flow.
type vectorTestStopFixture struct{}

func (d *vectorTestDoubleFixture) Helper() {}

func (d *vectorTestDoubleFixture) TempDir() string { return d.temporaryDirectory }

func (d *vectorTestDoubleFixture) Fatal(arguments ...any) {
	d.fatal = fmt.Sprint(arguments...)
	d.stopped = true

	panic(vectorTestStopFixture{})
}

func (d *vectorTestDoubleFixture) Fatalf(format string, arguments ...any) {
	d.fatal = fmt.Sprintf(format, arguments...)
	d.stopped = true

	panic(vectorTestStopFixture{})
}

func (d *vectorTestDoubleFixture) Skip(arguments ...any) {
	d.skip = fmt.Sprint(arguments...)
	d.stopped = true

	panic(vectorTestStopFixture{})
}

// runWithDouble runs a call against a double, and recovers the stop that `Fatal`
// and `Skip` raise.
func runWithDouble(t *testing.T, call func()) {
	t.Helper()

	defer func() {
		recovered := recover()
		if recovered == nil {
			return
		}

		if _, ok := recovered.(vectorTestStopFixture); !ok {
			panic(recovered)
		}
	}()

	call()
}

func TestRunVectorCaseFailsADeclaredComponent(t *testing.T) {
	t.Parallel()

	double := &vectorTestDoubleFixture{temporaryDirectory: t.TempDir()}
	loader := NewVectorLoaderFixture(t.TempDir(), "")
	vectorCase := VectorCaseFixture{ID: failingCaseID, Compare: compareExact, Expect: aResult, Declared: true}

	runWithDouble(t, func() {
		runVectorCase(double, loader, vectorCase, func(any) (any, error) { return "another result", nil })
	})

	if !double.stopped || double.fatal == "" {
		t.Fatalf("expected a failure, and it recorded fatal %q and skip %q", double.fatal, double.skip)
	}

	if double.skip != "" {
		t.Errorf("expected no gap for a declared component, and it recorded %q", double.skip)
	}
}

func TestRunVectorCaseReportsAGapForAnUndeclaredComponent(t *testing.T) {
	t.Parallel()

	double := &vectorTestDoubleFixture{temporaryDirectory: t.TempDir()}
	loader := NewVectorLoaderFixture(t.TempDir(), "")
	vectorCase := VectorCaseFixture{ID: "it is a gap", Compare: compareExact, Expect: aResult}

	runWithDouble(t, func() {
		runVectorCase(double, loader, vectorCase, func(any) (any, error) { return "another result", nil })
	})

	if !strings.Contains(double.skip, "Gap: parity.json does not declare this component.") {
		t.Errorf("expected the gap to name the manifest, and it recorded %q", double.skip)
	}

	if double.fatal != "" {
		t.Errorf("expected no failure for an undeclared component, and it recorded %q", double.fatal)
	}
}

func TestRunVectorCasePassesWithoutReporting(t *testing.T) {
	t.Parallel()

	double := &vectorTestDoubleFixture{temporaryDirectory: t.TempDir()}
	loader := NewVectorLoaderFixture(t.TempDir(), "")
	vectorCase := VectorCaseFixture{ID: "it passes", Compare: compareExact, Expect: aResult, Declared: true}

	runWithDouble(t, func() {
		runVectorCase(double, loader, vectorCase, func(any) (any, error) { return aResult, nil })
	})

	if double.stopped || double.fatal != "" || double.skip != "" {
		t.Errorf("expected no report, and it recorded fatal %q and skip %q", double.fatal, double.skip)
	}
}

func TestRunVectorCaseReportsAnOutcomeTheHarnessDoesNotHandle(t *testing.T) {
	t.Parallel()

	// The switch has a default so that an outcome added later cannot pass a case
	// in silence, so the test fabricates an outcome that no branch handles.
	double := &vectorTestDoubleFixture{temporaryDirectory: t.TempDir()}

	runWithDouble(t, func() {
		reportVectorOutcome(double, vectorCaseOutcome(99), errors.New("the case failed"))
	})

	if !strings.Contains(double.fatal, "does not handle the outcome") {
		t.Errorf("expected the unhandled outcome to be reported, and it recorded %q", double.fatal)
	}
}

func TestRunVectorCaseReportsAFixtureItCannotResolve(t *testing.T) {
	t.Parallel()

	double := &vectorTestDoubleFixture{temporaryDirectory: t.TempDir()}
	loader := NewVectorLoaderFixture(t.TempDir(), "")
	vectorCase := VectorCaseFixture{
		ID:        "it cannot resolve",
		Component: "probe",
		Input:     map[string]any{fixtureKey: missingFixture},
		Compare:   compareExact,
	}

	runWithDouble(t, func() {
		runVectorCase(double, loader, vectorCase, func(any) (any, error) { return aResult, nil })
	})

	if !strings.Contains(double.fatal, "cannot copy the fixture") {
		t.Errorf("expected the unresolved fixture to be reported, and it recorded %q", double.fatal)
	}
}

func TestProvideVectorsReportsNoCheckout(t *testing.T) {
	double := &vectorTestDoubleFixture{temporaryDirectory: t.TempDir()}

	t.Setenv(PathVariable, "")

	runWithDouble(t, func() { provideVectors(double, "probe.message.port") })

	if !strings.Contains(double.fatal, "architecture checkout") {
		t.Errorf("expected the missing checkout to be reported, and it recorded %q", double.fatal)
	}
}

func TestProvideVectorsReportsAnOperationWithNoVectorFile(t *testing.T) {
	architecture := t.TempDir()

	err := os.MkdirAll(filepath.Join(architecture, "component"), 0o750)
	if err != nil {
		t.Fatal(err)
	}

	double := &vectorTestDoubleFixture{temporaryDirectory: t.TempDir()}

	t.Setenv(PathVariable, architecture)

	runWithDouble(t, func() { provideVectors(double, "probe.message.missing") })

	if !strings.Contains(double.fatal, "no vectors exist for the operation") {
		t.Errorf("expected the missing vector file to be reported, and it recorded %q", double.fatal)
	}
}

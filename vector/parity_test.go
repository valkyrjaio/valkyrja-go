/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package vector_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/valkyrjaio/valkyrja-go/v26/vector/fixtures"
)

// consumerPattern finds each operation id that a test passes to RunVectors.
var consumerPattern = regexp.MustCompile(`RunVectors\(\s*\w+,\s*"([^"]+)"`)

func newLoader(t *testing.T) *fixtures.VectorLoaderFixture {
	t.Helper()

	loader, err := fixtures.NewVectorLoaderFixtureFromEnvironment()
	if err != nil {
		t.Fatal(err)
	}

	return loader
}

func getConsumedOperations(t *testing.T) []string {
	t.Helper()

	operations := []string{}

	err := filepath.WalkDir(fixtures.GetRepositoryPath(), func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() && (entry.Name() == ".git" || entry.Name() == ".worktrees") {
			return filepath.SkipDir
		}

		if entry.IsDir() || !strings.HasSuffix(entry.Name(), "_test.go") {
			return nil
		}

		contents, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		for _, match := range consumerPattern.FindAllStringSubmatch(string(contents), -1) {
			operations = append(operations, match[1])
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	return operations
}

// isContinuousIntegration reports whether the tests run in CI. A local run may
// point at a plain copy of the checkout, which carries no revision to compare.
// CI clones at the pin, so a skip there would report a pin that nothing checked.
func isContinuousIntegration() bool {
	return os.Getenv("CI") != ""
}

func TestTheCheckoutIsAtThePinnedRevision(t *testing.T) {
	t.Parallel()

	loader := newLoader(t)

	revision, ok := loader.GetCheckoutRevision()
	if !ok {
		if isContinuousIntegration() {
			t.Fatal("Git reported no revision for the architecture checkout, so CI cannot check the pin.")
		}

		t.Skip("Git reported no revision for the architecture checkout, so the pin cannot be compared.")
	}

	pinned, err := loader.GetPinnedRevision()
	if err != nil {
		t.Fatal(err)
	}

	if revision != pinned {
		t.Errorf("The architecture checkout is at %s and parity.json pins %s, so the vectors may differ from CI.", revision, pinned)
	}

	changes, err := loader.GetCheckoutChanges()
	if err != nil {
		t.Fatal(err)
	}

	if len(changes) > 0 {
		t.Errorf("The architecture checkout has local changes, so the vectors may differ from CI: %s", strings.Join(changes, ", "))
	}
}

func TestManifestDeclaresOnlyKnownComponents(t *testing.T) {
	t.Parallel()

	loader := newLoader(t)

	declared, err := loader.GetDeclaredComponents()
	if err != nil {
		t.Fatal(err)
	}

	known, err := loader.GetKnownComponents()
	if err != nil {
		t.Fatal(err)
	}

	unknown := []string{}

	for _, component := range declared {
		if !slices.Contains(known, component) {
			unknown = append(unknown, component)
		}
	}

	if len(unknown) > 0 {
		t.Errorf("No vectors exist for: %s", strings.Join(unknown, ", "))
	}
}

func TestEveryOperationHasAConsumer(t *testing.T) {
	t.Parallel()

	loader := newLoader(t)

	known, err := loader.GetKnownComponents()
	if err != nil {
		t.Fatal(err)
	}

	declared, err := loader.GetDeclaredComponents()
	if err != nil {
		t.Fatal(err)
	}

	consumed := getConsumedOperations(t)

	for _, component := range known {
		t.Run(component, func(t *testing.T) {
			t.Parallel()

			operations, err := loader.GetOperations(component)
			if err != nil {
				t.Fatal(err)
			}

			missing := []string{}

			for _, operation := range operations {
				if !slices.Contains(consumed, operation) {
					missing = append(missing, operation)
				}
			}

			if !slices.Contains(declared, component) {
				t.Skipf("Gap: parity.json does not declare the component `%s`. No test consumes: %s", component, strings.Join(missing, ", "))
			}

			if len(missing) > 0 {
				t.Errorf("No test consumes: %s", strings.Join(missing, ", "))
			}
		})
	}
}

func TestContinuousIntegrationIsReadFromTheEnvironment(t *testing.T) {
	t.Setenv("CI", "true")

	if !isContinuousIntegration() {
		t.Error("expected a set CI variable to mark the run as CI")
	}

	t.Setenv("CI", "")

	if isContinuousIntegration() {
		t.Error("expected an empty CI variable to mark the run as local")
	}
}

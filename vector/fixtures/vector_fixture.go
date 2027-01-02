/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package fixtures

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/checkout"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/manifest"
	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector"
)

// RunVectors runs each case of an operation against the code of the framework.
func RunVectors(t *testing.T, operation string, consumer vector.VectorConsumer) {
	t.Helper()

	// The directory is relative to this file.
	runner := vector.NewVectorRunner(vector.NewCodeTrees("../.."), nil)

	vector.NewVectorReporter(NewVectorLoaderFixture(t), runner).RunVectors(t, operation, consumer)
}

// NewVectorLoaderFixture creates the loader of the test vectors.
func NewVectorLoaderFixture(t *testing.T) *vector.VectorLoader {
	t.Helper()

	return vector.NewVectorLoader(newCheckout(t), newManifest())
}

// NewVectorParityFixture creates the checks of the manifest and the consumers.
func NewVectorParityFixture(t *testing.T) *vector.VectorParity {
	t.Helper()

	return vector.NewVectorParity(newCheckout(t), newManifest(), nil)
}

// GetRepositoryPath returns the absolute path to the root of this repository.
func GetRepositoryPath() string {
	_, file, _, _ := runtime.Caller(0) //nolint:dogsled // Only the file of this frame names the repository.

	return filepath.Dir(filepath.Dir(filepath.Dir(file)))
}

func newCheckout(t *testing.T) *checkout.Checkout {
	t.Helper()

	forseti, err := checkout.NewCheckoutFromEnvironment(nil)
	if err != nil {
		t.Fatal(err)
	}

	return forseti
}

func newManifest() *manifest.Manifest {
	return manifest.NewManifest(filepath.Join(GetRepositoryPath(), "parity.json"))
}

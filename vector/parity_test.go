/*
 * This file is part of the Valkyrja Framework package.
 *
 * Copyright (c) 2016-present Melech Mizrachi
 *
 * Released under the MIT License. See LICENSE.md for details.
 */

package vector_test

import (
	"testing"

	"github.com/valkyrjaio/ci-forseti-go/v27/forseti/vector"

	"github.com/valkyrjaio/valkyrja-go/v26/vector/fixtures"
)

func TestTheCheckoutIsAtThePinnedRevision(t *testing.T) {
	t.Parallel()

	vector.AssertOutcome(t, fixtures.NewVectorParityFixture(t).PinnedRevision())
}

func TestTheManifestDeclaresOnlyKnownComponents(t *testing.T) {
	t.Parallel()

	vector.AssertOutcome(t, fixtures.NewVectorParityFixture(t).KnownComponents())
}

func TestTheManifestDeclaresOnlyKnownAdapters(t *testing.T) {
	t.Parallel()

	vector.AssertOutcome(t, fixtures.NewVectorParityFixture(t).KnownAdapters())
}

func TestEveryOperationHasAConsumer(t *testing.T) {
	t.Parallel()

	parity := fixtures.NewVectorParityFixture(t)

	components, err := fixtures.NewVectorLoaderFixture(t).GetKnownComponents()
	if err != nil {
		t.Fatal(err)
	}

	consumed, err := parity.GetConsumedOperations(fixtures.GetRepositoryPath())
	if err != nil {
		t.Fatal(err)
	}

	for _, component := range components {
		t.Run(component, func(t *testing.T) {
			t.Parallel()

			vector.AssertOutcome(t, parity.Consumers(component, consumed))
		})
	}
}

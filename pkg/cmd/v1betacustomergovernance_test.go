// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/stiggio/stigg-cli/internal/mocktest"
)

func TestV1BetaCustomersGovernanceList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"v1-beta:customers:governance", "list",
			"--max-items", "10",
			"--id", "id",
			"--after", "after",
			"--before", "before",
			"--currency-id", "string",
			"--entity-id-search", "x",
			"--entity-type-id", "string",
			"--feature-id", "string",
			"--limit", "1",
			"--min-utilization", "0",
			"--order", "asc",
			"--resource-id", "resourceId",
			"--scope", "all",
			"--sort-by", "utilization",
			"--x-account-id", "X-ACCOUNT-ID",
			"--x-environment-id", "X-ENVIRONMENT-ID",
		)
	})
}

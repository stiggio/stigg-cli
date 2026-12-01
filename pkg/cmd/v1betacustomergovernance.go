// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"

	"github.com/stiggio/stigg-cli/internal/apiquery"
	"github.com/stiggio/stigg-cli/internal/requestflag"
	"github.com/stiggio/stigg-go"
	"github.com/stiggio/stigg-go/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var v1BetaCustomersGovernanceList = cli.Command{
	Name:    "list",
	Usage:   "Queries the customer's governance hierarchy tree, returning a cursor-paginated\nlist of nodes with their usage configuration (limit, cadence, scope) and current\nusage, sortable and filterable by usage. Each node carries `parentId` so the\ntree can be rebuilt client-side. Usage is read from a periodically-refreshed\nread model and never gates access.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "after",
			Usage:     "Opaque cursor from a page’s `next`; returns the page after it. Mutually exclusive with `before`.",
			QueryPath: "after",
		},
		&requestflag.Flag[string]{
			Name:      "before",
			Usage:     "Opaque cursor from a page’s `prev`; returns the page before it. Mutually exclusive with `after`.",
			QueryPath: "before",
		},
		&requestflag.Flag[[]string]{
			Name:      "currency-id",
			Usage:     "Currency ids to include, comma-separated (e.g. `?currencyIds=credits`), up to 100. Omit both featureIds and currencyIds for tree mode.",
			QueryPath: "currencyIds",
		},
		&requestflag.Flag[string]{
			Name:      "entity-id-search",
			Usage:     "Case-insensitive substring match on the entity id or its display name (`%`/`_` matched literally).",
			QueryPath: "entityIdSearch",
		},
		&requestflag.Flag[[]string]{
			Name:      "entity-type-id",
			Usage:     "Filter to one or more entity types, comma-separated (e.g. `?entityTypeIds=team,user`), up to 100.",
			QueryPath: "entityTypeIds",
		},
		&requestflag.Flag[[]string]{
			Name:      "feature-id",
			Usage:     "Feature ids to include, comma-separated (e.g. `?featureIds=ai-tokens,seats`), up to 100. Omit both featureIds and currencyIds for tree mode — every node in the hierarchy with no usage configuration attached.",
			QueryPath: "featureIds",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum number of items to return",
			Default:   20,
			QueryPath: "limit",
		},
		&requestflag.Flag[float64]{
			Name:      "min-utilization",
			Usage:     "Only nodes with utilization ≥ this value (e.g. 0.8 for ≥80%, 1 for at/over limit).",
			QueryPath: "minUtilization",
		},
		&requestflag.Flag[string]{
			Name:      "order",
			Usage:     "Sort direction: `asc` or `desc` (default `desc`).",
			Default:   "desc",
			QueryPath: "order",
		},
		&requestflag.Flag[string]{
			Name:      "resource-id",
			Usage:     "The customer's resource (subscription) whose own governance tree to use. Omit to use the customer's tree.",
			QueryPath: "resourceId",
		},
		&requestflag.Flag[string]{
			Name:      "scope",
			Usage:     "Filter by configuration scope: `all` (default), `nodeWide` (`[]` only), or `scoped` (non-empty only).",
			Default:   "all",
			QueryPath: "scope",
		},
		&requestflag.Flag[string]{
			Name:      "sort-by",
			Usage:     "Sort key: `utilization` (default, cross-capability-safe), `currentUsage`, `usageLimit`, `scopeSize`, `id`, or `createdAt`.",
			Default:   "utilization",
			QueryPath: "sortBy",
		},
		&requestflag.Flag[string]{
			Name:       "x-account-id",
			HeaderPath: "X-ACCOUNT-ID",
		},
		&requestflag.Flag[string]{
			Name:       "x-environment-id",
			HeaderPath: "X-ENVIRONMENT-ID",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleV1BetaCustomersGovernanceList,
	HideHelpCommand: true,
}

func handleV1BetaCustomersGovernanceList(ctx context.Context, cmd *cli.Command) error {
	client := stigg.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := stigg.V1BetaCustomerGovernanceListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.V1Beta.Customers.Governance.List(
			ctx,
			cmd.Value("id").(string),
			params,
			options...,
		)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "v1-beta:customers:governance list",
			Transform:      transform,
		})
	} else {
		iter := client.V1Beta.Customers.Governance.ListAutoPaging(
			ctx,
			cmd.Value("id").(string),
			params,
			options...,
		)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "v1-beta:customers:governance list",
			Transform:      transform,
		})
	}
}

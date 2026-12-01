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

var v1BetaCustomersEntitiesRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Retrieves a single entity for the given customer by its identifier. Deprecated:\nuse `GET /api/v1/customers/{id}/entities/{entityId}`.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "entity-id",
			Required:  true,
			PathParam: "entityId",
		},
		&requestflag.Flag[string]{
			Name:      "resource-id",
			Usage:     "The customer's resource (subscription) whose own governance tree to use. Omit to use the customer's tree.",
			QueryPath: "resourceId",
		},
		&requestflag.Flag[string]{
			Name:       "x-account-id",
			HeaderPath: "X-ACCOUNT-ID",
		},
		&requestflag.Flag[string]{
			Name:       "x-environment-id",
			HeaderPath: "X-ENVIRONMENT-ID",
		},
	},
	Action:          handleV1BetaCustomersEntitiesRetrieve,
	HideHelpCommand: true,
}

var v1BetaCustomersEntitiesList = cli.Command{
	Name:    "list",
	Usage:   "Retrieves a paginated list of entities for the given customer. Deprecated: use\n`GET /api/v1/customers/{id}/entities`.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:      "after",
			Usage:     "Return items that come after this cursor",
			QueryPath: "after",
		},
		&requestflag.Flag[string]{
			Name:      "before",
			Usage:     "Return items that come before this cursor",
			QueryPath: "before",
		},
		&requestflag.Flag[string]{
			Name:      "entity-type-id",
			Usage:     "Filter results to entities of a specific entity type, by the type's ID",
			QueryPath: "entityTypeId",
		},
		&requestflag.Flag[string]{
			Name:      "include-archived",
			Usage:     "Whether to include archived entities. One of: true, false",
			QueryPath: "includeArchived",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum number of items to return",
			Default:   20,
			QueryPath: "limit",
		},
		&requestflag.Flag[string]{
			Name:      "resource-id",
			Usage:     "The customer's resource (subscription) whose own governance tree to use. Omit to use the customer's tree.",
			QueryPath: "resourceId",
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
	Action:          handleV1BetaCustomersEntitiesList,
	HideHelpCommand: true,
}

var v1BetaCustomersEntitiesArchive = cli.Command{
	Name:    "archive",
	Usage:   "Archives entities in bulk for the given customer by id. Upsert an archived\nentity to restore it. Deprecated: use\n`POST /api/v1/customers/{id}/entities/archive`.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[[]string]{
			Name:     "id",
			Usage:    "Entity identifiers to act on",
			Required: true,
			BodyPath: "ids",
		},
		&requestflag.Flag[string]{
			Name:      "resource-id",
			Usage:     "The customer's resource (subscription) whose own governance tree to use. Omit to use the customer's tree.",
			QueryPath: "resourceId",
		},
		&requestflag.Flag[string]{
			Name:       "x-account-id",
			HeaderPath: "X-ACCOUNT-ID",
		},
		&requestflag.Flag[string]{
			Name:       "x-environment-id",
			HeaderPath: "X-ENVIRONMENT-ID",
		},
	},
	Action:          handleV1BetaCustomersEntitiesArchive,
	HideHelpCommand: true,
}

var v1BetaCustomersEntitiesUnarchive = cli.Command{
	Name:    "unarchive",
	Usage:   "Deprecated: use `PUT /api/v1/customers/{id}/entities` with the entity id to\nrestore it. Restores previously archived entities in bulk for the given customer\nby id.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[[]string]{
			Name:     "id",
			Usage:    "Entity identifiers to act on",
			Required: true,
			BodyPath: "ids",
		},
		&requestflag.Flag[string]{
			Name:      "resource-id",
			Usage:     "The customer's resource (subscription) whose own governance tree to use. Omit to use the customer's tree.",
			QueryPath: "resourceId",
		},
		&requestflag.Flag[string]{
			Name:       "x-account-id",
			HeaderPath: "X-ACCOUNT-ID",
		},
		&requestflag.Flag[string]{
			Name:       "x-environment-id",
			HeaderPath: "X-ENVIRONMENT-ID",
		},
	},
	Action:          handleV1BetaCustomersEntitiesUnarchive,
	HideHelpCommand: true,
}

var v1BetaCustomersEntitiesUpsert = requestflag.WithInnerFlags(cli.Command{
	Name:    "upsert",
	Usage:   "Creates or updates entities in bulk for the given customer. Existing entities\nmatched by id are updated; new ids are created. An upsert of an archived entity\nrestores it. An entity on an archived entity type fails with 400. Deprecated:\nuse `PUT /api/v1/customers/{id}/entities`.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "entity",
			Usage:    "List of entities to create or update (1-100 entries)",
			Required: true,
			BodyPath: "entities",
		},
		&requestflag.Flag[string]{
			Name:      "resource-id",
			Usage:     "The customer's resource (subscription) whose own governance tree to use. Omit to use the customer's tree.",
			QueryPath: "resourceId",
		},
		&requestflag.Flag[string]{
			Name:       "x-account-id",
			HeaderPath: "X-ACCOUNT-ID",
		},
		&requestflag.Flag[string]{
			Name:       "x-environment-id",
			HeaderPath: "X-ENVIRONMENT-ID",
		},
	},
	Action:          handleV1BetaCustomersEntitiesUpsert,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"entity": {
		&requestflag.InnerFlag[string]{
			Name:       "entity.id",
			Usage:      "The unique identifier for the entity",
			InnerField: "id",
		},
		&requestflag.InnerFlag[*string]{
			Name:       "entity.display-name",
			Usage:      "Human-readable name for the entity. Omit to preserve the stored value, or send an empty string or null to clear it.",
			InnerField: "displayName",
		},
		&requestflag.InnerFlag[string]{
			Name:       "entity.entity-type-id",
			Usage:      "The entity type ID this entity instantiates. Required when creating a new entity; on a re-upsert may be omitted to preserve the existing type. Governance returns 400 if missing on create.",
			InnerField: "entityTypeId",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "entity.metadata",
			Usage:      "Free-form key/value metadata. Patch semantics: empty-string value removes a key, omitted keys are preserved.",
			InnerField: "metadata",
		},
	},
})

func handleV1BetaCustomersEntitiesRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := stigg.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("entity-id") && len(unusedArgs) > 0 {
		cmd.Set("entity-id", unusedArgs[0])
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

	params := stigg.V1BetaCustomerEntityGetParams{
		ID: cmd.Value("id").(string),
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.V1Beta.Customers.Entities.Get(
		ctx,
		cmd.Value("entity-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "v1-beta:customers:entities retrieve",
		Transform:      transform,
	})
}

func handleV1BetaCustomersEntitiesList(ctx context.Context, cmd *cli.Command) error {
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

	params := stigg.V1BetaCustomerEntityListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.V1Beta.Customers.Entities.List(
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
			Title:          "v1-beta:customers:entities list",
			Transform:      transform,
		})
	} else {
		iter := client.V1Beta.Customers.Entities.ListAutoPaging(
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
			Title:          "v1-beta:customers:entities list",
			Transform:      transform,
		})
	}
}

func handleV1BetaCustomersEntitiesArchive(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := stigg.V1BetaCustomerEntityArchiveParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.V1Beta.Customers.Entities.Archive(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "v1-beta:customers:entities archive",
		Transform:      transform,
	})
}

func handleV1BetaCustomersEntitiesUnarchive(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := stigg.V1BetaCustomerEntityUnarchiveParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.V1Beta.Customers.Entities.Unarchive(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "v1-beta:customers:entities unarchive",
		Transform:      transform,
	})
}

func handleV1BetaCustomersEntitiesUpsert(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := stigg.V1BetaCustomerEntityUpsertParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.V1Beta.Customers.Entities.Upsert(
		ctx,
		cmd.Value("id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "v1-beta:customers:entities upsert",
		Transform:      transform,
	})
}

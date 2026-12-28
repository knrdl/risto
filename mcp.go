package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ListItemsInput struct{}

type AddItemInput struct {
	Name string `json:"name" jsonschema:"the name of the item to add to the shopping list"`
}

type RemoveItemInput struct {
	Name string `json:"name" jsonschema:"the name of the item to remove from the shopping list"`
}

type ListFavoritesInput struct{}

type ClearListInput struct{}

type ItemsOutput struct {
	Items []string `json:"items" jsonschema:"the items on the shopping list, sorted alphabetically"`
	Count int      `json:"count" jsonschema:"the number of items on the list"`
}

type ListFavoritesOutput struct {
	Favorites map[string]string `json:"favorites" jsonschema:"map of favorite item names to their emoji"`
}

type ClearListOutput struct {
	Message string `json:"message" jsonschema:"confirmation message"`
}

// NewMCPServer creates an MCP server exposing the shopping list as tools.
func NewMCPServer(store *Store) *mcp.Server {
	server := mcp.NewServer(
		&mcp.Implementation{Name: "risto", Version: "0.1.0"},
		&mcp.ServerOptions{
			Instructions: "Shopping list manager. Add, remove, and view items on a shared shopping list. Items are stored persistently and shared with the Risto web app.",
		},
	)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "risto_list_items",
		Description: "Get all items currently on the Risto shopping list, sorted alphabetically.",
	}, listItemsHandler(store))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "risto_add_item",
		Description: "Add an item to the Risto shopping list. Duplicates are automatically removed and the list is kept sorted.",
	}, addItemHandler(store))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "risto_remove_item",
		Description: "Remove an item from the Risto shopping list by name.",
	}, removeItemHandler(store))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "risto_list_favorites",
		Description: "Get the predefined Risto favorite items and their emojis. These are quick-add suggestions for common groceries.",
	}, listFavoritesHandler(store))

	mcp.AddTool(server, &mcp.Tool{
		Name:        "risto_clear_list",
		Description: "Remove all items from the Risto shopping list.",
	}, clearListHandler(store))

	server.AddResource(&mcp.Resource{
		URI:         "risto://items",
		Name:        "risto-shopping-list",
		Description: "The current Risto shopping list, one item per line.",
		MIMEType:    "text/plain",
	}, readItemsResource(store))

	return server
}

func listItemsHandler(store *Store) mcp.ToolHandlerFor[ListItemsInput, ItemsOutput] {
	return func(_ context.Context, _ *mcp.CallToolRequest, _ ListItemsInput) (*mcp.CallToolResult, ItemsOutput, error) {
		items, err := store.GetItems()
		if err != nil {
			return nil, ItemsOutput{}, err
		}
		return nil, ItemsOutput{Items: items, Count: len(items)}, nil
	}
}

func addItemHandler(store *Store) mcp.ToolHandlerFor[AddItemInput, ItemsOutput] {
	return func(_ context.Context, _ *mcp.CallToolRequest, input AddItemInput) (*mcp.CallToolResult, ItemsOutput, error) {
		items, err := store.AddItem(input.Name)
		if err != nil {
			return nil, ItemsOutput{}, err
		}
		return nil, ItemsOutput{Items: items, Count: len(items)}, nil
	}
}

func removeItemHandler(store *Store) mcp.ToolHandlerFor[RemoveItemInput, ItemsOutput] {
	return func(_ context.Context, _ *mcp.CallToolRequest, input RemoveItemInput) (*mcp.CallToolResult, ItemsOutput, error) {
		items, err := store.RemoveItem(input.Name)
		if err != nil {
			return nil, ItemsOutput{}, err
		}
		return nil, ItemsOutput{Items: items, Count: len(items)}, nil
	}
}

func listFavoritesHandler(store *Store) mcp.ToolHandlerFor[ListFavoritesInput, ListFavoritesOutput] {
	return func(_ context.Context, _ *mcp.CallToolRequest, _ ListFavoritesInput) (*mcp.CallToolResult, ListFavoritesOutput, error) {
		favorites, err := store.GetFavorites()
		if err != nil {
			return nil, ListFavoritesOutput{}, err
		}
		return nil, ListFavoritesOutput{Favorites: favorites}, nil
	}
}

func clearListHandler(store *Store) mcp.ToolHandlerFor[ClearListInput, ClearListOutput] {
	return func(_ context.Context, _ *mcp.CallToolRequest, _ ClearListInput) (*mcp.CallToolResult, ClearListOutput, error) {
		n, err := store.Clear()
		if err != nil {
			return nil, ClearListOutput{}, err
		}
		return nil, ClearListOutput{Message: fmt.Sprintf("Cleared %d items from the shopping list.", n)}, nil
	}
}

func readItemsResource(store *Store) func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
	return func(_ context.Context, _ *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		items, err := store.GetItems()
		if err != nil {
			return nil, err
		}
		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{
				{
					URI:      "risto://items",
					MIMEType: "text/plain",
					Text:     strings.Join(items, "\n"),
				},
			},
		}, nil
	}
}

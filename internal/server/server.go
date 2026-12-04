package server

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"mediashuttle-mcp/internal/client"
)

// NewMCPServer returns an MCP server with all tools registered.
func NewMCPServer(apiKey string) *server.MCPServer {
	s := server.NewMCPServer(
		"mediashuttle-mcp",
		"0.1.0",
		server.WithToolCapabilities(true),
	)

	c := client.NewClient(apiKey)

	s.AddTools(
		// Portal tools
		server.ServerTool{
			Tool:    listPortalsTool(),
			Handler: listPortalsHandler(c),
		},
		server.ServerTool{
			Tool:    createPortalTool(),
			Handler: createPortalHandler(c),
		},
		server.ServerTool{
			Tool:    updatePortalTool(),
			Handler: updatePortalHandler(c),
		},

		// Portal user tools
		server.ServerTool{
			Tool:    listPortalUsersTool(),
			Handler: listPortalUsersHandler(c),
		},
		server.ServerTool{
			Tool:    getPortalUserTool(),
			Handler: getPortalUserHandler(c),
		},
		server.ServerTool{
			Tool:    addPortalUserTool(),
			Handler: addPortalUserHandler(c),
		},
		server.ServerTool{
			Tool:    updatePortalUserTool(),
			Handler: updatePortalUserHandler(c),
		},
		server.ServerTool{
			Tool:    removePortalUserTool(),
			Handler: removePortalUserHandler(c),
		},

		// Portal storage tools
		server.ServerTool{
			Tool:    listPortalStorageTool(),
			Handler: listPortalStorageHandler(c),
		},
		server.ServerTool{
			Tool:    assignPortalStorageTool(),
			Handler: assignPortalStorageHandler(c),
		},

		// Storage tools
		server.ServerTool{
			Tool:    listStorageTool(),
			Handler: listStorageHandler(c),
		},
		server.ServerTool{
			Tool:    createStorageTool(),
			Handler: createStorageHandler(c),
		},
		server.ServerTool{
			Tool:    getStorageTool(),
			Handler: getStorageHandler(c),
		},

		// Package tools
		server.ServerTool{
			Tool:    createPackageTool(),
			Handler: createPackageHandler(c),
		},
		server.ServerTool{
			Tool:    getPackageTool(),
			Handler: getPackageHandler(c),
		},
		server.ServerTool{
			Tool:    listPackageFilesTool(),
			Handler: listPackageFilesHandler(c),
		},
		server.ServerTool{
			Tool:    addPackageFilesTool(),
			Handler: addPackageFilesHandler(c),
		},
		server.ServerTool{
			Tool:    listPackageEventsTool(),
			Handler: listPackageEventsHandler(c),
		},
		server.ServerTool{
			Tool:    createPackageTokenTool(),
			Handler: createPackageTokenHandler(c),
		},

		// Subscription tools
		server.ServerTool{
			Tool:    createPortalSubscriptionTool(),
			Handler: createPortalSubscriptionHandler(c),
		},
		server.ServerTool{
			Tool:    listPortalSubscriptionsTool(),
			Handler: listPortalSubscriptionsHandler(c),
		},
		server.ServerTool{
			Tool:    deletePortalSubscriptionTool(),
			Handler: deletePortalSubscriptionHandler(c),
		},

		// Transfer tools
		server.ServerTool{
			Tool:    listTransfersTool(),
			Handler: listTransfersHandler(c),
		},
	)

	return s
}

// --- Portal Tools ---

func listPortalsTool() mcp.Tool {
	return mcp.NewTool("list_portals",
		mcp.WithDescription(
			"List all portals in the account.",
		),
		mcp.WithString("url",
			mcp.Description(
				"Filter by portal URL",
			),
		),
	)
}

func listPortalsHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		urlFilter := ""

		if v, ok := args["url"].(string); ok {
			urlFilter = v
		}

		portals, err := c.ListPortals(urlFilter)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(
			client.FormatJSON(portals),
		), nil
	}
}

// portalContactOptions returns contact form and SAML folder inputs.
func portalContactOptions() []mcp.ToolOption {
	return []mcp.ToolOption{
		mcp.WithString("contact_form_url",
			mcp.Description(
				"Custom contact form HTTPS URL; empty "+
					"string restores the default form",
			),
		),
		mcp.WithInteger("contact_form_width",
			mcp.Description(
				"Contact form width percentage; 0 resets",
			),
		),
		mcp.WithInteger("contact_form_height",
			mcp.Description(
				"Contact form height percentage; 0 resets",
			),
		),
		mcp.WithString("saml_home_folder",
			mcp.Description(
				"SAML home folder relative path",
			),
		),
		mcp.WithString("restricted_saml_home_folder",
			mcp.Description(
				"SAML restricted-user home folder path",
			),
		),
	}
}

func createPortalTool() mcp.Tool {
	opts := []mcp.ToolOption{
		mcp.WithDescription(
			"Create a new portal.",
		),
		mcp.WithString("name",
			mcp.Description("Portal name"),
			mcp.Required(),
		),
		mcp.WithString("type",
			mcp.Description(
				"Portal type: send, share, or submit",
			),
			mcp.Required(),
			mcp.WithStringEnumItems(
				[]string{"send", "share", "submit"},
			),
		),
		mcp.WithString("url",
			mcp.Description(
				"URL prefix ending in"+
					" .mediashuttle.com",
			),
		),
		mcp.WithBoolean("media_shuttle_auth",
			mcp.Description(
				"Enable MS auth (default true)",
			),
		),
		mcp.WithBoolean("saml_auth",
			mcp.Description("Enable SAML auth"),
		),
		mcp.WithBoolean(
			"allow_unauthenticated_uploads",
			mcp.Description(
				"Allow uploads without login",
			),
		),
		mcp.WithBoolean(
			"allow_unauthenticated_downloads",
			mcp.Description(
				"Allow downloads without login",
			),
		),
		mcp.WithBoolean("notify_members",
			mcp.Description(
				"Notify members on add (default true)",
			),
		),
	}
	opts = append(opts, portalContactOptions()...)

	return mcp.NewTool("create_portal", opts...)
}

func createPortalHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portal := client.ParsePortalArgs(args)

		result, err := c.CreatePortal(portal)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(
			client.FormatJSON(result),
		), nil
	}
}

func updatePortalTool() mcp.Tool {
	opts := []mcp.ToolOption{
		mcp.WithDescription(
			"Update an existing portal.",
		),
		mcp.WithString("portal_id",
			mcp.Description("Portal UUID"),
			mcp.Required(),
		),
		mcp.WithString("name",
			mcp.Description("New portal name"),
		),
		mcp.WithString("url",
			mcp.Description("New URL prefix"),
		),
		mcp.WithBoolean("media_shuttle_auth",
			mcp.Description("Enable MS auth"),
		),
		mcp.WithBoolean("saml_auth",
			mcp.Description("Enable SAML auth"),
		),
		mcp.WithBoolean(
			"allow_unauthenticated_uploads",
			mcp.Description(
				"Allow uploads without login",
			),
		),
		mcp.WithBoolean(
			"allow_unauthenticated_downloads",
			mcp.Description(
				"Allow downloads without login",
			),
		),
		mcp.WithBoolean("notify_members",
			mcp.Description("Notify members on add"),
		),
	}
	opts = append(opts, portalContactOptions()...)

	return mcp.NewTool("update_portal", opts...)
}

func updatePortalHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portalID, _ := args["portal_id"].(string)

		if portalID == "" {
			return mcp.NewToolResultError(
				"portal_id is required",
			), nil
		}

		update := client.ParseUpdatePortalArgs(args)

		result, err := c.UpdatePortal(portalID, update)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(
			client.FormatJSON(result),
		), nil
	}
}

// --- Portal User Tools ---

func listPortalUsersTool() mcp.Tool {
	return mcp.NewTool("list_portal_users",
		mcp.WithDescription(
			"List all members of a portal.",
		),
		mcp.WithString("portal_id",
			mcp.Description("Portal UUID"),
			mcp.Required(),
		),
	)
}

func listPortalUsersHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portalID, _ := args["portal_id"].(string)

		if portalID == "" {
			return mcp.NewToolResultError(
				"portal_id is required",
			), nil
		}

		users, err := c.ListPortalUsers(portalID)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(
			client.FormatJSON(users),
		), nil
	}
}

func getPortalUserTool() mcp.Tool {
	return mcp.NewTool("get_portal_user",
		mcp.WithDescription(
			"Get portal member details.",
		),
		mcp.WithString("portal_id",
			mcp.Description("Portal UUID"),
			mcp.Required(),
		),
		mcp.WithString("email",
			mcp.Description("Member email"),
			mcp.Required(),
		),
	)
}

func getPortalUserHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portalID, _ := args["portal_id"].(string)
		email, _ := args["email"].(string)

		if portalID == "" || email == "" {
			return mcp.NewToolResultError(
				"portal_id and email required",
			), nil
		}

		user, err := c.GetPortalUser(portalID, email)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(
			client.FormatJSON(user),
		), nil
	}
}

// portalFoldersOption returns the folders input for member tools.
func portalFoldersOption() mcp.ToolOption {
	return mcp.WithArray("folders",
		mcp.Description(
			"Share-portal folders; exactly one must "+
				"set user_home=true",
		),
		mcp.Items(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{
					"type": "string",
					"description": "Path relative " +
						"to storage repository",
				},
				"user_home": map[string]any{
					"type": "boolean",
				},
				"can_upload": map[string]any{
					"type": "boolean",
				},
				"can_download": map[string]any{
					"type": "boolean",
				},
				"can_do_file_operations": map[string]any{
					"type": "boolean",
				},
			},
		}),
	)
}

func addPortalUserTool() mcp.Tool {
	return mcp.NewTool("add_portal_user",
		mcp.WithDescription(
			"Add a user to a portal.",
		),
		mcp.WithString("portal_id",
			mcp.Description("Portal UUID"),
			mcp.Required(),
		),
		mcp.WithString("email",
			mcp.Description("User email"),
			mcp.Required(),
		),
		mcp.WithString("role",
			mcp.Description(
				"Role: Member or Ops",
			),
			mcp.WithStringEnumItems(
				[]string{"Member", "Ops"},
			),
		),
		mcp.WithString("expires_on",
			mcp.Description(
				"ISO 8601 expiry date",
			),
		),
		mcp.WithBoolean("can_send_to_member",
			mcp.Description(
				"Allow sending to members",
			),
		),
		mcp.WithBoolean("can_send_to_non_member",
			mcp.Description(
				"Allow sending to non-members",
			),
		),
		mcp.WithBoolean("can_receive",
			mcp.Description(
				"Allow receiving content",
			),
		),
		mcp.WithBoolean("can_send_from_share",
			mcp.Description(
				"Allow sending from share portal",
			),
		),
		mcp.WithBoolean("can_deliver_automatically",
			mcp.Description(
				"Allow auto-delivery",
			),
		),
		mcp.WithBoolean("can_submit",
			mcp.Description(
				"Allow submitting content",
			),
		),
		portalFoldersOption(),
	)
}

func addPortalUserHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portalID, _ := args["portal_id"].(string)

		if portalID == "" {
			return mcp.NewToolResultError(
				"portal_id is required",
			), nil
		}

		member := client.ParseMemberArgs(args)

		if member.Email == "" {
			return mcp.NewToolResultError(
				"email is required",
			), nil
		}

		if err := c.AddPortalUser(
			portalID, member,
		); err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf(
			"User %s added to portal %s",
			member.Email, portalID,
		)), nil
	}
}

func updatePortalUserTool() mcp.Tool {
	return mcp.NewTool("update_portal_user",
		mcp.WithDescription(
			"Update a portal member.",
		),
		mcp.WithString("portal_id",
			mcp.Description("Portal UUID"),
			mcp.Required(),
		),
		mcp.WithString("email",
			mcp.Description("Member email"),
			mcp.Required(),
		),
		mcp.WithString("role",
			mcp.Description("New role: Member or Ops"),
			mcp.WithStringEnumItems(
				[]string{"Member", "Ops"},
			),
		),
		mcp.WithString("expires_on",
			mcp.Description(
				"ISO 8601 expiry; empty string or "+
					"null clears it",
			),
		),
		mcp.WithBoolean("can_send_to_member",
			mcp.Description("Allow sending to members"),
		),
		mcp.WithBoolean("can_send_to_non_member",
			mcp.Description(
				"Allow sending to non-members",
			),
		),
		mcp.WithBoolean("can_receive",
			mcp.Description("Allow receiving content"),
		),
		mcp.WithBoolean("can_send_from_share",
			mcp.Description(
				"Allow sending from share portal",
			),
		),
		mcp.WithBoolean("can_deliver_automatically",
			mcp.Description("Allow auto-delivery"),
		),
		mcp.WithBoolean("can_submit",
			mcp.Description("Allow submitting content"),
		),
		portalFoldersOption(),
	)
}

func updatePortalUserHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portalID, _ := args["portal_id"].(string)
		email, _ := args["email"].(string)

		if portalID == "" || email == "" {
			return mcp.NewToolResultError(
				"portal_id and email required",
			), nil
		}

		member := client.ParseMemberArgs(args)

		if err := c.UpdatePortalUser(
			portalID, email, member,
		); err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf(
			"User %s updated in portal %s",
			email, portalID,
		)), nil
	}
}

func removePortalUserTool() mcp.Tool {
	return mcp.NewTool("remove_portal_user",
		mcp.WithDescription(
			"Remove a user from a portal.",
		),
		mcp.WithString("portal_id",
			mcp.Description("Portal UUID"),
			mcp.Required(),
		),
		mcp.WithString("email",
			mcp.Description("Member email"),
			mcp.Required(),
		),
	)
}

func removePortalUserHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portalID, _ := args["portal_id"].(string)
		email, _ := args["email"].(string)

		if portalID == "" || email == "" {
			return mcp.NewToolResultError(
				"portal_id and email required",
			), nil
		}

		removed, err := c.RemovePortalUser(
			portalID, email,
		)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		msg := fmt.Sprintf(
			"User %s removed from portal %s",
			email, portalID,
		)

		if removed != nil {
			msg += "\n" + client.FormatJSON(removed)
		}

		return mcp.NewToolResultText(msg), nil
	}
}

// --- Portal Storage Tools ---

func listPortalStorageTool() mcp.Tool {
	return mcp.NewTool("list_portal_storage",
		mcp.WithDescription(
			"List storage assigned to a portal.",
		),
		mcp.WithString("portal_id",
			mcp.Description("Portal UUID"),
			mcp.Required(),
		),
	)
}

func listPortalStorageHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portalID, _ := args["portal_id"].(string)

		if portalID == "" {
			return mcp.NewToolResultError(
				"portal_id is required",
			), nil
		}

		storage, err := c.ListPortalStorage(portalID)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(
			client.FormatJSON(storage),
		), nil
	}
}

func assignPortalStorageTool() mcp.Tool {
	return mcp.NewTool("assign_portal_storage",
		mcp.WithDescription(
			"Assign storage to a portal.",
		),
		mcp.WithString("portal_id",
			mcp.Description("Portal UUID"),
			mcp.Required(),
		),
		mcp.WithString("storage_id",
			mcp.Description("Storage UUID"),
			mcp.Required(),
		),
		mcp.WithString("repository_path",
			mcp.Description("Remote repo path"),
		),
	)
}

func assignPortalStorageHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portalID, _ := args["portal_id"].(string)
		storageID, _ := args["storage_id"].(string)

		if portalID == "" || storageID == "" {
			return mcp.NewToolResultError(
				"portal_id and storage_id required",
			), nil
		}

		ps := client.PortalStorage{
			StorageID: storageID,
		}

		if v, ok := args["repository_path"].(string); ok {
			ps.RepositoryPath = v
		}

		if err := c.AssignPortalStorage(
			portalID, storageID, ps,
		); err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf(
			"Storage %s assigned to portal %s",
			storageID, portalID,
		)), nil
	}
}

// --- Storage Tools ---

func listStorageTool() mcp.Tool {
	return mcp.NewTool("list_storage",
		mcp.WithDescription(
			"List all storage locations.",
		),
		mcp.WithString("installation_key",
			mcp.Description(
				"Filter by a local server's installation key",
			),
		),
	)
}

func listStorageHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		installationKey := ""
		if v, ok := args["installation_key"].(string); ok {
			installationKey = v
		}

		storage, err := c.ListStorage(installationKey)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(
			client.FormatJSON(storage),
		), nil
	}
}

func createStorageTool() mcp.Tool {
	return mcp.NewTool("create_storage",
		mcp.WithDescription(
			"Create a storage location. Use configuration "+
				"for local, s3, azure, or s3compatible. "+
				"For gcs, provide bucket and credentials_json.",
		),
		mcp.WithString("type",
			mcp.Description(
				"Storage type: local, s3, azure, "+
					"s3compatible, or gcs",
			),
			mcp.Required(),
			mcp.WithStringEnumItems([]string{
				"local", "s3", "azure",
				"s3compatible", "gcs",
			}),
		),
		mcp.WithArray("relays",
			mcp.Description("Relay addresses"),
			mcp.WithStringItems(),
		),
		mcp.WithObject("configuration",
			mcp.Description(
				"Type-specific configuration object",
			),
		),
		mcp.WithString("bucket",
			mcp.Description("GCS bucket name"),
		),
		mcp.WithString("credentials_json",
			mcp.Description(
				"GCS service account key JSON",
			),
		),
	)
}

func createStorageHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)

		storage := client.ParseStorageArgs(args)

		if storage.Type == "" {
			return mcp.NewToolResultError(
				"type is required",
			), nil
		}

		if storage.Type == "gcs" {
			return createGCSStorageResult(
				c, args,
			)
		}

		result, err := c.CreateStorage(storage)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(
			client.FormatJSON(result),
		), nil
	}
}

// createGCSStorageResult builds a gcs storage location from args.
func createGCSStorageResult(
	c *client.Client, args map[string]any,
) (*mcp.CallToolResult, error) {
	bucket, _ := args["bucket"].(string)
	credentials, _ := args["credentials_json"].(string)

	if bucket == "" || credentials == "" {
		return mcp.NewToolResultError(
			"bucket and credentials_json are required " +
				"for gcs storage",
		), nil
	}

	gcs := client.NewGCSStorage{
		Bucket:          bucket,
		CredentialsJSON: credentials,
	}

	if relays, ok := args["relays"].([]any); ok {
		for _, relay := range relays {
			if s, ok := relay.(string); ok {
				gcs.Relays = append(gcs.Relays, s)
			}
		}
	}

	result, err := c.CreateGCSStorage(gcs)
	if err != nil {
		return mcp.NewToolResultError(
			err.Error(),
		), nil
	}

	return mcp.NewToolResultText(
		client.FormatJSON(result),
	), nil
}

func getStorageTool() mcp.Tool {
	return mcp.NewTool("get_storage",
		mcp.WithDescription(
			"Get storage location details.",
		),
		mcp.WithString("storage_id",
			mcp.Description("Storage UUID"),
			mcp.Required(),
		),
	)
}

func getStorageHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		storageID, _ := args["storage_id"].(string)

		if storageID == "" {
			return mcp.NewToolResultError(
				"storage_id is required",
			), nil
		}

		storage, err := c.GetStorage(storageID)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(
			client.FormatJSON(storage),
		), nil
	}
}

// --- Package Tools ---

// packageArgs extracts portal_id and package_id from arguments.
func packageArgs(
	args map[string]any,
) (string, string, *mcp.CallToolResult) {
	portalID, _ := args["portal_id"].(string)
	packageID, _ := args["package_id"].(string)

	if portalID == "" || packageID == "" {
		return "", "", mcp.NewToolResultError(
			"portal_id and package_id required",
		)
	}

	return portalID, packageID, nil
}

// packageFilesOption returns the files input for package tools.
func packageFilesOption() mcp.ToolOption {
	return mcp.WithArray("files",
		mcp.Description(
			"Files to add to the package",
		),
		mcp.Required(),
		mcp.Items(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "File path",
				},
				"is_directory": map[string]any{
					"type": "boolean",
				},
				"size": map[string]any{
					"type":        "integer",
					"description": "Size in bytes",
				},
			},
			"required": []string{"path"},
		}),
	)
}

func createPackageTool() mcp.Tool {
	return mcp.NewTool("create_package",
		mcp.WithDescription(
			"Create an empty package on a portal.",
		),
		mcp.WithString("portal_id",
			mcp.Description("Portal UUID"),
			mcp.Required(),
		),
		mcp.WithString("password",
			mcp.Description(
				"Optional package password for share "+
					"links",
			),
		),
	)
}

func createPackageHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portalID, _ := args["portal_id"].(string)

		if portalID == "" {
			return mcp.NewToolResultError(
				"portal_id is required",
			), nil
		}

		pkg := client.ParsePackageArgs(args)

		result, err := c.CreatePackage(portalID, pkg)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(
			client.FormatJSON(result),
		), nil
	}
}

func getPackageTool() mcp.Tool {
	return mcp.NewTool("get_package",
		mcp.WithDescription(
			"Get package details.",
		),
		mcp.WithString("portal_id",
			mcp.Description("Portal UUID"),
			mcp.Required(),
		),
		mcp.WithString("package_id",
			mcp.Description("Package ID"),
			mcp.Required(),
		),
	)
}

func getPackageHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portalID, packageID, errResult := packageArgs(args)

		if errResult != nil {
			return errResult, nil
		}

		result, err := c.GetPackage(portalID, packageID)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(
			client.FormatJSON(result),
		), nil
	}
}

func listPackageFilesTool() mcp.Tool {
	return mcp.NewTool("list_package_files",
		mcp.WithDescription(
			"List the files in a package.",
		),
		mcp.WithString("portal_id",
			mcp.Description("Portal UUID"),
			mcp.Required(),
		),
		mcp.WithString("package_id",
			mcp.Description("Package ID"),
			mcp.Required(),
		),
	)
}

func listPackageFilesHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portalID, packageID, errResult := packageArgs(args)

		if errResult != nil {
			return errResult, nil
		}

		result, err := c.ListPackageFiles(
			portalID, packageID,
		)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(
			client.FormatJSON(result),
		), nil
	}
}

func addPackageFilesTool() mcp.Tool {
	return mcp.NewTool("add_package_files",
		mcp.WithDescription(
			"Add files to an empty package.",
		),
		mcp.WithString("portal_id",
			mcp.Description("Portal UUID"),
			mcp.Required(),
		),
		mcp.WithString("package_id",
			mcp.Description("Package ID"),
			mcp.Required(),
		),
		packageFilesOption(),
	)
}

func addPackageFilesHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portalID, packageID, errResult := packageArgs(args)

		if errResult != nil {
			return errResult, nil
		}

		files := client.ParsePackageFiles(args)

		if len(files) == 0 {
			return mcp.NewToolResultError(
				"files is required",
			), nil
		}

		result, err := c.AddPackageFiles(
			portalID, packageID, files,
		)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(
			client.FormatJSON(result),
		), nil
	}
}

func listPackageEventsTool() mcp.Tool {
	return mcp.NewTool("list_package_events",
		mcp.WithDescription(
			"List a package's transfer events.",
		),
		mcp.WithString("portal_id",
			mcp.Description("Portal UUID"),
			mcp.Required(),
		),
		mcp.WithString("package_id",
			mcp.Description("Package ID"),
			mcp.Required(),
		),
	)
}

func listPackageEventsHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portalID, packageID, errResult := packageArgs(args)

		if errResult != nil {
			return errResult, nil
		}

		result, err := c.ListPackageEvents(
			portalID, packageID,
		)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(
			client.FormatJSON(result),
		), nil
	}
}

func createPackageTokenTool() mcp.Tool {
	return mcp.NewTool("create_package_token",
		mcp.WithDescription(
			"Create an upload or download transfer link "+
				"for a package.",
		),
		mcp.WithString("portal_id",
			mcp.Description("Portal UUID"),
			mcp.Required(),
		),
		mcp.WithString("package_id",
			mcp.Description("Package ID"),
			mcp.Required(),
		),
		mcp.WithString("email",
			mcp.Description(
				"Email of the user issued the token",
			),
		),
		mcp.WithArray("grants",
			mcp.Description(
				"Grant: upload or download",
			),
			mcp.Required(),
			mcp.WithStringEnumItems([]string{
				"upload", "download",
			}),
		),
		mcp.WithString("expires_on",
			mcp.Description(
				"ISO 8601 expiry date-time",
			),
		),
		mcp.WithString("destination_path",
			mcp.Description(
				"Upload subdirectory on share portals",
			),
		),
		mcp.WithArray("notifications",
			mcp.Description(
				"Webhooks for token lifecycle events",
			),
			mcp.Items(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"type": map[string]any{
						"type": "string",
					},
					"url": map[string]any{
						"type": "string",
					},
				},
				"required": []string{"url"},
			}),
		),
		mcp.WithBoolean("is_reusable",
			mcp.Description(
				"Allow download links to be reused",
			),
		),
	)
}

func createPackageTokenHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portalID, packageID, errResult := packageArgs(args)

		if errResult != nil {
			return errResult, nil
		}

		token := client.ParseTokenArgs(args)

		if len(token.Grants) == 0 {
			return mcp.NewToolResultError(
				"grants is required",
			), nil
		}

		result, err := c.CreatePackageToken(
			portalID, packageID, token,
		)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(
			client.FormatJSON(result),
		), nil
	}
}

// --- Subscription Tools ---

func createPortalSubscriptionTool() mcp.Tool {
	return mcp.NewTool("create_portal_subscription",
		mcp.WithDescription(
			"Subscribe a portal's events to a webhook URL.",
		),
		mcp.WithString("portal_id",
			mcp.Description("Portal UUID"),
			mcp.Required(),
		),
		mcp.WithString("url",
			mcp.Description(
				"Webhook URL that receives events",
			),
			mcp.Required(),
		),
		mcp.WithString("type",
			mcp.Description("Subscription type"),
			mcp.WithStringEnumItems(
				[]string{"webhook"},
			),
		),
	)
}

func createPortalSubscriptionHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portalID, _ := args["portal_id"].(string)

		if portalID == "" {
			return mcp.NewToolResultError(
				"portal_id is required",
			), nil
		}

		sub := client.ParseSubscriptionArgs(args)

		if sub.Details.URL == "" {
			return mcp.NewToolResultError(
				"url is required",
			), nil
		}

		result, err := c.CreatePortalSubscription(
			portalID, sub,
		)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(
			client.FormatJSON(result),
		), nil
	}
}

func listPortalSubscriptionsTool() mcp.Tool {
	return mcp.NewTool("list_portal_subscriptions",
		mcp.WithDescription(
			"List a portal's event subscriptions.",
		),
		mcp.WithString("portal_id",
			mcp.Description("Portal UUID"),
			mcp.Required(),
		),
	)
}

func listPortalSubscriptionsHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portalID, _ := args["portal_id"].(string)

		if portalID == "" {
			return mcp.NewToolResultError(
				"portal_id is required",
			), nil
		}

		subs, err := c.ListPortalSubscriptions(portalID)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(
			client.FormatJSON(subs),
		), nil
	}
}

func deletePortalSubscriptionTool() mcp.Tool {
	return mcp.NewTool("delete_portal_subscription",
		mcp.WithDescription(
			"Delete a portal event subscription.",
		),
		mcp.WithString("portal_id",
			mcp.Description("Portal UUID"),
			mcp.Required(),
		),
		mcp.WithString("subscription_id",
			mcp.Description("Subscription UUID"),
			mcp.Required(),
		),
	)
}

func deletePortalSubscriptionHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portalID, _ := args["portal_id"].(string)
		subscriptionID, _ := args["subscription_id"].(string)

		if portalID == "" || subscriptionID == "" {
			return mcp.NewToolResultError(
				"portal_id and subscription_id required",
			), nil
		}

		if err := c.DeletePortalSubscription(
			portalID, subscriptionID,
		); err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(fmt.Sprintf(
			"Subscription %s deleted from portal %s",
			subscriptionID, portalID,
		)), nil
	}
}

// --- Transfer Tools ---

func listTransfersTool() mcp.Tool {
	return mcp.NewTool("list_transfers",
		mcp.WithDescription(
			"List active transfers.",
		),
		mcp.WithString("portal_id",
			mcp.Description(
				"Optional portal UUID filter",
			),
		),
	)
}

func listTransfersHandler(
	c *client.Client,
) server.ToolHandlerFunc {
	return func(
		ctx context.Context,
		req mcp.CallToolRequest,
	) (*mcp.CallToolResult, error) {
		args, _ := req.Params.Arguments.(map[string]any)
		portalID, _ := args["portal_id"].(string)

		transfers, err := c.ListTransfers(portalID)
		if err != nil {
			return mcp.NewToolResultError(
				err.Error(),
			), nil
		}

		return mcp.NewToolResultText(
			client.FormatJSON(transfers),
		), nil
	}
}

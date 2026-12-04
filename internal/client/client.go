package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
)

const DefaultBaseURL = "https://api.mediashuttle.com/v1"

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewClient returns a Client configured for the given API key.
func NewClient(apiKey string) *Client {
	return &Client{
		baseURL:    DefaultBaseURL,
		apiKey:     apiKey,
		httpClient: &http.Client{},
	}
}

func (c *Client) doRequest(
	method, path string, body any,
) ([]byte, error) {
	var bodyReader io.Reader

	contentType := ""

	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf(
				"marshal request body: %w", err,
			)
		}
		bodyReader = bytes.NewReader(data)
		contentType = "application/json"
	}

	return c.doRaw(method, path, bodyReader, contentType)
}

// doRaw executes a request with a pre-built body and content type.
func (c *Client) doRaw(
	method, path string, body io.Reader, contentType string,
) ([]byte, error) {
	req, err := http.NewRequest(
		method, c.baseURL+path, body,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"create request: %w", err,
		)
	}

	req.Header.Set("Authorization", c.apiKey)
	req.Header.Set("Accept", "application/json")

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf(
			"execute request: %w", err,
		)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf(
			"read response body: %w", err,
		)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var apiErr APIError
		if json.Unmarshal(data, &apiErr) == nil &&
			apiErr.Message != "" {
			return nil, fmt.Errorf(
				"API error %d: %s",
				resp.StatusCode, apiErr.Message,
			)
		}
		return nil, fmt.Errorf(
			"API error %d: %s",
			resp.StatusCode, string(data),
		)
	}

	return data, nil
}

// ListPortals returns all portals, optionally filtered by URL.
func (c *Client) ListPortals(
	urlFilter string,
) (*PortalList, error) {
	path := "/portals"

	if urlFilter != "" {
		path += "?url=" + url.QueryEscape(urlFilter)
	}

	data, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var result PortalList
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// CreatePortal creates a new portal and returns it.
func (c *Client) CreatePortal(
	portal Portal,
) (*Portal, error) {
	data, err := c.doRequest("POST", "/portals", portal)
	if err != nil {
		return nil, err
	}

	var result Portal
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// UpdatePortal patches a portal and returns the result.
func (c *Client) UpdatePortal(
	portalID string, update UpdatePortal,
) (*Portal, error) {
	data, err := c.doRequest(
		"PATCH", "/portals/"+portalID, update,
	)
	if err != nil {
		return nil, err
	}

	var result Portal
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// ListPortalUsers returns all members of a portal.
func (c *Client) ListPortalUsers(
	portalID string,
) (*PortalMemberResponse, error) {
	data, err := c.doRequest(
		"GET", "/portals/"+portalID+"/users", nil,
	)
	if err != nil {
		return nil, err
	}

	var result PortalMemberResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// GetPortalUser returns a single portal member.
func (c *Client) GetPortalUser(
	portalID, email string,
) (*ResponseForPortalMember, error) {
	path := "/portals/" + portalID +
		"/users/" + url.PathEscape(email)

	data, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var result ResponseForPortalMember
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// AddPortalUser adds a user to a portal.
func (c *Client) AddPortalUser(
	portalID string, member PortalMember,
) error {
	path := "/portals/" + portalID + "/users"

	// Adding never clears an expiry.
	if string(member.ExpiresOn) == "null" {
		member.ExpiresOn = nil
	}

	_, err := c.doRequest("POST", path, member)

	return err
}

// UpdatePortalUser updates a portal member's role or permissions.
func (c *Client) UpdatePortalUser(
	portalID, email string, member PortalMember,
) error {
	path := "/portals/" + portalID +
		"/users/" + url.PathEscape(email)
	_, err := c.doRequest("PUT", path, member)

	return err
}

// RemovePortalUser removes a user from a portal and returns the
// removed record when the API provides one.
func (c *Client) RemovePortalUser(
	portalID, email string,
) (*ResponseForPortalMember, error) {
	path := "/portals/" + portalID +
		"/users/" + url.PathEscape(email)

	data, err := c.doRequest("DELETE", path, nil)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return nil, nil
	}

	var result ResponseForPortalMember
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// ListPortalStorage returns storage assigned to a portal.
func (c *Client) ListPortalStorage(
	portalID string,
) (*PortalStorageList, error) {
	path := "/portals/" + portalID + "/storage"

	data, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var result PortalStorageList
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// AssignPortalStorage assigns storage to a portal.
func (c *Client) AssignPortalStorage(
	portalID, storageID string, ps PortalStorage,
) error {
	path := "/portals/" + portalID +
		"/storage/" + storageID
	_, err := c.doRequest("PUT", path, ps)

	return err
}

// ListStorage returns all storage locations, optionally filtered by
// installation key.
func (c *Client) ListStorage(
	installationKey string,
) (*StorageList, error) {
	path := "/storage"

	if installationKey != "" {
		path += "?installationKey=" +
			url.QueryEscape(installationKey)
	}

	data, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var result StorageList
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// CreateStorage creates a JSON-based storage location.
func (c *Client) CreateStorage(
	storage NewStorage,
) (*Storage, error) {
	data, err := c.doRequest("POST", "/storage", storage)
	if err != nil {
		return nil, err
	}

	var result Storage
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// CreateGCSStorage creates a Google Cloud Storage location using a
// multipart service account key upload.
func (c *Client) CreateGCSStorage(
	storage NewGCSStorage,
) (*Storage, error) {
	var buf bytes.Buffer

	writer := multipart.NewWriter(&buf)

	if err := writer.WriteField("type", "gcs"); err != nil {
		return nil, fmt.Errorf(
			"write type field: %w", err,
		)
	}
	if err := writer.WriteField(
		"bucket", storage.Bucket,
	); err != nil {
		return nil, fmt.Errorf(
			"write bucket field: %w", err,
		)
	}

	for _, relay := range storage.Relays {
		if err := writer.WriteField("relays", relay); err != nil {
			return nil, fmt.Errorf(
				"write relay field: %w", err,
			)
		}
	}

	part, err := writer.CreateFormFile(
		"credentialsFile", "credentials.json",
	)
	if err != nil {
		return nil, fmt.Errorf(
			"create credentials part: %w", err,
		)
	}

	if _, err := part.Write(
		[]byte(storage.CredentialsJSON),
	); err != nil {
		return nil, fmt.Errorf(
			"write credentials part: %w", err,
		)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf(
			"close multipart body: %w", err,
		)
	}

	data, err := c.doRaw(
		"POST", "/storage", &buf,
		writer.FormDataContentType(),
	)
	if err != nil {
		return nil, err
	}

	var result Storage
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// CreatePackage creates an empty package on a portal.
func (c *Client) CreatePackage(
	portalID string, pkg CreatePackage,
) (*Package, error) {
	path := "/portals/" + url.PathEscape(portalID) +
		"/packages"

	data, err := c.doRequest("POST", path, pkg)
	if err != nil {
		return nil, err
	}

	var result Package
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// GetPackage returns a package's metadata.
func (c *Client) GetPackage(
	portalID, packageID string,
) (*Package, error) {
	path := "/portals/" + url.PathEscape(portalID) +
		"/packages/" + url.PathEscape(packageID)

	data, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var result Package
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// ListPackageFiles returns the files contained in a package.
func (c *Client) ListPackageFiles(
	portalID, packageID string,
) (*PackageFileSet, error) {
	path := "/portals/" + url.PathEscape(portalID) +
		"/packages/" + url.PathEscape(packageID) + "/files"

	data, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var result PackageFileSet
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// AddPackageFiles adds files to an empty package.
func (c *Client) AddPackageFiles(
	portalID, packageID string, files []PackageFile,
) (*PackageFileSet, error) {
	path := "/portals/" + url.PathEscape(portalID) +
		"/packages/" + url.PathEscape(packageID) + "/files"

	set := PackageFileSet{Files: files}

	data, err := c.doRequest("PUT", path, set)
	if err != nil {
		return nil, err
	}

	var result PackageFileSet
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// ListPackageEvents returns the transfer event log for a package.
func (c *Client) ListPackageEvents(
	portalID, packageID string,
) (*PackageEventList, error) {
	path := "/portals/" + url.PathEscape(portalID) +
		"/packages/" + url.PathEscape(packageID) + "/events"

	data, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var result PackageEventList
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// CreatePackageToken creates a transfer link for a package.
func (c *Client) CreatePackageToken(
	portalID, packageID string, token PackageTokenRequest,
) (*PackageTokenResponse, error) {
	path := "/portals/" + url.PathEscape(portalID) +
		"/packages/" + url.PathEscape(packageID) + "/tokens"

	data, err := c.doRequest("POST", path, token)
	if err != nil {
		return nil, err
	}

	var result PackageTokenResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// CreatePortalSubscription subscribes a portal to webhook events.
func (c *Client) CreatePortalSubscription(
	portalID string, sub PortalSubscription,
) (*PortalSubscription, error) {
	path := "/portals/" + url.PathEscape(portalID) +
		"/subscriptions"

	data, err := c.doRequest("POST", path, sub)
	if err != nil {
		return nil, err
	}

	var result PortalSubscription
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// ListPortalSubscriptions returns a portal's subscriptions.
func (c *Client) ListPortalSubscriptions(
	portalID string,
) ([]PortalSubscription, error) {
	path := "/portals/" + url.PathEscape(portalID) +
		"/subscriptions"

	data, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var result []PortalSubscription
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return result, nil
}

// DeletePortalSubscription removes a subscription from a portal.
func (c *Client) DeletePortalSubscription(
	portalID, subscriptionID string,
) error {
	path := "/portals/" + url.PathEscape(portalID) +
		"/subscriptions/" + url.PathEscape(subscriptionID)

	_, err := c.doRequest("DELETE", path, nil)

	return err
}

// GetStorage returns a single storage location.
func (c *Client) GetStorage(
	storageID string,
) (*Storage, error) {
	data, err := c.doRequest(
		"GET", "/storage/"+url.PathEscape(storageID), nil,
	)
	if err != nil {
		return nil, err
	}

	var result Storage
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// ListTransfers returns active transfers, optionally filtered by portal.
func (c *Client) ListTransfers(
	portalID string,
) (*TransferList, error) {
	path := "/transfers?state=active"

	if portalID != "" {
		path += "&portalId=" +
			url.QueryEscape(portalID)
	}

	data, err := c.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}

	var result TransferList
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf(
			"decode response: %w", err,
		)
	}

	return &result, nil
}

// ParsePortalArgs extracts a Portal from MCP tool arguments.
func ParsePortalArgs(args map[string]any) Portal {
	p := Portal{}

	if v, ok := args["name"].(string); ok {
		p.Name = v
	}
	if v, ok := args["url"].(string); ok {
		p.URL = v
	}
	if v, ok := args["type"].(string); ok {
		p.Type = v
	}
	if v, ok := args["notify_members"].(bool); ok {
		p.NotifyMembers = &v
	}

	auth := &Authentication{}
	hasAuth := false

	if v, ok := args["media_shuttle_auth"].(bool); ok {
		auth.MediaShuttle = v
		hasAuth = true
	}
	if v, ok := args["saml_auth"].(bool); ok {
		auth.SAML = v
		hasAuth = true
	}

	if hasAuth {
		p.Authentication = auth
	}

	linkAuth := &LinkAuth{}
	hasLinkAuth := false

	if v, ok := args["allow_unauthenticated_uploads"].(bool); ok {
		linkAuth.AllowUnauthUploads = &v
		hasLinkAuth = true
	}
	if v, ok := args["allow_unauthenticated_downloads"].(bool); ok {
		linkAuth.AllowUnauthDownloads = &v
		hasLinkAuth = true
	}

	if hasLinkAuth {
		p.LinkAuth = linkAuth
	}

	p.ContactForm = ParseContactFormArgs(args)

	if v, ok := args["saml_home_folder"].(string); ok {
		p.SAMLHomeFolder = v
	}
	if v, ok := args["restricted_saml_home_folder"].(string); ok {
		p.RestrictedSAMLHomeFolder = v
	}

	return p
}

// ParseUpdatePortalArgs extracts an UpdatePortal from MCP arguments.
func ParseUpdatePortalArgs(args map[string]any) UpdatePortal {
	u := UpdatePortal{}

	if v, ok := args["name"].(string); ok {
		u.Name = v
	}
	if v, ok := args["url"].(string); ok {
		u.URL = v
	}
	if v, ok := args["saml_home_folder"].(string); ok {
		u.SAMLHomeFolder = v
	}
	if v, ok := args["restricted_saml_home_folder"].(string); ok {
		u.RestrictedSAMLHomeFolder = v
	}

	auth := &Authentication{}
	hasAuth := false

	if v, ok := args["media_shuttle_auth"].(bool); ok {
		auth.MediaShuttle = v
		hasAuth = true
	}
	if v, ok := args["saml_auth"].(bool); ok {
		auth.SAML = v
		hasAuth = true
	}

	if hasAuth {
		u.Authentication = auth
	}

	linkAuth := &LinkAuth{}
	hasLinkAuth := false

	if v, ok := args["allow_unauthenticated_uploads"].(bool); ok {
		linkAuth.AllowUnauthUploads = &v
		hasLinkAuth = true
	}
	if v, ok := args["allow_unauthenticated_downloads"].(bool); ok {
		linkAuth.AllowUnauthDownloads = &v
		hasLinkAuth = true
	}

	if hasLinkAuth {
		u.LinkAuth = linkAuth
	}

	if v, ok := args["notify_members"].(bool); ok {
		u.NotifyMembers = &v
	}

	u.ContactForm = ParseContactFormArgs(args)

	return u
}

// ParseContactFormArgs extracts a contact form from MCP arguments.
func ParseContactFormArgs(args map[string]any) *ContactForm {
	cf := &ContactForm{}
	hasForm := false

	if v, ok := args["contact_form_url"].(string); ok {
		cf.URL = v
		hasForm = true
	}
	if v, ok := toInt64(args["contact_form_width"]); ok {
		width := int(v)
		cf.Width = &width
		hasForm = true
	}
	if v, ok := toInt64(args["contact_form_height"]); ok {
		height := int(v)
		cf.Height = &height
		hasForm = true
	}

	if !hasForm {
		return nil
	}

	return cf
}

// ParseMemberArgs extracts a PortalMember from MCP tool arguments.
func ParseMemberArgs(args map[string]any) PortalMember {
	m := PortalMember{}

	if v, ok := args["email"].(string); ok {
		m.Email = v
	}
	if v, ok := args["role"].(string); ok {
		m.Role = v
	}

	// A nil or empty expiry clears the existing expiry.
	if v, ok := args["expires_on"]; ok {
		if s, ok := v.(string); ok && s != "" {
			if raw, err := json.Marshal(s); err == nil {
				m.ExpiresOn = raw
			}
		} else {
			m.ExpiresOn = json.RawMessage("null")
		}
	}

	perms := &PortalPermissions{}
	hasPerms := false

	if v, ok := args["can_send_to_member"].(bool); ok {
		perms.CanSendToMember = &v
		hasPerms = true
	}
	if v, ok := args["can_send_to_non_member"].(bool); ok {
		perms.CanSendToNonMember = &v
		hasPerms = true
	}
	if v, ok := args["can_receive"].(bool); ok {
		perms.CanReceive = &v
		hasPerms = true
	}
	if v, ok := args["can_send_from_share"].(bool); ok {
		perms.CanSendFromShare = &v
		hasPerms = true
	}
	if v, ok := args["can_deliver_automatically"].(bool); ok {
		perms.CanAutoDeliver = &v
		hasPerms = true
	}
	if v, ok := args["can_submit"].(bool); ok {
		perms.CanSubmit = &v
		hasPerms = true
	}

	if v, ok := args["folders"].([]any); ok {
		if folders := parseFolders(v); len(folders) > 0 {
			perms.Folders = folders
			hasPerms = true
		}
	}

	if hasPerms {
		m.Perms = perms
	}

	return m
}

// parseFolders converts folder arguments into portal folders.
func parseFolders(items []any) []PortalFolder {
	folders := make([]PortalFolder, 0, len(items))

	for _, item := range items {
		args, ok := item.(map[string]any)
		if !ok {
			continue
		}

		folders = append(folders, parseFolder(args))
	}

	return folders
}

// parseFolder converts one folder argument into a portal folder.
func parseFolder(args map[string]any) PortalFolder {
	f := PortalFolder{}

	if v, ok := args["path"].(string); ok {
		f.Path = v
	}
	if v, ok := args["user_home"].(bool); ok {
		f.UserHome = &v
	}
	if v, ok := args["can_upload"].(bool); ok {
		f.CanUpload = &v
	}
	if v, ok := args["can_download"].(bool); ok {
		f.CanDownload = &v
	}
	if v, ok := args["can_do_file_operations"].(bool); ok {
		f.CanDoFileOperations = &v
	}

	return f
}

// ParseStorageArgs extracts NewStorage fields from MCP arguments.
func ParseStorageArgs(args map[string]any) NewStorage {
	storage := NewStorage{}

	if v, ok := args["type"].(string); ok {
		storage.Type = v
	}
	if v, ok := args["relays"].([]any); ok {
		storage.Relays = toStrings(v)
	}
	if v, ok := args["configuration"].(map[string]any); ok {
		storage.Configuration = v
	}

	return storage
}

// ParsePackageArgs extracts a package request from MCP arguments.
func ParsePackageArgs(args map[string]any) CreatePackage {
	pkg := CreatePackage{}

	if v, ok := args["password"].(string); ok {
		pkg.Password = v
	}

	return pkg
}

// ParsePackageFiles extracts package files from MCP arguments.
func ParsePackageFiles(args map[string]any) []PackageFile {
	items, ok := args["files"].([]any)
	if !ok {
		return nil
	}

	files := make([]PackageFile, 0, len(items))

	for _, item := range items {
		entry, ok := item.(map[string]any)
		if !ok {
			continue
		}

		file := PackageFile{}

		if v, ok := entry["path"].(string); ok {
			file.Path = v
		}
		if v, ok := entry["is_directory"].(bool); ok {
			file.IsDirectory = v
		}
		if v, ok := toInt64(entry["size"]); ok {
			file.Size = v
		}

		files = append(files, file)
	}

	return files
}

// ParseTokenArgs extracts a package token request from MCP arguments.
func ParseTokenArgs(args map[string]any) PackageTokenRequest {
	token := PackageTokenRequest{}

	if v, ok := args["email"].(string); ok && v != "" {
		token.User = &TokenUser{Email: v}
	}
	if v, ok := args["grants"].([]any); ok {
		token.Grants = toStrings(v)
	}
	if v, ok := args["expires_on"].(string); ok {
		token.ExpiresOn = v
	}
	if v, ok := args["destination_path"].(string); ok {
		token.DestinationPath = v
	}
	if v, ok := args["is_reusable"].(bool); ok {
		token.IsReusable = &v
	}
	if v, ok := args["notifications"].([]any); ok {
		token.Notifications = parseNotifications(v)
	}

	return token
}

// ParseSubscriptionArgs extracts a webhook subscription from MCP
// arguments.
func ParseSubscriptionArgs(args map[string]any) PortalSubscription {
	sub := PortalSubscription{Type: "webhook"}

	if v, ok := args["type"].(string); ok && v != "" {
		sub.Type = v
	}
	if v, ok := args["url"].(string); ok {
		sub.Details.URL = v
	}

	return sub
}

// toStrings converts an argument array into a string slice.
func toStrings(items []any) []string {
	values := make([]string, 0, len(items))

	for _, item := range items {
		if s, ok := item.(string); ok {
			values = append(values, s)
		}
	}

	return values
}

// toInt64 converts a numeric argument into an int64.
func toInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case int64:
		return n, true
	case int:
		return int64(n), true
	}

	return 0, false
}

// parseNotifications converts notification arguments into webhooks.
func parseNotifications(items []any) []TokenNotification {
	notifications := make(
		[]TokenNotification, 0, len(items),
	)

	for _, item := range items {
		args, ok := item.(map[string]any)
		if !ok {
			continue
		}

		n := TokenNotification{}

		if v, ok := args["type"].(string); ok {
			n.Type = v
		}
		if v, ok := args["url"].(string); ok {
			n.URL = v
		}

		notifications = append(notifications, n)
	}

	return notifications
}

// FormatJSON returns pretty-printed JSON or a fallback string.
func FormatJSON(v any) string {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprintf("%v", v)
	}

	return string(data)
}

// JoinNonEmpty joins non-empty strings with ", ".
func JoinNonEmpty(parts ...string) string {
	nonEmpty := make([]string, 0, len(parts))

	for _, p := range parts {
		if p != "" {
			nonEmpty = append(nonEmpty, p)
		}
	}

	return strings.Join(nonEmpty, ", ")
}

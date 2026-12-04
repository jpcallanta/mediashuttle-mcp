package client

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestParsePortalArgs_EmptyArgs(t *testing.T) {
	got := ParsePortalArgs(map[string]any{})

	if got != (Portal{}) {
		t.Errorf("want empty Portal, got %+v", got)
	}
}

func TestParsePortalArgs_NameAndType(t *testing.T) {
	args := map[string]any{
		"name": "Test Portal",
		"type": "share",
	}
	got := ParsePortalArgs(args)

	if got.Name != "Test Portal" {
		t.Errorf("want Name 'Test Portal', got %q", got.Name)
	}
	if got.Type != "share" {
		t.Errorf("want Type 'share', got %q", got.Type)
	}
}

func TestParsePortalArgs_AllFields(t *testing.T) {
	args := map[string]any{
		"name":                            "Full Portal",
		"url":                             "test.mediashuttle.com",
		"type":                            "send",
		"notify_members":                  true,
		"media_shuttle_auth":              true,
		"saml_auth":                       false,
		"allow_unauthenticated_uploads":   true,
		"allow_unauthenticated_downloads": false,
	}
	got := ParsePortalArgs(args)

	if got.Name != "Full Portal" {
		t.Errorf("want Name, got %q", got.Name)
	}
	if got.URL != "test.mediashuttle.com" {
		t.Errorf("want URL, got %q", got.URL)
	}
	if got.Type != "send" {
		t.Errorf("want Type, got %q", got.Type)
	}
	if got.NotifyMembers == nil || !*got.NotifyMembers {
		t.Error("want NotifyMembers true")
	}
	if got.Authentication == nil {
		t.Fatal("want Authentication non-nil")
	}
	if !got.Authentication.MediaShuttle {
		t.Error("want MediaShuttle true")
	}
	if got.LinkAuth == nil {
		t.Fatal("want LinkAuth non-nil")
	}
	if got.LinkAuth.AllowUnauthUploads == nil ||
		!*got.LinkAuth.AllowUnauthUploads {
		t.Error("want AllowUnauthUploads true")
	}
}

func TestParseMemberArgs_EmptyArgs(t *testing.T) {
	got := ParseMemberArgs(map[string]any{})

	if !reflect.DeepEqual(got, PortalMember{}) {
		t.Errorf("want empty, got %+v", got)
	}
}

func TestParseMemberArgs_EmailOnly(t *testing.T) {
	args := map[string]any{
		"email": "user@example.com",
	}
	got := ParseMemberArgs(args)

	if got.Email != "user@example.com" {
		t.Errorf("want email, got %q", got.Email)
	}
}

func TestParseMemberArgs_AllFields(t *testing.T) {
	args := map[string]any{
		"email":                     "admin@example.com",
		"role":                      "Ops",
		"expires_on":                "2025-12-31T23:59:59.000Z",
		"can_send_to_member":        true,
		"can_send_to_non_member":    false,
		"can_receive":               true,
		"can_send_from_share":       true,
		"can_deliver_automatically": true,
		"can_submit":                false,
	}
	got := ParseMemberArgs(args)

	if got.Email != "admin@example.com" {
		t.Errorf("want email, got %q", got.Email)
	}
	if got.Role != "Ops" {
		t.Errorf("want role Ops, got %q", got.Role)
	}
	if string(got.ExpiresOn) !=
		`"2025-12-31T23:59:59.000Z"` {
		t.Errorf("want expiry string, got %s", got.ExpiresOn)
	}
	if got.Perms == nil {
		t.Fatal("want Perms non-nil")
	}
	if got.Perms.CanSendToMember == nil ||
		!*got.Perms.CanSendToMember {
		t.Error("want CanSendToMember true")
	}
}

func TestParseMemberArgs_ClearExpiry_SetsNull(t *testing.T) {
	args := map[string]any{
		"email":      "user@example.com",
		"expires_on": "",
	}
	got := ParseMemberArgs(args)

	if string(got.ExpiresOn) != "null" {
		t.Errorf("want null expiry, got %s", got.ExpiresOn)
	}
}

func TestParseMemberArgs_Folders_Parsed(t *testing.T) {
	args := map[string]any{
		"email": "user@example.com",
		"folders": []any{
			map[string]any{
				"path":                   "/",
				"user_home":              true,
				"can_upload":             true,
				"can_download":           false,
				"can_do_file_operations": true,
			},
		},
	}
	got := ParseMemberArgs(args)

	if got.Perms == nil {
		t.Fatal("want Perms non-nil")
	}
	if len(got.Perms.Folders) != 1 {
		t.Fatalf(
			"want 1 folder, got %d",
			len(got.Perms.Folders),
		)
	}

	f := got.Perms.Folders[0]
	if f.Path != "/" {
		t.Errorf("want path '/', got %q", f.Path)
	}
	if f.UserHome == nil || !*f.UserHome {
		t.Error("want UserHome true")
	}
	if f.CanUpload == nil || !*f.CanUpload {
		t.Error("want CanUpload true")
	}
	if f.CanDownload == nil || *f.CanDownload {
		t.Error("want CanDownload false")
	}
	if f.CanDoFileOperations == nil ||
		!*f.CanDoFileOperations {
		t.Error("want CanDoFileOperations true")
	}
}

func TestPortalPermissions_MarshalJSON_FolderKeys(t *testing.T) {
	yes := true

	perms := PortalPermissions{
		Folders: []PortalFolder{
			{Path: "/", UserHome: &yes, CanUpload: &yes},
		},
	}

	data, err := json.Marshal(perms)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	got := string(data)
	for _, key := range []string{
		`"path":"/"`, `"userHome":true`,
		`"canUpload":true`,
	} {
		if !strings.Contains(got, key) {
			t.Errorf("want %s in %s", key, got)
		}
	}
}

func TestClient_ListPortals_Success(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			if r.Header.Get("Authorization") != "test-key" {
				t.Errorf(
					"want auth 'test-key', got %q",
					r.Header.Get("Authorization"),
				)
				http.Error(w,
					`{"message":"unauthorized"}`,
					http.StatusUnauthorized,
				)
				return
			}

			if r.URL.Path != "/portals" {
				t.Errorf(
					"want path /portals, got %s",
					r.URL.Path,
				)
				http.Error(w,
					`{"message":"not found"}`,
					http.StatusNotFound,
				)
				return
			}

			w.Header().Set(
				"Content-Type", "application/json",
			)
			json.NewEncoder(w).Encode(PortalList{
				Items: []Portal{
					{ID: "p1", Name: "P1", Type: "share"},
					{ID: "p2", Name: "P2", Type: "send"},
				},
			})
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "test-key",
		httpClient: srv.Client(),
	}
	portals, err := c.ListPortals("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(portals.Items) != 2 {
		t.Fatalf(
			"want 2 portals, got %d",
			len(portals.Items),
		)
	}
	if portals.Items[0].Name != "P1" {
		t.Errorf(
			"want first name 'P1', got %q",
			portals.Items[0].Name,
		)
	}
}

func TestClient_ListPortals_WithFilter(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			urlFilter := r.URL.Query().Get("url")
			if urlFilter != "test.mediashuttle.com" {
				t.Errorf(
					"want filter, got %q",
					urlFilter,
				)
			}

			w.Header().Set(
				"Content-Type", "application/json",
			)
			json.NewEncoder(w).Encode(
				PortalList{Items: []Portal{}},
			)
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	_, err := c.ListPortals("test.mediashuttle.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClient_CreatePortal_Success(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			if r.Method != "POST" {
				t.Errorf(
					"want POST, got %s", r.Method,
				)
			}

			var body Portal
			if err := json.NewDecoder(
				r.Body,
			).Decode(&body); err != nil {
				t.Fatalf("decode: %v", err)
			}

			if body.Name != "New Portal" {
				t.Errorf(
					"want name 'New Portal', got %q",
					body.Name,
				)
			}

			w.Header().Set(
				"Content-Type", "application/json",
			)
			json.NewEncoder(w).Encode(Portal{
				ID:   "new-id",
				Name: body.Name,
				Type: body.Type,
			})
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	result, err := c.CreatePortal(
		Portal{Name: "New Portal", Type: "share"},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID != "new-id" {
		t.Errorf(
			"want ID 'new-id', got %q", result.ID,
		)
	}
}

func TestClient_UpdatePortal_Success(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			if r.Method != "PATCH" {
				t.Errorf(
					"want PATCH, got %s", r.Method,
				)
			}

			want := "/portals/portal-123"
			if r.URL.Path != want {
				t.Errorf("want %s, got %s",
					want, r.URL.Path,
				)
			}

			w.Header().Set(
				"Content-Type", "application/json",
			)
			json.NewEncoder(w).Encode(Portal{
				ID:   "portal-123",
				Name: "Updated",
			})
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	result, err := c.UpdatePortal(
		"portal-123", UpdatePortal{Name: "Updated"},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Name != "Updated" {
		t.Errorf(
			"want name 'Updated', got %q",
			result.Name,
		)
	}
}

func TestClient_ListPortalUsers_Success(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			want := "/portals/p1/users"
			if r.URL.Path != want {
				t.Errorf("want %s, got %s",
					want, r.URL.Path,
				)
			}

			w.Header().Set(
				"Content-Type", "application/json",
			)
			json.NewEncoder(w).Encode(
				PortalMemberResponse{
					Items: []PortalMemberListItem{
						{
							Email:       "a@test.com",
							LastLoginOn: "2025-01-01T00:00:00Z",
						},
						{Email: "b@test.com"},
					},
				},
			)
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	users, err := c.ListPortalUsers("p1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(users.Items) != 2 {
		t.Fatalf(
			"want 2 users, got %d",
			len(users.Items),
		)
	}
}

func TestClient_AddPortalUser_Success(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			if r.Method != "POST" {
				t.Errorf(
					"want POST, got %s", r.Method,
				)
			}

			want := "/portals/p1/users"
			if r.URL.Path != want {
				t.Errorf("want %s, got %s",
					want, r.URL.Path,
				)
			}

			var body PortalMember
			if err := json.NewDecoder(
				r.Body,
			).Decode(&body); err != nil {
				t.Fatalf("decode: %v", err)
			}

			if body.Email != "new@test.com" {
				t.Errorf("want email, got %q",
					body.Email,
				)
			}

			w.WriteHeader(http.StatusOK)
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	err := c.AddPortalUser("p1", PortalMember{
		Email: "new@test.com",
		Role:  "Member",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClient_AddPortalUser_NullExpiryOmitted(t *testing.T) {
	var raw map[string]any

	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			if err := json.NewDecoder(
				r.Body,
			).Decode(&raw); err != nil {
				t.Fatalf("decode: %v", err)
			}

			w.WriteHeader(http.StatusOK)
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	err := c.AddPortalUser("p1", PortalMember{
		Email:     "new@test.com",
		ExpiresOn: json.RawMessage("null"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, ok := raw["expiresOn"]; ok {
		t.Errorf("want expiresOn omitted, got %v", raw)
	}
}

func TestClient_UpdatePortalUser_ClearExpiry_SendsNull(
	t *testing.T,
) {
	var raw map[string]any

	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			if r.Method != "PUT" {
				t.Errorf(
					"want PUT, got %s", r.Method,
				)
			}

			if err := json.NewDecoder(
				r.Body,
			).Decode(&raw); err != nil {
				t.Fatalf("decode: %v", err)
			}

			w.WriteHeader(http.StatusOK)
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	err := c.UpdatePortalUser("p1", "user@test.com",
		PortalMember{
			ExpiresOn: json.RawMessage("null"),
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	value, ok := raw["expiresOn"]
	if !ok {
		t.Fatal("want expiresOn present")
	}
	if value != nil {
		t.Errorf("want expiresOn null, got %v", value)
	}
}

func TestClient_RemovePortalUser_Success(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			if r.Method != "DELETE" {
				t.Errorf(
					"want DELETE, got %s", r.Method,
				)
			}

			want := "/portals/p1/users/user@test.com"
			if r.URL.Path != want {
				t.Errorf("want %s, got %s",
					want, r.URL.Path,
				)
			}

			w.WriteHeader(http.StatusOK)
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	_, err := c.RemovePortalUser("p1", "user@test.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClient_RemovePortalUser_ReturnsRecord(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			w.Header().Set(
				"Content-Type", "application/json",
			)
			json.NewEncoder(w).Encode(
				ResponseForPortalMember{
					Email: "user@test.com",
					Role:  "Member",
				},
			)
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	removed, err := c.RemovePortalUser(
		"p1", "user@test.com",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if removed == nil {
		t.Fatal("want removed record, got nil")
	}
	if removed.Email != "user@test.com" {
		t.Errorf(
			"want email, got %q", removed.Email,
		)
	}
}

func TestClient_RemovePortalUser_NoContent(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			w.WriteHeader(http.StatusNoContent)
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	removed, err := c.RemovePortalUser(
		"p1", "user@test.com",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if removed != nil {
		t.Errorf("want nil record, got %+v", removed)
	}
}

func TestClient_ListPortalUsers_ErrorBody(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			w.Header().Set(
				"Content-Type", "application/json",
			)
			w.Write([]byte(`{"items":[],"error":` +
				`{"statuscode":500,"message":"boom"}}`))
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	users, err := c.ListPortalUsers("p1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if users.Error == nil {
		t.Fatal("want error body, got nil")
	}
	if users.Error.StatusCode != 500 {
		t.Errorf(
			"want status 500, got %d",
			users.Error.StatusCode,
		)
	}
}

func TestClient_APIError(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			w.Header().Set(
				"Content-Type", "application/json",
			)
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(APIError{
				StatusCode: 404,
				Error:      "Not Found",
				Message:    "Portal not found",
			})
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	_, err := c.ListPortals("")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestClient_ListTransfers_Success(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			if r.URL.Path != "/transfers" {
				t.Errorf(
					"want /transfers, got %s",
					r.URL.Path,
				)
			}

			state := r.URL.Query().Get("state")
			if state != "active" {
				t.Errorf(
					"want state=active, got %s",
					state,
				)
			}

			w.Header().Set(
				"Content-Type", "application/json",
			)
			json.NewEncoder(w).Encode(TransferList{
				Items: []Transfer{{
					ID:        "t1",
					Direction: "upload",
					State:     "active",
				}},
			})
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	transfers, err := c.ListTransfers("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(transfers.Items) != 1 {
		t.Fatalf(
			"want 1 transfer, got %d",
			len(transfers.Items),
		)
	}
	if transfers.Items[0].Direction != "upload" {
		t.Errorf(
			"want direction 'upload', got %q",
			transfers.Items[0].Direction,
		)
	}
}

func TestClient_ListStorage_Success(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			if r.URL.Path != "/storage" {
				t.Errorf(
					"want /storage, got %s",
					r.URL.Path,
				)
			}

			w.Header().Set(
				"Content-Type", "application/json",
			)
			json.NewEncoder(w).Encode(StorageList{
				Items: []Storage{{
					ID:     "s1",
					Type:   "s3",
					Status: "available",
				}},
			})
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	storage, err := c.ListStorage("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(storage.Items) != 1 {
		t.Fatalf(
			"want 1 storage, got %d",
			len(storage.Items),
		)
	}
}

func TestFormatJSON_Success(t *testing.T) {
	type testStruct struct {
		Name string `json:"name"`
		ID   int    `json:"id"`
	}

	got := FormatJSON(testStruct{
		Name: "test",
		ID:   42,
	})
	want := `{
  "name": "test",
  "id": 42
}`
	if got != want {
		t.Errorf("mismatch:\ngot:\n%s\nwant:\n%s",
			got, want,
		)
	}
}

func boolPtr(b bool) *bool { return &b }

func TestParseStorageArgs_AllFields(t *testing.T) {
	args := map[string]any{
		"type":   "s3",
		"relays": []any{"r1.example.com", "r2.example.com"},
		"configuration": map[string]any{
			"bucket": "bucket1",
		},
	}
	got := ParseStorageArgs(args)

	if got.Type != "s3" {
		t.Errorf("want Type 's3', got %q", got.Type)
	}
	if len(got.Relays) != 2 {
		t.Fatalf("want 2 relays, got %d", len(got.Relays))
	}
	if got.Configuration["bucket"] != "bucket1" {
		t.Errorf("want bucket1, got %v",
			got.Configuration["bucket"],
		)
	}
}

func TestParsePackageFiles_AllFields(t *testing.T) {
	args := map[string]any{
		"files": []any{
			map[string]any{
				"path":         "a.mp4",
				"is_directory": true,
				"size":         float64(42),
			},
		},
	}
	got := ParsePackageFiles(args)

	if len(got) != 1 {
		t.Fatalf("want 1 file, got %d", len(got))
	}
	if got[0].Path != "a.mp4" {
		t.Errorf("want a.mp4, got %q", got[0].Path)
	}
	if !got[0].IsDirectory {
		t.Error("want IsDirectory true")
	}
	if got[0].Size != 42 {
		t.Errorf("want 42, got %d", got[0].Size)
	}
}

func TestParseTokenArgs_AllFields(t *testing.T) {
	args := map[string]any{
		"email":            "user@test.com",
		"grants":           []any{"upload"},
		"expires_on":       "2030-01-01T00:00:00Z",
		"destination_path": "/uploads",
		"is_reusable":      true,
		"notifications": []any{
			map[string]any{
				"type": "webhook",
				"url":  "https://example.com/hook",
			},
		},
	}
	got := ParseTokenArgs(args)

	if got.User == nil || got.User.Email != "user@test.com" {
		t.Errorf("want user email, got %+v", got.User)
	}
	if len(got.Grants) != 1 || got.Grants[0] != "upload" {
		t.Errorf("want [upload], got %v", got.Grants)
	}
	if got.ExpiresOn != "2030-01-01T00:00:00Z" {
		t.Errorf("want expiry, got %q", got.ExpiresOn)
	}
	if got.DestinationPath != "/uploads" {
		t.Errorf("want /uploads, got %q",
			got.DestinationPath,
		)
	}
	if got.IsReusable == nil || !*got.IsReusable {
		t.Error("want IsReusable true")
	}
	if len(got.Notifications) != 1 {
		t.Fatalf("want 1 notification, got %d",
			len(got.Notifications),
		)
	}
	if got.Notifications[0].URL != "https://example.com/hook" {
		t.Errorf("want hook url, got %q",
			got.Notifications[0].URL,
		)
	}
}

func TestParseSubscriptionArgs_Defaults(t *testing.T) {
	got := ParseSubscriptionArgs(map[string]any{
		"url": "https://example.com/hook",
	})

	if got.Type != "webhook" {
		t.Errorf("want webhook, got %q", got.Type)
	}
	if got.Details.URL != "https://example.com/hook" {
		t.Errorf("want hook url, got %q", got.Details.URL)
	}
}

func TestClient_CreateStorage_Success(t *testing.T) {
	var body NewStorage

	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			if r.Method != "POST" {
				t.Errorf("want POST, got %s", r.Method)
			}
			if r.URL.Path != "/storage" {
				t.Errorf("want /storage, got %s",
					r.URL.Path,
				)
			}
			if err := json.NewDecoder(
				r.Body,
			).Decode(&body); err != nil {
				t.Fatalf("decode: %v", err)
			}

			json.NewEncoder(w).Encode(Storage{ID: "st1"})
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	storage, err := c.CreateStorage(NewStorage{
		Type:          "local",
		Configuration: map[string]any{"bucket": "b1"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if storage.ID != "st1" {
		t.Errorf("want st1, got %q", storage.ID)
	}
	if body.Type != "local" {
		t.Errorf("want local, got %q", body.Type)
	}
}

func TestClient_CreateGCSStorage_Multipart(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			if r.Method != "POST" {
				t.Errorf("want POST, got %s", r.Method)
			}

			ct := r.Header.Get("Content-Type")
			if !strings.HasPrefix(
				ct, "multipart/form-data",
			) {
				t.Errorf("want multipart, got %q", ct)
			}
			if err := r.ParseMultipartForm(
				1 << 20,
			); err != nil {
				t.Fatalf("parse form: %v", err)
			}
			if got := r.FormValue("type"); got != "gcs" {
				t.Errorf("want gcs, got %q", got)
			}
			if got := r.FormValue("bucket"); got != "b1" {
				t.Errorf("want b1, got %q", got)
			}

			file, _, err := r.FormFile("credentialsFile")
			if err != nil {
				t.Fatalf("form file: %v", err)
			}
			defer file.Close()

			data, err := io.ReadAll(file)
			if err != nil {
				t.Fatalf("read file: %v", err)
			}
			if string(data) != `{"project_id":"p1"}` {
				t.Errorf("want credentials json, got %q",
					string(data),
				)
			}

			json.NewEncoder(w).Encode(Storage{ID: "g1"})
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	storage, err := c.CreateGCSStorage(NewGCSStorage{
		Bucket:          "b1",
		CredentialsJSON: `{"project_id":"p1"}`,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if storage.ID != "g1" {
		t.Errorf("want g1, got %q", storage.ID)
	}
}

func TestClient_ListStorage_InstallationKeyFilter(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			got := r.URL.Query().Get("installationKey")
			if got != "key 1" {
				t.Errorf("want 'key 1', got %q", got)
			}

			json.NewEncoder(w).Encode(StorageList{})
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	if _, err := c.ListStorage("key 1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClient_CreatePackage_Success(t *testing.T) {
	var body CreatePackage

	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			if r.Method != "POST" {
				t.Errorf("want POST, got %s", r.Method)
			}
			want := "/portals/p1/packages"
			if r.URL.Path != want {
				t.Errorf("want %s, got %s",
					want, r.URL.Path,
				)
			}
			if err := json.NewDecoder(
				r.Body,
			).Decode(&body); err != nil {
				t.Fatalf("decode: %v", err)
			}

			json.NewEncoder(w).Encode(Package{ID: "pkg1"})
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	pkg, err := c.CreatePackage("p1", CreatePackage{
		Password: "secret",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pkg.ID != "pkg1" {
		t.Errorf("want pkg1, got %q", pkg.ID)
	}
	if body.Password != "secret" {
		t.Errorf("want secret, got %q", body.Password)
	}
}

func TestClient_AddPackageFiles_Success(t *testing.T) {
	var body PackageFileSet

	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			if r.Method != "PUT" {
				t.Errorf("want PUT, got %s", r.Method)
			}
			want := "/portals/p1/packages/pkg1/files"
			if r.URL.Path != want {
				t.Errorf("want %s, got %s",
					want, r.URL.Path,
				)
			}
			if err := json.NewDecoder(
				r.Body,
			).Decode(&body); err != nil {
				t.Fatalf("decode: %v", err)
			}

			json.NewEncoder(w).Encode(body)
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	files := []PackageFile{{Path: "a.mp4", Size: 10}}
	result, err := c.AddPackageFiles("p1", "pkg1", files)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(body.Files) != 1 || body.Files[0].Path != "a.mp4" {
		t.Errorf("want a.mp4, got %+v", body.Files)
	}
	if len(result.Files) != 1 {
		t.Fatalf("want 1 file, got %d", len(result.Files))
	}
}

func TestClient_ListPackageEvents_Success(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			want := "/portals/p1/packages/pkg1/events"
			if r.URL.Path != want {
				t.Errorf("want %s, got %s",
					want, r.URL.Path,
				)
			}

			json.NewEncoder(w).Encode(PackageEventList{
				Items: []PackageEvent{{
					Action: "Successful Upload",
				}},
			})
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	events, err := c.ListPackageEvents("p1", "pkg1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events.Items) != 1 {
		t.Fatalf("want 1 event, got %d",
			len(events.Items),
		)
	}
}

func TestClient_CreatePackageToken_Success(t *testing.T) {
	var body PackageTokenRequest

	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			if r.Method != "POST" {
				t.Errorf("want POST, got %s", r.Method)
			}
			want := "/portals/p1/packages/pkg1/tokens"
			if r.URL.Path != want {
				t.Errorf("want %s, got %s",
					want, r.URL.Path,
				)
			}
			if err := json.NewDecoder(
				r.Body,
			).Decode(&body); err != nil {
				t.Fatalf("decode: %v", err)
			}

			json.NewEncoder(w).Encode(
				PackageTokenResponse{URL: "https://link"},
			)
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	token, err := c.CreatePackageToken(
		"p1", "pkg1",
		PackageTokenRequest{Grants: []string{"upload"}},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token.URL != "https://link" {
		t.Errorf("want link, got %q", token.URL)
	}
	if len(body.Grants) != 1 || body.Grants[0] != "upload" {
		t.Errorf("want [upload], got %v", body.Grants)
	}
}

func TestClient_CreatePortalSubscription_Success(t *testing.T) {
	var body PortalSubscription

	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			if r.Method != "POST" {
				t.Errorf("want POST, got %s", r.Method)
			}
			want := "/portals/p1/subscriptions"
			if r.URL.Path != want {
				t.Errorf("want %s, got %s",
					want, r.URL.Path,
				)
			}
			if err := json.NewDecoder(
				r.Body,
			).Decode(&body); err != nil {
				t.Fatalf("decode: %v", err)
			}

			json.NewEncoder(w).Encode(
				PortalSubscription{ID: "sub1"},
			)
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	sub, err := c.CreatePortalSubscription(
		"p1", PortalSubscription{
			Type:    "webhook",
			Details: SubscriptionDetails{URL: "https://hook"},
		},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sub.ID != "sub1" {
		t.Errorf("want sub1, got %q", sub.ID)
	}
	if body.Details.URL != "https://hook" {
		t.Errorf("want hook url, got %q",
			body.Details.URL,
		)
	}
}

func TestClient_ListPortalSubscriptions_Success(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			want := "/portals/p1/subscriptions"
			if r.URL.Path != want {
				t.Errorf("want %s, got %s",
					want, r.URL.Path,
				)
			}

			json.NewEncoder(w).Encode([]PortalSubscription{
				{ID: "sub1"},
				{ID: "sub2"},
			})
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	subs, err := c.ListPortalSubscriptions("p1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(subs) != 2 {
		t.Fatalf("want 2 subscriptions, got %d",
			len(subs),
		)
	}
}

func TestClient_DeletePortalSubscription_Success(t *testing.T) {
	srv := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter, r *http.Request,
		) {
			if r.Method != "DELETE" {
				t.Errorf("want DELETE, got %s",
					r.Method,
				)
			}
			want := "/portals/p1/subscriptions/sub1"
			if r.URL.Path != want {
				t.Errorf("want %s, got %s",
					want, r.URL.Path,
				)
			}

			w.WriteHeader(http.StatusOK)
		}),
	)
	defer srv.Close()

	c := &Client{
		baseURL:    srv.URL,
		apiKey:     "key",
		httpClient: srv.Client(),
	}
	if err := c.DeletePortalSubscription(
		"p1", "sub1",
	); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParsePortalArgs_ContactFormAndSAMLFolders(t *testing.T) {
	args := map[string]any{
		"contact_form_url":            "https://example.com",
		"contact_form_width":          float64(70),
		"contact_form_height":         float64(65),
		"saml_home_folder":            "users/",
		"restricted_saml_home_folder": "restricted/",
	}
	got := ParsePortalArgs(args)

	if got.ContactForm == nil {
		t.Fatal("want ContactForm non-nil")
	}
	if got.ContactForm.URL != "https://example.com" {
		t.Errorf("want https://example.com, got %q",
			got.ContactForm.URL,
		)
	}
	if got.ContactForm.Width == nil ||
		*got.ContactForm.Width != 70 {
		t.Errorf("want width 70, got %v",
			got.ContactForm.Width,
		)
	}
	if got.ContactForm.Height == nil ||
		*got.ContactForm.Height != 65 {
		t.Errorf("want height 65, got %v",
			got.ContactForm.Height,
		)
	}
	if got.SAMLHomeFolder != "users/" {
		t.Errorf("want users/, got %q",
			got.SAMLHomeFolder,
		)
	}
	if got.RestrictedSAMLHomeFolder != "restricted/" {
		t.Errorf("want restricted/, got %q",
			got.RestrictedSAMLHomeFolder,
		)
	}
}

func TestParseUpdatePortalArgs_AllFields(t *testing.T) {
	args := map[string]any{
		"name":                            "New Name",
		"url":                             "new.mediashuttle.com",
		"notify_members":                  false,
		"media_shuttle_auth":              true,
		"saml_auth":                       true,
		"allow_unauthenticated_uploads":   true,
		"allow_unauthenticated_downloads": true,
		"contact_form_url":                "",
		"saml_home_folder":                "users/",
	}
	got := ParseUpdatePortalArgs(args)

	if got.Name != "New Name" {
		t.Errorf("want New Name, got %q", got.Name)
	}
	if got.URL != "new.mediashuttle.com" {
		t.Errorf("want new.mediashuttle.com, got %q",
			got.URL,
		)
	}
	if got.NotifyMembers == nil || *got.NotifyMembers {
		t.Error("want NotifyMembers false")
	}
	if got.Authentication == nil {
		t.Fatal("want Authentication non-nil")
	}
	if !got.Authentication.MediaShuttle ||
		!got.Authentication.SAML {
		t.Errorf("want both auth enabled, got %+v",
			got.Authentication,
		)
	}
	if got.LinkAuth == nil {
		t.Fatal("want LinkAuth non-nil")
	}
	if got.LinkAuth.AllowUnauthUploads == nil ||
		!*got.LinkAuth.AllowUnauthUploads {
		t.Error("want AllowUnauthUploads true")
	}
	if got.LinkAuth.AllowUnauthDownloads == nil ||
		!*got.LinkAuth.AllowUnauthDownloads {
		t.Error("want AllowUnauthDownloads true")
	}
	if got.ContactForm == nil || got.ContactForm.URL != "" {
		t.Errorf("want empty contact form URL, got %+v",
			got.ContactForm,
		)
	}
	if got.SAMLHomeFolder != "users/" {
		t.Errorf("want users/, got %q",
			got.SAMLHomeFolder,
		)
	}
}

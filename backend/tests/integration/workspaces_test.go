//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"uuid"

	"github.com/waypoint-group/waypoint/backend/internal/api"
	userapi "github.com/waypoint-group/waypoint/backend/internal/user"
	workspaceapi "github.com/waypoint-group/waypoint/backend/internal/workspace"
	"github.com/waypoint-group/waypoint/backend/tests/testlib"
)

func TestWorkspaces_CreateMissingAuthorization(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")

	response, err := uut.Request(
		t.Context(),
		http.MethodPost,
		"/workspaces",
		strings.NewReader("{}"),
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusUnauthorized {
		payload, _ := io.ReadAll(response.Body)
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusUnauthorized,
			response.StatusCode,
			payload,
		)
	}

	assertWorkspaceMemberships(t, uut, token, created)
}

func TestWorkspaces_CreateInvalidToken(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		"/workspaces",
		strings.NewReader("{}"),
		"invalid-token",
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusUnauthorized {
		payload, _ := io.ReadAll(response.Body)
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusUnauthorized,
			response.StatusCode,
			payload,
		)
	}

	assertWorkspaceMemberships(t, uut, token, created)
}

func TestWorkspaces_CreateUnregisteredIdentity(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		"/workspaces",
		strings.NewReader("{}"),
		workspaceToken(t, "missing"),
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	if response.StatusCode != http.StatusForbidden {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusForbidden,
			response.StatusCode,
			payload,
		)
	}

	if got := strings.TrimSpace(string(payload)); got != userapi.ErrForbidden.Error() {
		t.Fatalf("expected error %q, got %q", userapi.ErrForbidden, got)
	}

	assertWorkspaceMemberships(t, uut, token, created)
}

func TestWorkspaces_CreateMissingName(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		"/workspaces",
		strings.NewReader(`{}`),
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusBadRequest {
		payload, _ := io.ReadAll(response.Body)
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusBadRequest,
			response.StatusCode,
			payload,
		)
	}

	assertWorkspaceMemberships(t, uut, token, created)
}

func TestWorkspaces_CreateBlankName(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		"/workspaces",
		strings.NewReader(`{"name":"  "}`),
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusBadRequest {
		payload, _ := io.ReadAll(response.Body)
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusBadRequest,
			response.StatusCode,
			payload,
		)
	}

	assertWorkspaceMemberships(t, uut, token, created)
}

func TestWorkspaces_CreateMalformedJSON(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		"/workspaces",
		strings.NewReader(`{`),
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusBadRequest {
		payload, _ := io.ReadAll(response.Body)
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusBadRequest,
			response.StatusCode,
			payload,
		)
	}

	assertWorkspaceMemberships(t, uut, token, created)
}

func TestWorkspaces_GetInvalidID(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodGet,
		"/workspaces/"+"invalid",
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusBadRequest,
			response.StatusCode,
			payload,
		)
	}
	if got := strings.TrimSpace(string(payload)); got != "invalid request parameters" {
		t.Fatalf("expected error %q, got %q", "invalid request parameters", got)
	}

	assertWorkspaceMemberships(t, uut, token, created)
}

func TestWorkspaces_DeleteInvalidID(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodDelete,
		"/workspaces/"+"invalid",
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusBadRequest,
			response.StatusCode,
			payload,
		)
	}
	if got := strings.TrimSpace(string(payload)); got != "invalid request parameters" {
		t.Fatalf("expected error %q, got %q", "invalid request parameters", got)
	}

	assertWorkspaceMemberships(t, uut, token, created)
}

func TestWorkspaces_AddMemberInvalidUserID(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")
	path := "/workspaces/" + created.ID.String()

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		path+"/users/"+"invalid",
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusBadRequest,
			response.StatusCode,
			payload,
		)
	}
	if got := strings.TrimSpace(string(payload)); got != "invalid request parameters" {
		t.Fatalf("expected error %q, got %q", "invalid request parameters", got)
	}

	assertWorkspaceMemberships(t, uut, token, created)
}

func TestWorkspaces_RemoveMemberInvalidUserID(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")
	path := "/workspaces/" + created.ID.String()

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodDelete,
		path+"/users/"+"invalid",
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusBadRequest,
			response.StatusCode,
			payload,
		)
	}
	if got := strings.TrimSpace(string(payload)); got != "invalid request parameters" {
		t.Fatalf("expected error %q, got %q", "invalid request parameters", got)
	}

	assertWorkspaceMemberships(t, uut, token, created)
}

func TestWorkspaces_AddMemberMissingUser(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")
	path := "/workspaces/" + created.ID.String()

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		path+"/users/"+uuid.NewV7().String(),
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	if response.StatusCode != http.StatusNotFound {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusNotFound,
			response.StatusCode,
			payload,
		)
	}
	if got := strings.TrimSpace(string(payload)); got != workspaceapi.ErrUserNotFound.Error() {
		t.Fatalf("expected error %q, got %q", workspaceapi.ErrUserNotFound, got)
	}

	assertWorkspaceMemberships(t, uut, token, created)
}

func TestWorkspaces_RemoveMemberMissingUser(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")
	path := "/workspaces/" + created.ID.String()

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodDelete,
		path+"/users/"+uuid.NewV7().String(),
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	assertWorkspaceNotFound(t, response)

	assertWorkspaceMemberships(t, uut, token, created)
}

func TestWorkspaces_Create(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	owner := createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	assertWorkspaceMemberships(t, uut, token)
	created := createTestWorkspace(t, uut, token, "  Engineering  ")

	if created.Name != "Engineering" || created.ID == (uuid.UUID{}) ||
		created.CreatedAt.IsZero() {
		t.Fatalf("unexpected workspace: %+v", created)
	}
	members := readWorkspaceMembers(t, uut, token, created.ID)
	if len(members) != 1 || members[0].UserID.String() != owner.ID ||
		members[0].Role != "owner" {
		t.Fatalf("expected creator as sole owner, got %+v", members)
	}
	if !slices.Equal(created.MembersPage, members) {
		t.Fatalf("created workspace members = %+v, want %+v", created.MembersPage, members)
	}

	assertWorkspaceMemberships(t, uut, token, created)
}

func TestWorkspaces_GetNonMember(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")
	path := "/workspaces/" + created.ID.String()
	createTestUserChecked(t, uut, "linked-ada@example.com", "linked-ada", "Another Ada")
	nonMemberToken := workspaceToken(t, "linked-ada")

	for _, endpoint := range []string{path, path + "/users"} {
		t.Run(endpoint, func(t *testing.T) {
			response, err := uut.RequestWithAccessToken(
				t.Context(), http.MethodGet, endpoint, nil, nonMemberToken,
			)
			if err != nil {
				t.Fatalf("send request: %v", err)
			}
			defer func() { _ = response.Body.Close() }()
			assertWorkspaceNotFound(t, response)
		})
	}

	assertWorkspaceMemberships(t, uut, nonMemberToken)
}

func TestWorkspaces_AddMember(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")
	path := "/workspaces/" + created.ID.String()
	member := createTestUserChecked(t, uut, "linked-ada@example.com", "linked-ada", "Another Ada")
	memberToken := workspaceToken(t, "linked-ada")
	membershipPath := path + "/users/" + member.ID

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		membershipPath,
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusCreated {
		payload, _ := io.ReadAll(response.Body)
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, response.StatusCode, payload)
	}
	if got := response.Header.Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("expected JSON content type, got %q", got)
	}

	var added api.WorkspaceMember
	decoder := json.NewDecoder(response.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&added); err != nil {
		t.Fatal(err)
	}

	if added.UserID.String() != member.ID || added.WorkspaceID != created.ID {
		t.Fatalf("unexpected membership: %+v", added)
	}

	assertWorkspaceMemberships(t, uut, memberToken, created)
}

func TestWorkspaces_MemberPagination(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)
	owner := createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	ws := createTestWorkspace(t, uut, token, "Engineering")
	member := createTestUserChecked(t, uut, "linked-ada@example.com", "linked-ada", "Another Ada")
	path := "/workspaces/" + ws.ID.String() + "/users"
	response, err := uut.RequestWithAccessToken(
		t.Context(), http.MethodPost, path+"/"+member.ID, nil, token,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("add member: expected 201, got %d", response.StatusCode)
	}

	ids := []string{owner.ID, member.ID}
	slices.Sort(ids)
	query := "?limit=1"
	for _, id := range ids {
		members := readWorkspaceMembersPage(t, uut, token, ws.ID, query)
		if len(members) != 1 || members[0].UserID.String() != id {
			t.Fatalf("expected only %s for %s, got %+v", id, query, members)
		}
		query = "?limit=1&after=" + members[0].UserID.String()
	}
	if members := readWorkspaceMembersPage(t, uut, token, ws.ID, query); len(members) != 0 {
		t.Fatalf("expected exhausted page, got %+v", members)
	}
	if members := readWorkspaceMembersPage(t, uut, token, ws.ID, "?limit=100"); len(members) != 2 {
		t.Fatalf("expected both members, got %+v", members)
	}

	for _, invalid := range []string{"limit=0", "limit=101", "limit=abc", "after=invalid"} {
		t.Run(invalid, func(t *testing.T) {
			resp, err := uut.RequestWithAccessToken(
				t.Context(), http.MethodGet, path+"?"+invalid, nil, token,
			)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d", resp.StatusCode)
			}
		})
	}
}

func TestWorkspaces_GetMember(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")
	path := "/workspaces/" + created.ID.String()
	member := createTestUserChecked(t, uut, "linked-ada@example.com", "linked-ada", "Another Ada")
	memberToken := workspaceToken(t, "linked-ada")
	membershipPath := path + "/users/" + member.ID
	addMemberResponse, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		membershipPath,
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = addMemberResponse.Body.Close() }()

	if addMemberResponse.StatusCode != http.StatusCreated {
		addMemberBody, _ := io.ReadAll(addMemberResponse.Body)
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusCreated,
			addMemberResponse.StatusCode,
			addMemberBody,
		)
	}
	if got := addMemberResponse.Header.Get(
		"Content-Type",
	); got != "application/json; charset=utf-8" {
		t.Fatalf("expected JSON content type, got %q", got)
	}

	response, err := uut.RequestWithAccessToken(t.Context(), http.MethodGet, path, nil, memberToken)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		payload, _ := io.ReadAll(response.Body)
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.StatusCode, payload)
	}
	if got := response.Header.Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("expected JSON content type, got %q", got)
	}

	var read api.Workspace
	if err := json.NewDecoder(response.Body).Decode(&read); err != nil {
		t.Fatal(err)
	}

	if read.ID != created.ID || read.Name != created.Name {
		t.Fatalf("unexpected workspace: %+v", read)
	}
	members := readWorkspaceMembers(t, uut, memberToken, read.ID)
	if len(members) != 2 {
		t.Fatalf("expected two members, got %+v", members)
	}
	if !slices.Equal(read.MembersPage, members) {
		t.Fatalf("workspace members = %+v, want %+v", read.MembersPage, members)
	}
}

func TestWorkspaces_AddExistingMember(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")
	path := "/workspaces/" + created.ID.String()
	member := createTestUserChecked(t, uut, "linked-ada@example.com", "linked-ada", "Another Ada")
	membershipPath := path + "/users/" + member.ID
	addMemberResponse, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		membershipPath,
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = addMemberResponse.Body.Close() }()

	if addMemberResponse.StatusCode != http.StatusCreated {
		addMemberBody, _ := io.ReadAll(addMemberResponse.Body)
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusCreated,
			addMemberResponse.StatusCode,
			addMemberBody,
		)
	}
	if got := addMemberResponse.Header.Get(
		"Content-Type",
	); got != "application/json; charset=utf-8" {
		t.Fatalf("expected JSON content type, got %q", got)
	}

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		membershipPath,
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	if response.StatusCode != http.StatusConflict {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusConflict,
			response.StatusCode,
			payload,
		)
	}
	if got := strings.TrimSpace(string(payload)); got != workspaceapi.ErrAlreadyMember.Error() {
		t.Fatalf("expected error %q, got %q", workspaceapi.ErrAlreadyMember, got)
	}
}

func TestWorkspaces_DeleteAsMember(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")
	path := "/workspaces/" + created.ID.String()
	member := createTestUserChecked(t, uut, "linked-ada@example.com", "linked-ada", "Another Ada")
	memberToken := workspaceToken(t, "linked-ada")
	membershipPath := path + "/users/" + member.ID
	addMemberResponse, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		membershipPath,
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = addMemberResponse.Body.Close() }()

	if addMemberResponse.StatusCode != http.StatusCreated {
		addMemberBody, _ := io.ReadAll(addMemberResponse.Body)
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusCreated,
			addMemberResponse.StatusCode,
			addMemberBody,
		)
	}
	if got := addMemberResponse.Header.Get(
		"Content-Type",
	); got != "application/json; charset=utf-8" {
		t.Fatalf("expected JSON content type, got %q", got)
	}

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodDelete,
		path,
		nil,
		memberToken,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	assertWorkspaceNotFound(t, response)
}

func TestWorkspaces_RemoveMemberAsMember(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	owner := createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")
	path := "/workspaces/" + created.ID.String()
	member := createTestUserChecked(t, uut, "linked-ada@example.com", "linked-ada", "Another Ada")
	memberToken := workspaceToken(t, "linked-ada")
	membershipPath := path + "/users/" + member.ID
	addMemberResponse, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		membershipPath,
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = addMemberResponse.Body.Close() }()

	if addMemberResponse.StatusCode != http.StatusCreated {
		addMemberBody, _ := io.ReadAll(addMemberResponse.Body)
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusCreated,
			addMemberResponse.StatusCode,
			addMemberBody,
		)
	}
	if got := addMemberResponse.Header.Get(
		"Content-Type",
	); got != "application/json; charset=utf-8" {
		t.Fatalf("expected JSON content type, got %q", got)
	}

	for _, target := range []string{owner.ID, member.ID} {
		t.Run(target, func(t *testing.T) {
			response, err := uut.RequestWithAccessToken(
				t.Context(), http.MethodDelete, path+"/users/"+target, nil, memberToken,
			)
			if err != nil {
				t.Fatalf("send request: %v", err)
			}
			defer func() { _ = response.Body.Close() }()

			assertWorkspaceNotFound(t, response)
		})
	}
	if members := readWorkspaceMembers(t, uut, token, created.ID); len(members) != 2 {
		t.Fatalf("expected both memberships to remain, got %+v", members)
	}
}

func TestWorkspaces_AddMemberAsMember(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	owner := createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")
	path := "/workspaces/" + created.ID.String()
	member := createTestUserChecked(t, uut, "linked-ada@example.com", "linked-ada", "Another Ada")
	memberToken := workspaceToken(t, "linked-ada")
	membershipPath := path + "/users/" + member.ID
	addMemberResponse, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		membershipPath,
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = addMemberResponse.Body.Close() }()

	if addMemberResponse.StatusCode != http.StatusCreated {
		addMemberBody, _ := io.ReadAll(addMemberResponse.Body)
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusCreated,
			addMemberResponse.StatusCode,
			addMemberBody,
		)
	}
	if got := addMemberResponse.Header.Get(
		"Content-Type",
	); got != "application/json; charset=utf-8" {
		t.Fatalf("expected JSON content type, got %q", got)
	}

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		path+"/users/"+owner.ID,
		nil,
		memberToken,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	assertWorkspaceNotFound(t, response)
}

func TestWorkspaces_RemoveOwner(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	owner := createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")
	path := "/workspaces/" + created.ID.String()
	member := createTestUserChecked(t, uut, "linked-ada@example.com", "linked-ada", "Another Ada")
	membershipPath := path + "/users/" + member.ID
	addMemberResponse, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		membershipPath,
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = addMemberResponse.Body.Close() }()

	if addMemberResponse.StatusCode != http.StatusCreated {
		addMemberBody, _ := io.ReadAll(addMemberResponse.Body)
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusCreated,
			addMemberResponse.StatusCode,
			addMemberBody,
		)
	}
	if got := addMemberResponse.Header.Get(
		"Content-Type",
	); got != "application/json; charset=utf-8" {
		t.Fatalf("expected JSON content type, got %q", got)
	}

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodDelete,
		path+"/users/"+owner.ID,
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	if response.StatusCode != http.StatusConflict {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusConflict,
			response.StatusCode,
			payload,
		)
	}
	if got := strings.TrimSpace(string(payload)); got != workspaceapi.ErrOwnerRemoval.Error() {
		t.Fatalf("expected error %q, got %q", workspaceapi.ErrOwnerRemoval, got)
	}
}

func TestWorkspaces_RemoveMember(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")
	path := "/workspaces/" + created.ID.String()
	member := createTestUserChecked(t, uut, "linked-ada@example.com", "linked-ada", "Another Ada")
	memberToken := workspaceToken(t, "linked-ada")
	membershipPath := path + "/users/" + member.ID
	addMemberResponse, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		membershipPath,
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = addMemberResponse.Body.Close() }()

	if addMemberResponse.StatusCode != http.StatusCreated {
		addMemberBody, _ := io.ReadAll(addMemberResponse.Body)
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusCreated,
			addMemberResponse.StatusCode,
			addMemberBody,
		)
	}
	if got := addMemberResponse.Header.Get(
		"Content-Type",
	); got != "application/json; charset=utf-8" {
		t.Fatalf("expected JSON content type, got %q", got)
	}

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodDelete,
		membershipPath,
		nil,
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	if response.StatusCode != http.StatusNoContent {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusNoContent,
			response.StatusCode,
			payload,
		)
	}
	if len(payload) != 0 {
		t.Fatalf("expected empty body, got %s", payload)
	}

	assertWorkspaceMemberships(t, uut, memberToken)
}

func TestWorkspaces_Delete(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	created := createTestWorkspace(t, uut, token, "Engineering")
	path := "/workspaces/" + created.ID.String()

	response, err := uut.RequestWithAccessToken(t.Context(), http.MethodDelete, path, nil, token)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	if response.StatusCode != http.StatusNoContent {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusNoContent,
			response.StatusCode,
			payload,
		)
	}
	if len(payload) != 0 {
		t.Fatalf("expected empty body, got %s", payload)
	}

	assertWorkspaceMemberships(t, uut, token)
}

func TestWorkspaces_GetMissing(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	path := "/workspaces/" + uuid.NewV7().String()

	response, err := uut.RequestWithAccessToken(t.Context(), http.MethodGet, path, nil, token)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	if response.StatusCode != http.StatusNotFound {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusNotFound,
			response.StatusCode,
			payload,
		)
	}
	if got := strings.TrimSpace(string(payload)); got != workspaceapi.ErrWorkspaceNotFound.Error() {
		t.Fatalf("expected error %q, got %q", workspaceapi.ErrWorkspaceNotFound, got)
	}
}

func TestWorkspaces_DeleteMissing(t *testing.T) {
	t.Parallel()
	uut := newWaypoint(t)

	createTestUserChecked(t, uut, "ada@example.com", "ada", "Ada")
	token := workspaceToken(t, "ada")
	path := "/workspaces/" + uuid.NewV7().String()

	response, err := uut.RequestWithAccessToken(t.Context(), http.MethodDelete, path, nil, token)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}

	if response.StatusCode != http.StatusNotFound {
		t.Fatalf(
			"expected status %d, got %d: %s",
			http.StatusNotFound,
			response.StatusCode,
			payload,
		)
	}
	if got := strings.TrimSpace(string(payload)); got != workspaceapi.ErrWorkspaceNotFound.Error() {
		t.Fatalf("expected error %q, got %q", workspaceapi.ErrWorkspaceNotFound, got)
	}
}

// workspaceToken obtains an access token for an identity in the test realm.
func workspaceToken(t *testing.T, username string) string {
	t.Helper()

	token, err := testEnv.Keycloak().AccessToken(t.Context(), username, "test-password")
	if err != nil {
		t.Fatal(err)
	}
	return token
}

// createTestWorkspace creates a workspace through the authenticated HTTP API.
func createTestWorkspace(
	t *testing.T,
	uut *testlib.TestWaypoint,
	token, name string,
) api.Workspace {
	t.Helper()

	body, err := json.Marshal(api.CreateWorkspaceRequest{Name: name})
	if err != nil {
		t.Fatal(err)
	}

	response, err := uut.RequestWithAccessToken(
		t.Context(),
		http.MethodPost,
		"/workspaces",
		bytes.NewReader(body),
		token,
	)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusCreated {
		payload, _ := io.ReadAll(response.Body)
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, response.StatusCode, payload)
	}
	if got := response.Header.Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("expected JSON content type, got %q", got)
	}

	var result api.Workspace
	if err := json.NewDecoder(response.Body).Decode(&result); err != nil {
		t.Fatal(err)
	}

	return result
}

func assertWorkspaceNotFound(t *testing.T, response *http.Response) {
	t.Helper()
	payload, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", response.StatusCode, payload)
	}
	if got := strings.TrimSpace(string(payload)); got != workspaceapi.ErrWorkspaceNotFound.Error() {
		t.Fatalf("expected error %q, got %q", workspaceapi.ErrWorkspaceNotFound, got)
	}
}

func readWorkspaceMembers(
	t *testing.T,
	uut *testlib.TestWaypoint,
	token string,
	workspaceID uuid.UUID,
) []api.WorkspaceMemberProfile {
	t.Helper()
	return readWorkspaceMembersPage(t, uut, token, workspaceID, "")
}

func readWorkspaceMembersPage(
	t *testing.T,
	uut *testlib.TestWaypoint,
	token string,
	workspaceID uuid.UUID,
	query string,
) []api.WorkspaceMemberProfile {
	t.Helper()
	response, err := uut.RequestWithAccessToken(
		t.Context(), http.MethodGet, "/workspaces/"+workspaceID.String()+"/users"+query, nil, token,
	)
	if err != nil {
		t.Fatalf("read workspace members: %v", err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", response.StatusCode)
	}
	var page api.WorkspaceMembersPage
	if err := json.NewDecoder(response.Body).Decode(&page); err != nil {
		t.Fatal(err)
	}
	if page.WorkspaceID != workspaceID || page.MembersPage == nil {
		t.Fatalf("unexpected workspace members page: %+v", page)
	}
	return page.MembersPage
}

// assertWorkspaceMemberships keeps workspace-related /me assertions in this suite.
func assertWorkspaceMemberships(
	t *testing.T,
	uut *testlib.TestWaypoint,
	token string,
	expected ...api.Workspace,
) {
	t.Helper()

	response, err := uut.RequestWithAccessToken(t.Context(), http.MethodGet, "/me", nil, token)
	if err != nil {
		t.Fatalf("send request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		payload, _ := io.ReadAll(response.Body)
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, response.StatusCode, payload)
	}
	if got := response.Header.Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("expected JSON content type, got %q", got)
	}

	var profile api.MeResponse
	if err := json.NewDecoder(response.Body).Decode(&profile); err != nil {
		t.Fatal(err)
	}

	if profile.WorkspaceMemberships == nil || len(profile.WorkspaceMemberships) != len(expected) {
		t.Fatalf(
			"expected %d memberships in a JSON array, got %+v",
			len(expected),
			profile.WorkspaceMemberships,
		)
	}

	for i, want := range expected {
		got := profile.WorkspaceMemberships[i]
		if got.WorkspaceID != want.ID.String() || got.WorkspaceName != want.Name {
			t.Fatalf("expected membership %+v, got %+v", want, got)
		}
	}
}

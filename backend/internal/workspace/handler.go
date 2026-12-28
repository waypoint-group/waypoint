package workspace

import (
	"net/http"
	"uuid"

	"github.com/gin-gonic/gin"
	"github.com/waypoint-group/waypoint/backend/internal/api"
	"github.com/waypoint-group/waypoint/backend/internal/authn"
	"github.com/waypoint-group/waypoint/backend/internal/httpx"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) CreateWorkspace(c *gin.Context) {
	var req api.CreateWorkspaceRequest
	if err := httpx.BindJSON(c, &req); err != nil {
		httpx.Fail(c, err)
		return
	}

	ctx := c.Request.Context()
	actor, ok := authn.ActorID(ctx)
	if !ok {
		httpx.Fail(c, httpx.ErrMissingActor)
		return
	}

	ws, err := h.service.CreateWorkspace(
		ctx,
		CreateWorkspaceRequest{WorkspaceName: req.Name, By: actor},
	)
	if err != nil {
		httpx.Fail(c, err)
		return
	}

	c.JSON(http.StatusCreated, workspaceResponse(ws))
}

func (h *Handler) GetWorkspace(c *gin.Context) {
	workspaceID, err := uuid.Parse(c.Param("workspace_id"))
	if err != nil {
		httpx.Fail(c, httpx.ErrInvalidRequestParameters)
		return
	}

	ctx := c.Request.Context()
	actor, ok := authn.ActorID(ctx)
	if !ok {
		httpx.Fail(c, httpx.ErrMissingActor)
		return
	}

	ws, err := h.service.ReadWorkspace(
		ctx,
		ReadWorkspaceRequest{
			WorkspaceID: workspaceID,
			PageLimit:   50,
			By:          actor,
		},
	)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, workspaceResponse(ws))
}

func (h *Handler) GetWorkspaceMembersPage(c *gin.Context) {
	workspaceID, err := uuid.Parse(c.Param("workspace_id"))
	if err != nil {
		httpx.Fail(c, httpx.ErrInvalidRequestParameters)
		return
	}

	var queryParams api.GetWorkspaceMembersPageParams
	if err := c.ShouldBindQuery(&queryParams); err != nil {
		httpx.Fail(c, httpx.ErrInvalidRequestParameters)
		return
	}
	limit := 50
	if queryParams.Limit != nil {
		limit = *queryParams.Limit
	}
	if limit < 1 || limit > 100 {
		httpx.Fail(c, httpx.ErrInvalidRequestParameters)
		return
	}

	ctx := c.Request.Context()
	actor, ok := authn.ActorID(ctx)
	if !ok {
		httpx.Fail(c, httpx.ErrMissingActor)
		return
	}

	page, err := h.service.ReadWorkspaceMembersPage(ctx, ReadWorkspaceMembersPageRequest{
		WorkspaceID:   workspaceID,
		AfterMemberID: queryParams.After,
		Limit:         limit,
		By:            actor,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}

	response := api.WorkspaceMembersPage{
		WorkspaceID: page.WorkspaceID,
		MembersPage: make([]api.WorkspaceMemberProfile, 0, len(page.Members)),
	}
	for _, m := range page.Members {
		response.MembersPage = append(
			response.MembersPage,
			api.WorkspaceMemberProfile{
				DisplayName: m.DisplayName.String(),
				JoinedAt:    m.JoinedAt,
				Role:        string(m.Role),
				UserID:      m.UserID,
				UserName:    m.UserName.String(),
			},
		)
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) AddWorkspaceMember(c *gin.Context) {
	workspaceID, err := uuid.Parse(c.Param("workspace_id"))
	if err != nil {
		httpx.Fail(c, httpx.ErrInvalidRequestParameters)
		return
	}
	userID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		httpx.Fail(c, httpx.ErrInvalidRequestParameters)
		return
	}
	ctx := c.Request.Context()
	actor, ok := authn.ActorID(ctx)
	if !ok {
		httpx.Fail(c, httpx.ErrMissingActor)
		return
	}
	result, err := h.service.AddWorkspaceMember(
		ctx,
		AddWorkspaceMemberRequest{
			WorkspaceID: workspaceID,
			NewMemberID: userID,
			By:          actor,
		},
	)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, &api.WorkspaceMember{
		WorkspaceID: result.WorkspaceID,
		UserID:      result.UserID,
	})
}

func (h *Handler) RemoveWorkspaceMember(c *gin.Context) {
	workspaceID, err := uuid.Parse(c.Param("workspace_id"))
	if err != nil {
		httpx.Fail(c, httpx.ErrInvalidRequestParameters)
		return
	}
	userID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		httpx.Fail(c, httpx.ErrInvalidRequestParameters)
		return
	}

	ctx := c.Request.Context()
	actor, ok := authn.ActorID(ctx)
	if !ok {
		httpx.Fail(c, httpx.ErrMissingActor)
		return
	}

	if err := h.service.RemoveWorkspaceMember(
		ctx,
		RemoveWorkspaceMemberRequest{
			WorkspaceID: workspaceID,
			MemberID:    userID,
			By:          actor,
		},
	); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) DeleteWorkspace(c *gin.Context) {
	workspaceID, err := uuid.Parse(c.Param("workspace_id"))
	if err != nil {
		httpx.Fail(c, httpx.ErrInvalidRequestParameters)
		return
	}

	ctx := c.Request.Context()
	actor, ok := authn.ActorID(ctx)
	if !ok {
		httpx.Fail(c, httpx.ErrMissingActor)
		return
	}

	if err := h.service.DeleteWorkspace(
		ctx,
		DeleteWorkspaceRequest{WorkspaceID: workspaceID, By: actor},
	); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// workspaceResponse maps domain values to the wire contract.
func workspaceResponse(workspace WorkspaceAndMembersPage) api.Workspace {
	membersPage := make([]api.WorkspaceMemberProfile, 0, len(workspace.members))
	for _, m := range workspace.members {
		membersPage = append(membersPage, api.WorkspaceMemberProfile{
			DisplayName: m.DisplayName.String(),
			JoinedAt:    m.JoinedAt,
			Role:        string(m.Role),
			UserID:      m.UserID,
			UserName:    m.UserName.String(),
		})
	}

	return api.Workspace{
		ID:          workspace.workspace.ID,
		Name:        workspace.workspace.Name.String(),
		CreatedAt:   workspace.workspace.CreatedAt,
		MembersPage: membersPage,
	}
}

package vertracloud

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/vertracloud/sdk-api-go/rest"
)

// ResourceMoveStatus is where a region move is.
type ResourceMoveStatus string

const (
	ResourceMoveStatusQueued ResourceMoveStatus = "queued"
	// ResourceMoveStatusRunning: in progress; ResourceMove.Phase says the step.
	ResourceMoveStatusRunning ResourceMoveStatus = "running"
	ResourceMoveStatusReady   ResourceMoveStatus = "ready"
	// ResourceMoveStatusRolledBack: the move failed and the resource is back where it was.
	ResourceMoveStatusRolledBack ResourceMoveStatus = "rolled_back"
	// ResourceMoveStatusFailed: the move could not finish nor go back on its own.
	ResourceMoveStatusFailed ResourceMoveStatus = "failed"
	// ResourceMoveStatusCanceled: canceled while queued.
	ResourceMoveStatusCanceled ResourceMoveStatus = "canceled"
)

// Done reports whether the move has ended.
func (s ResourceMoveStatus) Done() bool {
	switch s {
	case ResourceMoveStatusReady, ResourceMoveStatusRolledBack, ResourceMoveStatusFailed, ResourceMoveStatusCanceled:
		return true
	}
	return false
}

// ResourceMovePhase is the step of a move that is running.
type ResourceMovePhase string

const (
	ResourceMovePhaseQueued      ResourceMovePhase = "queued"
	ResourceMovePhaseStopping    ResourceMovePhase = "stopping"
	ResourceMovePhaseCopying     ResourceMovePhase = "copying"
	ResourceMovePhasePreparing   ResourceMovePhase = "preparing"
	ResourceMovePhaseRestoring   ResourceMovePhase = "restoring"
	ResourceMovePhaseSwitching   ResourceMovePhase = "switching"
	ResourceMovePhaseStarting    ResourceMovePhase = "starting"
	ResourceMovePhaseCleaning    ResourceMovePhase = "cleaning"
	ResourceMovePhaseRollingBack ResourceMovePhase = "rolling_back"
)

// ResourceMoveResourceType is the kind of resource a move acts on.
type ResourceMoveResourceType string

const (
	ResourceMoveResourceTypeApp      ResourceMoveResourceType = "app"
	ResourceMoveResourceTypeDatabase ResourceMoveResourceType = "database"
)

// ResourceMoveOrigin is who asked for a move.
type ResourceMoveOrigin string

const (
	// ResourceMoveOriginUser: the account asked for it.
	ResourceMoveOriginUser ResourceMoveOrigin = "user"
	// ResourceMoveOriginPlatform: our team moved the resource.
	ResourceMoveOriginPlatform ResourceMoveOrigin = "platform"
)

// ResourceMoveProgress is the progress of a move that is running.
type ResourceMoveProgress struct {
	// Percent is 0 to 99 while running.
	Percent float64 `json:"percent"`
	// DoneBytes and TotalBytes are nil when the phase has no byte count (TotalBytes also when unknown).
	DoneBytes  *int64 `json:"done_bytes,omitempty"`
	TotalBytes *int64 `json:"total_bytes,omitempty"`
	// ETASeconds is the estimated seconds left; nil when unknown.
	ETASeconds *float64 `json:"eta_seconds,omitempty"`
}

// ResourceMoveClientVariable is one of your own application variables that still holds the previous host or port of a database.
type ResourceMoveClientVariable struct {
	AppID string `json:"app_id"`
	Key   string `json:"key"`
}

// ResourceMoveResult is what a finished move changed for you.
type ResourceMoveResult struct {
	// Address is the new address of an application, when it changed.
	Address string `json:"address,omitempty"`
	// Host and Port are the new connection data of a database, when they changed.
	Host string `json:"host,omitempty"`
	Port int    `json:"port,omitempty"`
	// ClientVariablesWithOldHost are your application variables that still contain the previous host or port.
	ClientVariablesWithOldHost []ResourceMoveClientVariable `json:"client_variables_with_old_host,omitempty"`
	// AppsToRestart are the applications of connected stacks that must restart to read the new connection data.
	AppsToRestart []string `json:"apps_to_restart,omitempty"`
}

// ResourceMove is a move of an application or database to another region. It is
// requested from the dashboard; API keys read it. FromRegion and ToRegion are
// equal when our team moved the resource inside its region.
type ResourceMove struct {
	ID           string                   `json:"id"`
	ResourceID   string                   `json:"resource_id"`
	ResourceType ResourceMoveResourceType `json:"resource_type"`
	Origin       ResourceMoveOrigin       `json:"origin"`
	FromRegion   RegionID                 `json:"from_region"`
	ToRegion     RegionID                 `json:"to_region"`
	Status       ResourceMoveStatus       `json:"status"`
	Phase        ResourceMovePhase        `json:"phase"`
	// Progress is set only while Status is running.
	Progress *ResourceMoveProgress `json:"progress,omitempty"`
	// Reason is the error code of a move that ended rolled_back or failed (for
	// example ErrCodeMoveFailed or ErrCodeSnapshotTooLarge); empty otherwise.
	Reason     string     `json:"reason,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	StartedAt  *time.Time `json:"started_at,omitempty"`
	FinishedAt *time.Time `json:"finished_at,omitempty"`
	// DowntimeSeconds is how long the resource was out of service, once the move ended; nil before.
	DowntimeSeconds *float64 `json:"downtime_seconds,omitempty"`
	// Result is set only when Status is ready.
	Result *ResourceMoveResult `json:"result,omitempty"`
}

// ResourceMovesParams are the optional parameters of ResourceMovesService.List.
type ResourceMovesParams struct {
	// Limit is the maximum number of moves: 1 to 20 (API default 5). Zero omits it.
	Limit int
	// WorkspaceID acts on a resource of a workspace; empty omits it.
	WorkspaceID string
}

// ResourceMovesService reads the region moves of one application or database
// (Apps.Moves(), Databases.Moves()). Previewing, starting and canceling a move
// are dashboard-only: an API key gets 403.
type ResourceMovesService interface {
	// List: GET /v1/apps/:id/moves and GET /v1/databases/:id/moves — scope
	// apps:read or databases:read. Most recent first. params may be nil.
	List(ctx context.Context, id string, params *ResourceMovesParams, opts ...rest.RequestOpt) ([]ResourceMove, error)
	// Get: GET /v1/apps/:id/moves/:move_id and GET /v1/databases/:id/moves/:move_id.
	// A move of another resource is 404 MOVE_NOT_FOUND.
	Get(ctx context.Context, id, moveID string, opts ...rest.RequestOpt) (ResourceMove, error)
}

type resourceMovesServiceImpl struct {
	rest   rest.Client
	prefix func(id string) string
}

func (s *appsServiceImpl) Moves() ResourceMovesService {
	return &resourceMovesServiceImpl{rest: s.rest, prefix: func(id string) string { return appPath(id, "/moves") }}
}

func (s *databasesServiceImpl) Moves() ResourceMovesService {
	return &resourceMovesServiceImpl{rest: s.rest, prefix: func(id string) string { return dbPath(id, "/moves") }}
}

func (s *resourceMovesServiceImpl) List(ctx context.Context, id string, params *ResourceMovesParams, opts ...rest.RequestOpt) ([]ResourceMove, error) {
	var q url.Values
	if params != nil {
		if params.Limit > 0 {
			q = url.Values{}
			q.Set("limit", strconv.Itoa(params.Limit))
		}
		if params.WorkspaceID != "" {
			opts = append([]rest.RequestOpt{rest.WithWorkspaceID(params.WorkspaceID)}, opts...)
		}
	}
	data, err := s.rest.Do(ctx, http.MethodGet, s.prefix(id), q, nil, "", opts...)
	if err != nil {
		return nil, err
	}
	return rest.DecodeJSON[[]ResourceMove](data)
}

func (s *resourceMovesServiceImpl) Get(ctx context.Context, id, moveID string, opts ...rest.RequestOpt) (ResourceMove, error) {
	data, err := s.rest.Do(ctx, http.MethodGet, s.prefix(id)+"/"+url.PathEscape(moveID), nil, nil, "", opts...)
	if err != nil {
		return ResourceMove{}, err
	}
	return rest.DecodeJSON[ResourceMove](data)
}

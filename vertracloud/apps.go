package vertracloud

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/vertracloud/sdk-api-go/rest"
)

// AppsService groups every /v1/apps/* route (47 routes: runtimes, status,
// realtime, metrics, logs, download, deploys, network, domains, envs, files, releases, analytics).
//
// Nested resources (deploys, network, envs, files, releases, and their own children)
// are exposed as methods returning their own service interface — e.g.
// AppsService.Deploys(), AppsService.Domains() — built on
// demand by the implementation. Construction is cheap (one struct literal),
// so nothing is cached.
type AppsService interface {
	// Runtimes: GET /v1/apps/runtimes — scope apps:read.
	Runtimes(ctx context.Context, opts ...rest.RequestOpt) (ApplicationRuntimes, error)
	// StatusAll: GET /v1/apps/status — scope apps:read.
	StatusAll(ctx context.Context, opts ...rest.RequestOpt) ([]ApplicationStatusShort, error)
	// Get: GET /v1/apps/:id — scope apps:read.
	Get(ctx context.Context, id string, opts ...rest.RequestOpt) (Application, error)
	// Status: GET /v1/apps/:id/status — scope apps:read.
	Status(ctx context.Context, id string, opts ...rest.RequestOpt) (ApplicationStatusInfo, error)
	// Realtime: GET /v1/apps/:id/realtime — scope apps:read. The only SSE
	// route in the catalog; params may be nil. There is no automatic
	// reconnection — the stream ends when the connection closes or
	// EventStream.Close is called. Pass rest.WithIdleTimeout in opts to fail
	// EventStream.Next when no event arrives within a window. "metrics" and
	// "next_metrics" events only come when params.Metrics is true; decode
	// them with ApplicationRealtimeEvent.LiveMetrics. Ignore event types you
	// do not know.
	Realtime(ctx context.Context, id string, params *ApplicationRealtimeParams, opts ...rest.RequestOpt) (*ApplicationRealtimeEventStream, error)
	// Metrics: GET /v1/apps/:id/metrics — scope apps:read. params may be nil.
	Metrics(ctx context.Context, id string, params *ApplicationMetricsParams, opts ...rest.RequestOpt) ([]ApplicationMetric, error)
	// Logs: GET /v1/apps/:id/logs — scope apps:read. Returns the raw log
	// text.
	Logs(ctx context.Context, id string, opts ...rest.RequestOpt) (string, error)
	// Download takes a manual snapshot of the app and streams its zip; the
	// caller must Close it. It is Snapshots.CreateAndWait (scope applications)
	// followed by Snapshots.Download, so the file also shows in the snapshot
	// list and counts in the snapshot quota. The API key needs snapshots:write
	// and snapshots:read. opts may be nil: opts.Timeout is the total wait for
	// the snapshot (default DefaultWaitTimeout, 30 minutes) and the download
	// itself has no total deadline (it ends with ctx, or with
	// rest.WithRequestTimeout if you pass one). reqOpts go to every request.
	Download(ctx context.Context, id string, opts *WaitOptions, reqOpts ...rest.RequestOpt) (io.ReadCloser, error)
	// DownloadToFile is Download written to path as the bytes arrive: memory
	// stays constant whatever the size of the app. The zip goes to a temporary
	// file next to path, renamed to path only when the download ends; a
	// failure, a cancelled ctx or a stall (see Snapshots.DownloadToFile)
	// removes it, so path never holds a partial file. Same scopes, wait options
	// and errors as Download. Returns the bytes written.
	DownloadToFile(ctx context.Context, id, path string, opts *WaitOptions, reqOpts ...rest.RequestOpt) (int64, error)
	// Create: POST /v1/apps — scope apps:write. multipart/form-data; see
	// ApplicationCreateParams for the File/SnapshotID exclusivity rule. The API
	// replies 202 with Status "building"; use WaitUntilReady to follow the build.
	Create(ctx context.Context, params ApplicationCreateParams, opts ...rest.RequestOpt) (Application, error)
	// CreateFromImage: POST /v1/apps/image — scope apps:write. The app runs from
	// a custom image (see ImagesService). The API replies 202 with Status
	// "building"; follow it with WaitUntilReady. An image that belongs to a
	// template (a platform image or a template copy) fails with
	// IMAGE_TEMPLATE_ONLY: use the template instead.
	CreateFromImage(ctx context.Context, params ApplicationCreateFromImageParams, opts ...rest.RequestOpt) (Application, error)
	// WaitUntilReady polls Get until the app leaves "building". It returns the app
	// when "up", an *AppNotReadyError when "down", ctx.Err() when ctx ends
	// (bound it with context.WithTimeout) and a *WaitTimeoutError when
	// opts.Timeout is set and passes (no limit by default). opts may be nil.
	WaitUntilReady(ctx context.Context, id string, opts *WaitOptions, reqOpts ...rest.RequestOpt) (Application, error)
	// Start: POST /v1/apps/:id/start — scope apps:write.
	Start(ctx context.Context, id string, opts ...rest.RequestOpt) (ApplicationOperationResponse, error)
	// Stop: POST /v1/apps/:id/stop — scope apps:write.
	Stop(ctx context.Context, id string, opts ...rest.RequestOpt) (ApplicationOperationResponse, error)
	// Restart: POST /v1/apps/:id/restart — scope apps:write. body may be nil
	// for a normal restart (reuses the install/build cache).
	Restart(ctx context.Context, id string, body *ApplicationRestartBody, opts ...rest.RequestOpt) (ApplicationOperationResponse, error)
	// UpdateConfig: PATCH /v1/apps/:id/config — scope apps:write. Returns the
	// literal string the API sends back (e.g. "success"), not the app.
	UpdateConfig(ctx context.Context, id string, body ApplicationUpdateConfigBody, opts ...rest.RequestOpt) (string, error)
	// Delete: DELETE /v1/apps/:id — scope apps:delete. Deletes the app right
	// away. It is permanent: take a snapshot first (Snapshots.Create) if you
	// may need the data again.
	Delete(ctx context.Context, id string, opts ...rest.RequestOpt) error

	Deploys() AppsDeploysService
	Network() AppsNetworkService
	Domains() AppsDomainsService
	Envs() AppsEnvsService
	Files() AppsFilesService
	Releases() AppsReleasesService
	Analytics() AppsAnalyticsService
	// Moves reads the region moves of the application (routes /v1/apps/:id/moves*).
	Moves() ResourceMovesService
}

// ApplicationRealtimeParams are the optional parameters of AppsService.Realtime.
type ApplicationRealtimeParams struct {
	// Since resumes the stream after this Unix ms cursor; 0 omits it.
	Since int64
	// Metrics adds "metrics" and "next_metrics" events with the live CPU, memory and network reading.
	Metrics bool
}

// ApplicationMetricsParams are the optional parameters of AppsService.Metrics.
type ApplicationMetricsParams struct {
	// Range is one of "10m", "30m" or "24h"; empty uses the API default.
	Range string
	// Since is a Unix ms cursor; 0 omits it.
	Since int64
}

// ApplicationRealtimeEventType is the SSE event name emitted by apps/realtime.
type ApplicationRealtimeEventType string

const (
	ApplicationRealtimeEventTypeLogs        ApplicationRealtimeEventType = "logs"
	ApplicationRealtimeEventTypeNextLogs    ApplicationRealtimeEventType = "next_logs"
	ApplicationRealtimeEventTypeNextMetrics ApplicationRealtimeEventType = "next_metrics"
	ApplicationRealtimeEventTypeSystem      ApplicationRealtimeEventType = "system"
	ApplicationRealtimeEventTypeMetrics     ApplicationRealtimeEventType = "metrics"
	ApplicationRealtimeEventTypeHeartbeat   ApplicationRealtimeEventType = "heartbeat"
)

type ApplicationRealtimeEvent struct {
	Event ApplicationRealtimeEventType
	Data  string
	ID    string
}

// LiveMetrics decodes the Data of a "metrics" or "next_metrics" event.
func (e ApplicationRealtimeEvent) LiveMetrics() (*ApplicationLiveMetrics, error) {
	if e.Event != ApplicationRealtimeEventTypeMetrics && e.Event != ApplicationRealtimeEventTypeNextMetrics {
		return nil, fmt.Errorf("vertracloud: realtime event %q is not a metrics event", e.Event)
	}
	var m ApplicationLiveMetrics
	if err := json.Unmarshal([]byte(e.Data), &m); err != nil {
		return nil, fmt.Errorf("vertracloud: decode live metrics: %w", err)
	}
	return &m, nil
}

// ApplicationLiveMetrics is the reading carried by a "metrics" or
// "next_metrics" realtime event, sent about every 5 seconds while the
// application runs (for "next_metrics", while the new version of a
// zero-downtime deploy is running). Rates are measured between two
// consecutive readings.
type ApplicationLiveMetrics struct {
	At time.Time `json:"at"`
	// CPUPercent is the CPU in use as a percentage of the plan's CPU, 0 to 100.
	CPUPercent float64 `json:"cpu_percent"`
	// CPUCores is the CPU in use, in cores.
	CPUCores    float64 `json:"cpu_cores"`
	MemoryBytes float64 `json:"memory_bytes"`
	// MemoryLimitBytes is nil when the application has no memory limit.
	MemoryLimitBytes *float64 `json:"memory_limit_bytes"`
	NetRxBps         float64  `json:"net_rx_bps"`
	NetTxBps         float64  `json:"net_tx_bps"`
	NetRxBytes       float64  `json:"net_rx_bytes"`
	NetTxBytes       float64  `json:"net_tx_bytes"`
}

type ApplicationRealtimeEventStream struct{ *rest.EventStream }

func (s *ApplicationRealtimeEventStream) Event() ApplicationRealtimeEvent {
	event := s.EventStream.Event()
	return ApplicationRealtimeEvent{Event: ApplicationRealtimeEventType(event.Event), Data: event.Data, ID: event.ID}
}

func newAppsService(rc rest.Client) AppsService { return &appsServiceImpl{rest: guardPaths(rc)} }

type appsServiceImpl struct{ rest rest.Client }

// ---------------------------------------------------------------------------
// Enums
// ---------------------------------------------------------------------------

// ApplicationLanguage is a wire enum.
type ApplicationLanguage string

const (
	ApplicationLanguageJavaScript ApplicationLanguage = "javascript"
	ApplicationLanguageTypeScript ApplicationLanguage = "typescript"
	ApplicationLanguageBun        ApplicationLanguage = "bun"
	ApplicationLanguagePython     ApplicationLanguage = "python"
	ApplicationLanguageStatic     ApplicationLanguage = "static"
	ApplicationLanguagePHP        ApplicationLanguage = "php"
	ApplicationLanguageGo         ApplicationLanguage = "go"
	ApplicationLanguageRuby       ApplicationLanguage = "ruby"
	ApplicationLanguageJava       ApplicationLanguage = "java"
	ApplicationLanguageRust       ApplicationLanguage = "rust"
	ApplicationLanguageDeno       ApplicationLanguage = "deno"
	ApplicationLanguageDotnet     ApplicationLanguage = "dotnet"
	ApplicationLanguageElixir     ApplicationLanguage = "elixir"
)

// ApplicationStatus is one of "up" | "down" | "building".
type ApplicationStatus string

const (
	ApplicationStatusUp   ApplicationStatus = "up"
	ApplicationStatusDown ApplicationStatus = "down"
	// ApplicationStatusBuilding is the status right after Create; it ends as up or down.
	ApplicationStatusBuilding ApplicationStatus = "building"
)

// ApplicationType is a wire enum.
type ApplicationType int

const (
	ApplicationTypeBot     ApplicationType = 1
	ApplicationTypeWebsite ApplicationType = 2
)

// ApplicationFileType is a wire enum.
type ApplicationFileType string

const (
	ApplicationFileTypeFile      ApplicationFileType = "file"
	ApplicationFileTypeDirectory ApplicationFileType = "directory"
)

// ApplicationVersion is a named string type. The server may add values, so
// callers should preserve unknown values when reading an application.
type ApplicationVersion string

const (
	ApplicationVersionRecommended ApplicationVersion = "recommended"
	ApplicationVersionLatest      ApplicationVersion = "latest"
	ApplicationVersionAuto        ApplicationVersion = "auto"
)

// ApplicationFileContentType is a wire enum.
type ApplicationFileContentType string

const ApplicationFileContentTypeBase64 ApplicationFileContentType = "base64"

// ApplicationShieldIncidentReason is a wire enum.
type ApplicationShieldIncidentReason string

const (
	ApplicationShieldIncidentReasonBurst     ApplicationShieldIncidentReason = "burst"
	ApplicationShieldIncidentReasonRateLimit ApplicationShieldIncidentReason = "rate_limit"
)

// ApplicationShieldIncidentDirection is a wire enum.
type ApplicationShieldIncidentDirection string

const (
	ApplicationShieldIncidentDirectionIn  ApplicationShieldIncidentDirection = "in"
	ApplicationShieldIncidentDirectionOut ApplicationShieldIncidentDirection = "out"
)

// ApplicationZeroDowntime is how a new deploy replaces the running version:
// auto (without downtime only when the app receives traffic through web
// publishing), on (always without downtime; Enterprise plan) or off (the
// running version stops before the new one starts).
type ApplicationZeroDowntime string

const (
	ApplicationZeroDowntimeAuto ApplicationZeroDowntime = "auto"
	ApplicationZeroDowntimeOn   ApplicationZeroDowntime = "on"
	ApplicationZeroDowntimeOff  ApplicationZeroDowntime = "off"
)

// ApplicationEnvironmentChange is how an environment variable would change if
// a rollback restored the release's variables, compared with the active
// release.
type ApplicationEnvironmentChange string

const (
	ApplicationEnvironmentChangeAdded    ApplicationEnvironmentChange = "added"
	ApplicationEnvironmentChangeModified ApplicationEnvironmentChange = "modified"
	ApplicationEnvironmentChangeRemoved  ApplicationEnvironmentChange = "removed"
)

// ApplicationReleaseSource is how a release was created.
type ApplicationReleaseSource string

const (
	ApplicationReleaseSourceGitHub    ApplicationReleaseSource = "github"
	ApplicationReleaseSourceCLI       ApplicationReleaseSource = "cli"
	ApplicationReleaseSourceUpload    ApplicationReleaseSource = "upload"
	ApplicationReleaseSourceEditor    ApplicationReleaseSource = "editor"
	ApplicationReleaseSourceRollback  ApplicationReleaseSource = "rollback"
	ApplicationReleaseSourceEnvChange ApplicationReleaseSource = "env_change"
)

// ApplicationReleaseStatus is the lifecycle of a release.
type ApplicationReleaseStatus string

const (
	ApplicationReleaseStatusDeploying  ApplicationReleaseStatus = "deploying"
	ApplicationReleaseStatusActive     ApplicationReleaseStatus = "active"
	ApplicationReleaseStatusSuperseded ApplicationReleaseStatus = "superseded"
	ApplicationReleaseStatusFailed     ApplicationReleaseStatus = "failed"
	ApplicationReleaseStatusRolledBack ApplicationReleaseStatus = "rolled_back"
	ApplicationReleaseStatusExpired    ApplicationReleaseStatus = "expired"
)

// ---------------------------------------------------------------------------
// Payload structs
// ---------------------------------------------------------------------------

type ApplicationGithub struct {
	RepoOwner string `json:"repo_owner"`
	RepoName  string `json:"repo_name"`
}

type ApplicationShieldCooldown struct {
	Until     time.Time                          `json:"until"`
	Reason    ApplicationShieldIncidentReason    `json:"reason"`
	Direction ApplicationShieldIncidentDirection `json:"direction"`
	Strikes   int                                `json:"strikes"`
}

// Application is the shape returned by Get and by every
// mutating route that echoes the app back.
type Application struct {
	ID string `json:"id"`
	// Region is where the application runs; it never changes after creation.
	Region RegionID `json:"region"`
	// Node is the name of the server that runs the application (e.g. "amethyst").
	Node           string                     `json:"node"`
	Type           ApplicationType            `json:"type"`
	Name           string                     `json:"name"`
	Description    string                     `json:"description,omitempty"`
	OwnerID        string                     `json:"owner_id"`
	OwnerPlan      *PlanName                  `json:"owner_plan"`
	Language       ApplicationLanguage        `json:"language"`
	RAM            int                        `json:"ram"`
	Status         ApplicationStatus          `json:"status"`
	Subdomain      *string                    `json:"subdomain"`
	PublicURL      *string                    `json:"public_url"`
	Github         *ApplicationGithub         `json:"github,omitempty"`
	Domains        []ApplicationDomain        `json:"domains"`
	LastSnapshot   *time.Time                 `json:"last_snapshot"`
	CreatedAt      time.Time                  `json:"created_at"`
	UpdatedAt      time.Time                  `json:"updated_at"`
	MainFile       string                     `json:"main_file"`
	Version        ApplicationVersion         `json:"version"`
	StartCommand   *string                    `json:"start_command"`
	BuildCommand   *string                    `json:"build_command"`
	OfflineSince   *time.Time                 `json:"offline_since"`
	ShieldCooldown *ApplicationShieldCooldown `json:"shield_cooldown"`
	// Deploy is the deploy behavior: zero downtime, automatic rollback and health check.
	Deploy ApplicationDeploySettings `json:"deploy"`
	// AutoRestart is whether the platform restarts the application by itself after a crash.
	AutoRestart bool `json:"auto_restart"`
	// LastBuildError is the code of the last build or install failure; nil after a
	// successful build. The detail is in the app log.
	LastBuildError *ApplicationBuildError `json:"last_build_error"`
	// CustomImage is set when the app runs from a custom image; nil otherwise.
	CustomImage *ApplicationCustomImage `json:"custom_image"`
	// StackID is the stack the application belongs to; nil when it is not in one.
	StackID *string `json:"stack_id,omitempty"`
	// StackServiceKey is the id of the service of the stack's template this application is; nil when the user added it.
	StackServiceKey *string `json:"stack_service_key,omitempty"`
	// Template is the template the application was created from; nil for an application that did not come from one.
	Template *ApplicationTemplate `json:"template,omitempty"`
	// Warning is set only by Apps.Create from a snapshot of an app on a custom
	// image, when the recorded image version no longer exists: the app uses
	// the image's current version. Nil otherwise.
	Warning *SnapshotImageWarning `json:"warning,omitempty"`
	// RestoreJobID is set only by Apps.Create from a snapshot (the API answers
	// 202, accepted): the restore job to follow with SnapshotJobs.Wait (scope
	// SnapshotScopeApplications and this app's id). The app is created before
	// the restore ends. If the job
	// fails, an app made from a code snapshot is deleted, and one on a custom
	// image is kept as it was.
	RestoreJobID string `json:"restore_job_id,omitempty"`
}

// ApplicationBuildError is the code of an application's last build or install failure.
type ApplicationBuildError string

const (
	ApplicationBuildErrorBuildFailed          ApplicationBuildError = "BUILD_FAILED"
	ApplicationBuildErrorBuildTimeout         ApplicationBuildError = "BUILD_TIMEOUT"
	ApplicationBuildErrorBuildInterrupted     ApplicationBuildError = "BUILD_INTERRUPTED"
	ApplicationBuildErrorInstallFailed        ApplicationBuildError = "INSTALL_FAILED"
	ApplicationBuildErrorInstallOutOfMemory   ApplicationBuildError = "INSTALL_OUT_OF_MEMORY"
	ApplicationBuildErrorInstallTimeout       ApplicationBuildError = "INSTALL_TIMEOUT"
	ApplicationBuildErrorInstallShieldBlocked ApplicationBuildError = "INSTALL_SHIELD_BLOCKED"
	ApplicationBuildErrorImageVolumeRefused   ApplicationBuildError = "IMAGE_VOLUME_REFUSED"
	ApplicationBuildErrorImageLabelRefused    ApplicationBuildError = "IMAGE_LABEL_REFUSED"
	ApplicationBuildErrorImagePullFailed      ApplicationBuildError = "IMAGE_PULL_FAILED"
)

// ApplicationDeploySettings is the deploy behavior of an application. Change
// it with AppsService.UpdateConfig (ApplicationUpdateConfigBody.Deploy).
type ApplicationDeploySettings struct {
	// ZeroDowntime is the saved choice; defaults to auto.
	ZeroDowntime ApplicationZeroDowntime `json:"zero_downtime"`
	// ZeroDowntimeActive is whether the next deploy runs without downtime.
	ZeroDowntimeActive bool `json:"zero_downtime_active"`
	// AutoRollback switches back to the previous version, once, when the new
	// one stops within 60 seconds after a deploy. Acts when the plan has
	// PlanFeatures.AutoRollback; the saved value is returned on any plan.
	AutoRollback bool `json:"auto_rollback"`
	// HealthCheckPath is the HTTP path called on the new version before it
	// receives traffic; nil means "/".
	HealthCheckPath *string `json:"health_check_path"`
}

type ApplicationNetwork struct {
	Total string `json:"total"`
	Now   string `json:"now"`
}

// ApplicationStatusInfo is the response of GET /v1/apps/:id/status.
type ApplicationStatusInfo struct {
	ID         string              `json:"id"`
	CPU        string              `json:"cpu"`
	RAM        string              `json:"ram"`
	Status     ApplicationStatus   `json:"status"`
	Running    bool                `json:"running"`
	Installing *bool               `json:"installing,omitempty"`
	Storage    string              `json:"storage"`
	Network    *ApplicationNetwork `json:"network"`
	Uptime     int                 `json:"uptime"`
	// RestoreJobID is set while a restore of the application is queued or
	// running (follow it on SnapshotJobs.Get); nil otherwise.
	RestoreJobID *string `json:"restore_job_id"`
	// MoveJobID is set while a region move of the application is queued or
	// running (follow it on Moves().Get); nil otherwise.
	MoveJobID *string `json:"move_job_id"`
}

// ApplicationStatusShort is the response of GET /v1/apps/status.
//
// The endpoint returns one status item per application.
type ApplicationStatusShort struct {
	ID         string              `json:"id"`
	CPU        string              `json:"cpu"`
	RAM        string              `json:"ram"`
	Storage    *string             `json:"storage,omitempty"`
	Network    *ApplicationNetwork `json:"network,omitempty"`
	Running    bool                `json:"running"`
	Installing *bool               `json:"installing,omitempty"`
	// Uptime is nil when unknown (stopped container, or a host that didn't
	// respond) — never 0 as a sentinel; 0 means "just started".
	Uptime *int `json:"uptime"`
	// RestoreJobID is set while a restore of the application is queued or
	// running (follow it on SnapshotJobs.Get); nil otherwise.
	RestoreJobID *string `json:"restore_job_id"`
	// MoveJobID is set while a region move of the application is queued or
	// running (follow it on Moves().Get); nil otherwise.
	MoveJobID *string `json:"move_job_id"`
}

// MetricEventKind is what happened to an application or database between two
// metric points.
type MetricEventKind string

const (
	// MetricEventKindRestart is a restart requested by the user.
	MetricEventKindRestart MetricEventKind = "restart"
	// MetricEventKindAutoRestart is the platform starting the resource again after a failure.
	MetricEventKindAutoRestart MetricEventKind = "auto_restart"
	// MetricEventKindCrash is a failure after which the resource stayed stopped.
	MetricEventKindCrash MetricEventKind = "crash"
)

// MetricEvent is an event shown on the metric charts, with its exact time.
type MetricEvent struct {
	At   time.Time       `json:"at"`
	Kind MetricEventKind `json:"kind"`
	// OutOfMemory is true when the failure came from running out of memory;
	// always false for MetricEventKindRestart.
	OutOfMemory bool `json:"out_of_memory"`
}

type ApplicationMetric struct {
	CPU     float64   `json:"cpu"`
	RAM     float64   `json:"ram"`
	Storage float64   `json:"storage"`
	Date    time.Time `json:"date"`
	Network []float64 `json:"network"`
	// Events are the events between this point's Date and the next one's (up to
	// now in the last point); empty when nothing happened.
	Events []MetricEvent `json:"events"`
}

type ApplicationFile struct {
	Type         ApplicationFileType `json:"type"`
	Name         string              `json:"name"`
	Path         string              `json:"path"`
	Size         string              `json:"size,omitempty"`
	LastModified time.Time           `json:"last_modified"`
}

// ApplicationFileTree is a file node plus optional children. GET
// /v1/apps/:id/files/tree returns a slice of root nodes of this shape.
type ApplicationFileTree struct {
	ApplicationFile
	Children []ApplicationFileTree `json:"children,omitempty"`
}

// ApplicationFileContent is a file read from an app. Data holds the file
// bytes in standard base64; Size is the decoded length in bytes.
type ApplicationFileContent struct {
	Type         ApplicationFileContentType `json:"type"`
	Data         string                     `json:"data"`
	Size         int                        `json:"size"`
	LastModified time.Time                  `json:"last_modified"`
}

// Bytes decodes Data.
func (c ApplicationFileContent) Bytes() ([]byte, error) {
	return base64.StdEncoding.DecodeString(c.Data)
}

type ApplicationEnvironment struct {
	ID    string  `json:"id"`
	Key   string  `json:"key"`
	Value string  `json:"value"`
	Note  *string `json:"note"`
	// ManagedBy is set when the variable is managed by a connection of a
	// stack: the platform keeps it up to date. Editing it by hand turns it
	// into an ordinary variable. Nil for a variable you own.
	ManagedBy *ApplicationEnvironmentManager `json:"managed_by,omitempty"`
	CreatedAt time.Time                      `json:"created_at"`
}

// ApplicationEnvironmentManager is the connection that manages an environment variable.
type ApplicationEnvironmentManager struct {
	// Type is "stack_binding".
	Type      string `json:"type"`
	BindingID string `json:"binding_id"`
	// StackID is the stack of the connection; nil for the address variable of
	// an application that is not in a stack.
	StackID *string `json:"stack_id"`
}

// ApplicationEnvironmentInput is one entry of the Apps.Envs().Set body.
//
// A nil Note leaves the existing annotation untouched; this SDK cannot send
// `note: null` to clear it.
type ApplicationEnvironmentInput struct {
	Key   string            `json:"key"`
	Value string            `json:"value"`
	Note  *Nullable[string] `json:"note,omitempty"`
}

type ResourceOperationStatus string

const ResourceOperationStatusSuccess ResourceOperationStatus = "success"

type ApplicationOperationResponse struct {
	Status ResourceOperationStatus `json:"status"`
}

type ApplicationDeployment struct {
	AppID     string    `json:"app_id"`
	CommitID  string    `json:"commit_id"`
	Message   string    `json:"message"`
	Pusher    string    `json:"pusher"`
	Branch    string    `json:"branch"`
	CreatedAt time.Time `json:"created_at"`
}

// ApplicationRelease is one version of an application's code, as listed by
// AppsReleasesService.List. The list is newest first.
type ApplicationRelease struct {
	ID     string                   `json:"id"`
	AppID  string                   `json:"app_id"`
	Source ApplicationReleaseSource `json:"source"`
	Status ApplicationReleaseStatus `json:"status"`
	// Message is the commit or upload message; nil when none was given.
	Message *string `json:"message"`
	Author  string  `json:"author"`
	// Github is the GitHub push that produced this release; nil for any other source.
	Github       *ApplicationDeployment     `json:"github"`
	FilesChanged int                        `json:"files_changed"`
	Rollback     ApplicationReleaseRollback `json:"rollback"`
	HasLog       bool                       `json:"has_log"`
	// BuildDurationMs is nil when the release was not deployed with a build.
	BuildDurationMs *int `json:"build_duration_ms"`
	// FirstStartedAt is nil while the release's code is in the app folder but the app has not
	// been restarted with it yet.
	FirstStartedAt *time.Time `json:"first_started_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

// ApplicationReleaseRollback says whether a release can be restored.
type ApplicationReleaseRollback struct {
	// Available is false for the active release, for an expired release, and
	// when the plan does not allow rolling back to this release.
	Available bool `json:"available"`
	// ExpiresAt is when the release's code stops being kept, counted from the moment it stopped being the active release; nil for the active release and when no code was kept.
	ExpiresAt *time.Time `json:"expires_at"`
	// From is the release this one restores, when Source is rollback; nil otherwise.
	From *string `json:"from"`
}

// ApplicationEnvironmentChangeItem is one variable a rollback would change.
// Only the name is returned, never the value.
type ApplicationEnvironmentChangeItem struct {
	Key    string                       `json:"key"`
	Change ApplicationEnvironmentChange `json:"change"`
}

// ApplicationRollbackPreview is what a rollback to a release would change in
// the environment variables, as returned by AppsReleasesService.Preview.
// Sorted by key; empty when the release has no stored variables.
type ApplicationRollbackPreview struct {
	EnvironmentChanges []ApplicationEnvironmentChangeItem `json:"environment_changes"`
}

// ApplicationRollbackBody is the body of AppsReleasesService.Rollback.
type ApplicationRollbackBody struct {
	// RestoreEnvironment true also restores the environment variables saved
	// with the release. nil (or false) keeps the current variables. Needs the
	// apps:envs scope; without it the call fails with 403 API_KEY_SCOPE_DENIED.
	RestoreEnvironment *bool `json:"restore_environment,omitempty"`
}

// ApplicationReleasePage is one page of AppsReleasesService.List.
type ApplicationReleasePage struct {
	Data            []ApplicationRelease `json:"data"`
	TotalCount      int                  `json:"total_count"`
	Page            int                  `json:"page"`
	Limit           int                  `json:"limit"`
	TotalPages      int                  `json:"total_pages"`
	HasNextPage     bool                 `json:"has_next_page"`
	HasPreviousPage bool                 `json:"has_previous_page"`
}

// ApplicationReleaseLog is the crash log of a release, as returned by
// AppsReleasesService.Log. Content is nil when there is no log or it has expired.
type ApplicationReleaseLog struct {
	Content *string `json:"content"`
}

type ApplicationDomainStatus string

const (
	ApplicationDomainStatusPending ApplicationDomainStatus = "pending"
	ApplicationDomainStatusActive  ApplicationDomainStatus = "active"
	ApplicationDomainStatusMoved   ApplicationDomainStatus = "moved"
	ApplicationDomainStatusDeleted ApplicationDomainStatus = "deleted"
)

type ApplicationDomainSSLStatus string

const (
	ApplicationDomainSSLStatusPending ApplicationDomainSSLStatus = "pending"
	ApplicationDomainSSLStatusActive  ApplicationDomainSSLStatus = "active"
	ApplicationDomainSSLStatusFailed  ApplicationDomainSSLStatus = "failed"
)

// ApplicationDomainRedirectStatus is the HTTP status of a domain-to-domain redirect.
type ApplicationDomainRedirectStatus int

const (
	ApplicationDomainRedirectStatusMovedPermanently  ApplicationDomainRedirectStatus = 301
	ApplicationDomainRedirectStatusFound             ApplicationDomainRedirectStatus = 302
	ApplicationDomainRedirectStatusTemporaryRedirect ApplicationDomainRedirectStatus = 307
	ApplicationDomainRedirectStatusPermanentRedirect ApplicationDomainRedirectStatus = 308
)

// ApplicationDomain is a custom domain of an application.
type ApplicationDomain struct {
	ID       string `json:"id"`
	Hostname string `json:"hostname"`
	// Apex is true for a registrable root domain, which needs a DNS provider that flattens CNAME.
	Apex bool `json:"apex"`
	// CompanionOf is the id of the main domain when this is its automatic www/root companion.
	CompanionOf *string `json:"companion_of"`
	// RedirectTo is the id of another domain of the app this one redirects to; nil serves the app.
	RedirectTo     *string                         `json:"redirect_to"`
	RedirectStatus ApplicationDomainRedirectStatus `json:"redirect_status"`
	PathPrefix     *string                         `json:"path_prefix"`
	Port           int                             `json:"port"`
	Status         ApplicationDomainStatus         `json:"status"`
	SSLStatus      ApplicationDomainSSLStatus      `json:"ssl_status"`
	CreatedAt      time.Time                       `json:"created_at"`
}

type ApplicationDomainDNSRecordType string

const (
	ApplicationDomainDNSRecordTypeCNAME ApplicationDomainDNSRecordType = "CNAME"
	ApplicationDomainDNSRecordTypeTXT   ApplicationDomainDNSRecordType = "TXT"
)

type ApplicationDomainDNSRecordStatus string

const (
	ApplicationDomainDNSRecordStatusPending ApplicationDomainDNSRecordStatus = "pending"
	ApplicationDomainDNSRecordStatusActive  ApplicationDomainDNSRecordStatus = "active"
)

// ApplicationDomainDNSRecord is a record to create at the DNS provider of a domain.
type ApplicationDomainDNSRecord struct {
	Type   ApplicationDomainDNSRecordType   `json:"type"`
	Name   string                           `json:"name"`
	Value  string                           `json:"value"`
	Status ApplicationDomainDNSRecordStatus `json:"status"`
}

// ApplicationDomainConnect is the Domain Connect link of a domain.
type ApplicationDomainConnect struct {
	URL string `json:"url"`
}

// ApplicationDomainAddBody is the body of POST /v1/apps/:id/domains. Zero values are omitted.
type ApplicationDomainAddBody struct {
	Hostname string `json:"hostname"`
	// WWW creates the automatic www/root companion; nil keeps the server default (true).
	WWW *bool `json:"www,omitempty"`
	// Port is 1 to 65535; 0 keeps the default (80).
	Port int `json:"port,omitempty"`
	// PathPrefix is a literal path starting with "/" and without a trailing "/".
	PathPrefix string `json:"path_prefix,omitempty"`
	// RedirectTo is the id of another domain of the same app.
	RedirectTo     string                          `json:"redirect_to,omitempty"`
	RedirectStatus ApplicationDomainRedirectStatus `json:"redirect_status,omitempty"`
}

// ApplicationDomainUpdateBody is the body of PATCH /v1/apps/:id/domains/:domainId.
// Only set fields are sent; NullableNull clears PathPrefix or RedirectTo.
type ApplicationDomainUpdateBody struct {
	Port           *int                            `json:"port,omitempty"`
	PathPrefix     *Nullable[string]               `json:"path_prefix,omitempty"`
	RedirectTo     *Nullable[string]               `json:"redirect_to,omitempty"`
	RedirectStatus ApplicationDomainRedirectStatus `json:"redirect_status,omitempty"`
	// Primary swaps the domain with its companion as the main one.
	Primary bool `json:"primary,omitempty"`
}

type ApplicationWebhook struct {
	WebhookURL string `json:"webhook_url"`
	RepoOwner  string `json:"repo_owner"`
	RepoName   string `json:"repo_name"`
	// Branch is the only branch the auto-deploy reacts to. nil is a link created
	// without one: it reacts to a push on main or master, as it always did.
	Branch *string `json:"branch"`
}

type ApplicationSubdomainResponse struct {
	Subdomain string `json:"subdomain"`
}

type ApplicationWebPublish struct {
	Subdomain *string `json:"subdomain"`
	// Domains are the hostnames of the custom domains.
	Domains []string        `json:"domains"`
	Type    ApplicationType `json:"type"`
}

// ApplicationRuntimeEntry is one entry of GET /v1/apps/runtimes, keyed by runtime
// name (e.g. "javascript", "python").
type ApplicationRuntimeEntry struct {
	Recommended string   `json:"recommended"`
	Latest      string   `json:"latest"`
	Specific    []string `json:"specific"`
}

// ApplicationRuntimes is GET /v1/apps/runtimes, a map keyed by
// runtime name.
type ApplicationRuntimes map[ApplicationLanguage]ApplicationRuntimeEntry

// ---------------------------------------------------------------------------
// Request bodies
// ---------------------------------------------------------------------------

// ApplicationCreateParams is the body of POST /v1/apps.
// It is multipart/form-data on the wire: File is streamed as the `file`
// part, every other field goes as a text part.
//
// Exactly one of File or SnapshotID must be set: neither -> SOURCE_REQUIRED,
// both -> SOURCE_CONFLICT (server-side validation; this SDK does not
// duplicate that check).
type ApplicationCreateParams struct {
	// File is the application zip. Mutually exclusive with SnapshotID.
	File io.Reader
	// FileName is the multipart filename for File. Defaults to "app.zip".
	FileName string
	// SnapshotID creates the app from an existing application snapshot
	// instead of a zip. Mutually exclusive with File.
	SnapshotID string

	Name        string
	Description *Nullable[string]
	// Memory is RAM in MB. Required unless SnapshotID is set; 0 omits the
	// field so the server can fall back to the snapshot's own memory.
	Memory  int
	Main    string
	Version ApplicationVersion
	// Language forces the language; empty lets the platform detect it from the
	// project manifest.
	Language ApplicationLanguage
	Start    string
	Build    string
	// WorkspaceID associates the new app with a workspace when set.
	WorkspaceID string
	// Subdomain: "random" (or empty) lets the platform pick one.
	Subdomain string
	Envs      []ApplicationEnvironmentInput
	// AutoRestart sets whether the platform restarts the application after a crash; nil leaves the platform default.
	AutoRestart *bool
	// Region is the region to create the app in . Empty uses the account's default region.
	Region RegionID
}

// ApplicationRestartBody is the optional body of POST /v1/apps/:id/restart.
// No body (or a zero-value
// ApplicationRestartBody) means a normal restart, reusing the install/build cache.
type ApplicationRestartBody struct {
	// ReinstallDependencies reinstalls dependencies from scratch, ignoring
	// the install cache.
	ReinstallDependencies *bool `json:"reinstall_dependencies,omitempty"`
	// ForceBuild re-runs the build command even without a code change.
	// Counts as a deploy against the plan's hourly limit.
	ForceBuild *bool `json:"force_build,omitempty"`
}

// ApplicationUpdateConfigBody is the body of PATCH /v1/apps/:id/config.
// Every field is optional, but at least one must be set. Use NullableNull to
// clear Description/StartCommand/BuildCommand; nil leaves the value untouched.
type ApplicationUpdateConfigBody struct {
	Name         *string              `json:"name,omitempty"`
	Description  *Nullable[string]    `json:"description,omitempty"`
	MainFile     *string              `json:"main_file,omitempty"`
	Version      *ApplicationVersion  `json:"version,omitempty"`
	StartCommand *Nullable[string]    `json:"start_command,omitempty"`
	BuildCommand *Nullable[string]    `json:"build_command,omitempty"`
	RAM          *int                 `json:"ram,omitempty"`
	Language     *ApplicationLanguage `json:"language,omitempty"`
	// AutoRestart sets whether the platform restarts the application after a crash; nil leaves it untouched.
	AutoRestart *bool `json:"auto_restart,omitempty"`
	// Deploy changes the deploy behavior; nil leaves it untouched.
	// ZeroDowntime "on" needs PlanFeatures.ZeroDowntime and AutoRollback true
	// needs PlanFeatures.AutoRollback; without them the call fails with 403
	// PLAN_DOES_NOT_SUPPORT_ZERO_DOWNTIME / PLAN_DOES_NOT_SUPPORT_AUTO_ROLLBACK.
	Deploy *ApplicationDeploySettingsUpdate `json:"deploy,omitempty"`
}

// ApplicationDeploySettingsUpdate is the Deploy field of ApplicationUpdateConfigBody.
// Every field is optional: nil leaves the value untouched.
type ApplicationDeploySettingsUpdate struct {
	ZeroDowntime *ApplicationZeroDowntime `json:"zero_downtime,omitempty"`
	AutoRollback *bool                    `json:"auto_rollback,omitempty"`
	// HealthCheckPath must start with "/", have at most 200 characters and be
	// printable ASCII without spaces (percent-encode anything else). Use
	// NullableNull to clear it (back to "/").
	HealthCheckPath *Nullable[string] `json:"health_check_path,omitempty"`
}

// ApplicationPurgeCacheBody is the body of POST /v1/apps/:id/network/purge-cache.
// Both fields empty/nil purges every
// host of the app.
type ApplicationPurgeCacheBody struct {
	Hostnames []string `json:"hostnames,omitempty"`
	Paths     []string `json:"paths,omitempty"`
}

// ApplicationWebhookCreateBody is the body of POST /v1/apps/:id/deploys/webhook.
// The first four fields are required. Branch is optional: without it a push on main or
// master deploys, as it always did; with it, only a push on that branch does. Linking
// again with another Branch changes it; linking again without one goes back to main or master.
type ApplicationWebhookCreateBody struct {
	Owner     string `json:"owner"`
	RepoName  string `json:"repo_name"`
	RepoID    string `json:"repo_id"`
	AccountID string `json:"account_id"`
	Branch    string `json:"branch,omitempty"`
	// ConfirmDetach: see ApplicationFileWriteBody.ConfirmDetach.
	ConfirmDetach bool `json:"confirm_detach,omitempty"`
}

// ApplicationFileWriteBody is the body of PUT /v1/apps/:id/files.
// Content omitted creates/truncates an
// empty file.
type ApplicationFileWriteBody struct {
	Path         string     `json:"path"`
	Content      *string    `json:"content,omitempty"`
	LastModified *time.Time `json:"last_modified,omitempty"`
	// ConfirmDetach confirms that the change detaches the application from its
	// template. An application that came from an open template (one that lets
	// you change the code) stops receiving versions of the template when its
	// code is changed: without ConfirmDetach set to true the call fails with
	// 409 TEMPLATE_DETACH_CONFIRMATION_REQUIRED and changes nothing (see
	// TemplateDetachConfirmationAction); with it the change is made and the
	// application is detached. Ignored for an application that does not come
	// from a template. The same field exists on ApplicationFileMoveBody,
	// ApplicationFileDeleteBody, ApplicationFileUploadParams and
	// ApplicationWebhookCreateBody.
	ConfirmDetach bool `json:"confirm_detach,omitempty"`
}

// ApplicationFileListParams contains the optional file-list filter.
type ApplicationFileListParams struct{ Path string }

// ApplicationFileReadParams contains the required file-content path.
type ApplicationFileReadParams struct{ Path string }

// ApplicationFileDeleteBody is the JSON body of DELETE /v1/apps/:id/files.
type ApplicationFileDeleteBody struct {
	Path string `json:"path"`
	// ConfirmDetach: see ApplicationFileWriteBody.ConfirmDetach.
	ConfirmDetach bool `json:"confirm_detach,omitempty"`
}

// ApplicationFileSpaceReleased says when the disk space of a deleted file is given back.
type ApplicationFileSpaceReleased string

const (
	// ApplicationFileSpaceReleasedNow: the space is free as soon as the call returns.
	ApplicationFileSpaceReleasedNow ApplicationFileSpaceReleased = "now"
	// ApplicationFileSpaceReleasedOnRestart: the space is free only after the application restarts.
	ApplicationFileSpaceReleasedOnRestart ApplicationFileSpaceReleased = "on_restart"
)

// ApplicationFileDeleteResponse is the answer of DELETE /v1/apps/:id/files.
// SpaceReleased is empty when the API does not report it.
type ApplicationFileDeleteResponse struct {
	SpaceReleased ApplicationFileSpaceReleased `json:"space_released"`
}

// ApplicationFileMoveBody is the body of PATCH /v1/apps/:id/files.
type ApplicationFileMoveBody struct {
	Path string `json:"path"`
	To   string `json:"to"`
	// ConfirmDetach: see ApplicationFileWriteBody.ConfirmDetach.
	ConfirmDetach bool `json:"confirm_detach,omitempty"`
}

// ApplicationReleasesListParams contains the optional filters of AppsReleasesService.List.
// WorkspaceID is sent the same way as rest.WithWorkspaceID; an explicit
// rest.WithWorkspaceID option passed to List takes precedence.
type ApplicationReleasesListParams struct {
	// Page is 1-based; 0 omits it and the API uses its default.
	Page int
	// Limit defaults to 20 on the API; the maximum is 50 (larger values are rejected); 0 omits it.
	Limit       int
	WorkspaceID string
}

// ---------------------------------------------------------------------------
// appPath helper
// ---------------------------------------------------------------------------

// appPath builds /v1/apps/:id<suffix>, URL-encoding id.
func appPath(id, suffix string) string {
	return "/v1/apps/" + url.PathEscape(id) + suffix
}

// ---------------------------------------------------------------------------
// AppsService — top-level routes
// ---------------------------------------------------------------------------

func (s *appsServiceImpl) Runtimes(ctx context.Context, opts ...rest.RequestOpt) (ApplicationRuntimes, error) {
	data, err := s.rest.Do(ctx, http.MethodGet, "/v1/apps/runtimes", nil, nil, "", opts...)
	if err != nil {
		return nil, err
	}
	return rest.DecodeJSON[ApplicationRuntimes](data)
}

func (s *appsServiceImpl) StatusAll(ctx context.Context, opts ...rest.RequestOpt) ([]ApplicationStatusShort, error) {
	data, err := s.rest.Do(ctx, http.MethodGet, "/v1/apps/status", nil, nil, "", opts...)
	if err != nil {
		return nil, err
	}
	return rest.DecodeJSON[[]ApplicationStatusShort](data)
}

func (s *appsServiceImpl) Get(ctx context.Context, id string, opts ...rest.RequestOpt) (Application, error) {
	data, err := s.rest.Do(ctx, http.MethodGet, appPath(id, ""), nil, nil, "", opts...)
	if err != nil {
		return Application{}, err
	}
	return rest.DecodeJSON[Application](data)
}

// WaitOptions tunes the wait helpers: WaitUntilReady, Apps.Download, the
// snapshot job waits (SnapshotJobs.Wait, Snapshots.CreateAndWait) and the stack
// waits (WaitForCreate, WaitForRestore and the *AndWait that run them). Timeout is always the total wait; the limit of each request
// is rest.WithRequestTimeout, passed as a request option. A nil *WaitOptions
// means every default.
type WaitOptions struct {
	// Interval is the pause between polls. Default 2 s.
	Interval time.Duration
	// Timeout is the total wait. Zero is the default of the method:
	// DefaultWaitTimeout (30 minutes) for the snapshot and stack waits and
	// Apps.Download, and no limit besides ctx for WaitUntilReady. A negative
	// value removes the limit. When it passes the method returns a
	// *WaitTimeoutError; the work keeps going on the server. For the stack
	// waits it is one total for all the jobs.
	Timeout time.Duration
	// OnProgress is called with the job on every poll of a snapshot job wait
	// while the job has not ended: Status, and Progress while it is running.
	OnProgress func(SnapshotJob)
}

// AppNotReadyError is returned by WaitUntilReady when the build ended with the
// app "down". The cause is in the app log (Apps.Logs).
type AppNotReadyError struct {
	Code string // the app's LastBuildError, or "APP_DOWN" when the API sent none
	App  Application
}

func (e *AppNotReadyError) Error() string {
	return fmt.Sprintf("%s: application %s is down after the build; read its logs for the cause", e.Code, e.App.ID)
}

func (s *appsServiceImpl) WaitUntilReady(ctx context.Context, id string, opts *WaitOptions, reqOpts ...rest.RequestOpt) (Application, error) {
	poll := newPoller(opts, 2*time.Second, 0)
	for {
		app, err := s.Get(ctx, id, reqOpts...)
		if err != nil {
			return Application{}, err
		}
		switch app.Status {
		case ApplicationStatusUp:
			return app, nil
		case ApplicationStatusDown:
			code := "APP_DOWN"
			if app.LastBuildError != nil {
				code = string(*app.LastBuildError)
			}
			return app, &AppNotReadyError{Code: code, App: app}
		}
		again, waitErr := poll.next(ctx)
		if waitErr != nil {
			return app, waitErr
		}
		if !again {
			return app, &WaitTimeoutError{Timeout: poll.timeout}
		}
	}
}

func (s *appsServiceImpl) Status(ctx context.Context, id string, opts ...rest.RequestOpt) (ApplicationStatusInfo, error) {
	data, err := s.rest.Do(ctx, http.MethodGet, appPath(id, "/status"), nil, nil, "", opts...)
	if err != nil {
		return ApplicationStatusInfo{}, err
	}
	return rest.DecodeJSON[ApplicationStatusInfo](data)
}

func (s *appsServiceImpl) Realtime(ctx context.Context, id string, params *ApplicationRealtimeParams, opts ...rest.RequestOpt) (*ApplicationRealtimeEventStream, error) {
	q := url.Values{}
	if params != nil && params.Since != 0 {
		q.Set("since", strconv.FormatInt(params.Since, 10))
	}
	if params != nil && params.Metrics {
		q.Set("metrics", "true")
	}
	stream, err := rest.OpenEventStream(ctx, s.rest, appPath(id, "/realtime"), q, opts...)
	if err != nil {
		return nil, err
	}
	return &ApplicationRealtimeEventStream{EventStream: stream}, nil
}

func (s *appsServiceImpl) Metrics(ctx context.Context, id string, params *ApplicationMetricsParams, opts ...rest.RequestOpt) ([]ApplicationMetric, error) {
	q := url.Values{}
	if params != nil {
		addQueryParam(q, "range", params.Range)
		if params.Since != 0 {
			q.Set("since", strconv.FormatInt(params.Since, 10))
		}
	}
	data, err := s.rest.Do(ctx, http.MethodGet, appPath(id, "/metrics"), q, nil, "", opts...)
	if err != nil {
		return nil, err
	}
	return rest.DecodeJSON[[]ApplicationMetric](data)
}

func (s *appsServiceImpl) Logs(ctx context.Context, id string, opts ...rest.RequestOpt) (string, error) {
	data, err := s.rest.Do(ctx, http.MethodGet, appPath(id, "/logs"), nil, nil, "", opts...)
	if err != nil {
		return "", err
	}
	return rest.DecodeJSON[string](data)
}

func (s *appsServiceImpl) Download(ctx context.Context, id string, opts *WaitOptions, reqOpts ...rest.RequestOpt) (io.ReadCloser, error) {
	snapshots := newSnapshotsService(s.rest)
	snapshot, err := snapshots.CreateAndWait(ctx, id, SnapshotScopeApplications, opts, reqOpts...)
	if err != nil {
		return nil, err
	}
	return snapshots.Download(ctx, id, snapshot.ID, SnapshotScopeApplications, reqOpts...)
}

func (s *appsServiceImpl) DownloadToFile(ctx context.Context, id, path string, opts *WaitOptions, reqOpts ...rest.RequestOpt) (int64, error) {
	snapshots := newSnapshotsService(s.rest)
	snapshot, err := snapshots.CreateAndWait(ctx, id, SnapshotScopeApplications, opts, reqOpts...)
	if err != nil {
		return 0, err
	}
	return snapshots.DownloadToFile(ctx, id, snapshot.ID, SnapshotScopeApplications, path, reqOpts...)
}

func (s *appsServiceImpl) Create(ctx context.Context, params ApplicationCreateParams, opts ...rest.RequestOpt) (Application, error) {
	var fields []multipartField

	if params.File != nil {
		fileName := params.FileName
		if fileName == "" {
			fileName = "app.zip"
		}
		fields = append(fields, multipartField{Name: "file", FileName: fileName, Reader: params.File})
	}
	if params.SnapshotID != "" {
		fields = append(fields, multipartField{Name: "snapshot_id", Value: params.SnapshotID})
	}
	fields = append(fields, multipartField{Name: "name", Value: params.Name})
	if params.Description != nil {
		value := ""
		if params.Description.Value != nil {
			value = *params.Description.Value
		}
		fields = append(fields, multipartField{Name: "description", Value: value})
	}
	if params.Memory > 0 {
		fields = append(fields, multipartField{Name: "memory", Value: strconv.Itoa(params.Memory)})
	}
	if params.Main != "" {
		fields = append(fields, multipartField{Name: "main", Value: params.Main})
	}
	if params.Version != "" {
		fields = append(fields, multipartField{Name: "version", Value: string(params.Version)})
	}
	if params.Language != "" {
		fields = append(fields, multipartField{Name: "language", Value: string(params.Language)})
	}
	if params.Start != "" {
		fields = append(fields, multipartField{Name: "start", Value: params.Start})
	}
	if params.Build != "" {
		fields = append(fields, multipartField{Name: "build", Value: params.Build})
	}
	if params.WorkspaceID != "" {
		fields = append(fields, multipartField{Name: "workspace_id", Value: params.WorkspaceID})
	}
	if params.Subdomain != "" {
		fields = append(fields, multipartField{Name: "subdomain", Value: params.Subdomain})
	}
	if len(params.Envs) > 0 {
		b, err := json.Marshal(params.Envs)
		if err != nil {
			return Application{}, fmt.Errorf("vertracloud: encode envs: %w", err)
		}
		fields = append(fields, multipartField{Name: "envs", Value: string(b)})
	}
	if params.AutoRestart != nil {
		fields = append(fields, multipartField{Name: "auto_restart", Value: strconv.FormatBool(*params.AutoRestart)})
	}
	if params.Region != "" {
		fields = append(fields, multipartField{Name: "region", Value: string(params.Region)})
	}

	body, contentType := newMultipartBody(fields)
	data, err := s.rest.Do(ctx, http.MethodPost, "/v1/apps", nil, body, contentType, opts...)
	if err != nil {
		return Application{}, err
	}
	return rest.DecodeJSON[Application](data)
}

func (s *appsServiceImpl) CreateFromImage(ctx context.Context, params ApplicationCreateFromImageParams, opts ...rest.RequestOpt) (Application, error) {
	payload, err := json.Marshal(params)
	if err != nil {
		return Application{}, fmt.Errorf("vertracloud: encode request body: %w", err)
	}
	data, err := s.rest.Do(ctx, http.MethodPost, "/v1/apps/image", nil, bytes.NewReader(payload), "application/json", opts...)
	if err != nil {
		return Application{}, err
	}
	return rest.DecodeJSON[Application](data)
}

func (s *appsServiceImpl) Start(ctx context.Context, id string, opts ...rest.RequestOpt) (ApplicationOperationResponse, error) {
	data, err := s.rest.Do(ctx, http.MethodPost, appPath(id, "/start"), nil, nil, "", opts...)
	if err != nil {
		return ApplicationOperationResponse{}, err
	}
	return rest.DecodeJSON[ApplicationOperationResponse](data)
}

func (s *appsServiceImpl) Stop(ctx context.Context, id string, opts ...rest.RequestOpt) (ApplicationOperationResponse, error) {
	data, err := s.rest.Do(ctx, http.MethodPost, appPath(id, "/stop"), nil, nil, "", opts...)
	if err != nil {
		return ApplicationOperationResponse{}, err
	}
	return rest.DecodeJSON[ApplicationOperationResponse](data)
}

func (s *appsServiceImpl) Restart(ctx context.Context, id string, body *ApplicationRestartBody, opts ...rest.RequestOpt) (ApplicationOperationResponse, error) {
	var b ApplicationRestartBody
	if body != nil {
		b = *body
	}
	payload, err := json.Marshal(b)
	if err != nil {
		return ApplicationOperationResponse{}, fmt.Errorf("vertracloud: encode request body: %w", err)
	}
	data, err := s.rest.Do(ctx, http.MethodPost, appPath(id, "/restart"), nil, bytes.NewReader(payload), "application/json", opts...)
	if err != nil {
		return ApplicationOperationResponse{}, err
	}
	return rest.DecodeJSON[ApplicationOperationResponse](data)
}

func (s *appsServiceImpl) UpdateConfig(ctx context.Context, id string, body ApplicationUpdateConfigBody, opts ...rest.RequestOpt) (string, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("vertracloud: encode request body: %w", err)
	}
	data, err := s.rest.Do(ctx, http.MethodPatch, appPath(id, "/config"), nil, bytes.NewReader(payload), "application/json", opts...)
	if err != nil {
		return "", err
	}
	return rest.DecodeJSON[string](data)
}

func (s *appsServiceImpl) Delete(ctx context.Context, id string, opts ...rest.RequestOpt) error {
	_, err := s.rest.Do(ctx, http.MethodDelete, appPath(id, ""), nil, nil, "", opts...)
	return err
}

// ---------------------------------------------------------------------------
// Deploys / Deploys.Webhook
// ---------------------------------------------------------------------------

// AppsDeploysService groups the /v1/apps/:id/deploys* routes.
type AppsDeploysService interface {
	// List: GET /v1/apps/:id/deploys — scope apps:read.
	List(ctx context.Context, id string, opts ...rest.RequestOpt) ([]ApplicationDeployment, error)
	Webhook() AppsDeploysWebhookService
}

type appsDeploysServiceImpl struct{ rest rest.Client }

func (s *appsServiceImpl) Deploys() AppsDeploysService { return &appsDeploysServiceImpl{rest: s.rest} }

func (d *appsDeploysServiceImpl) List(ctx context.Context, id string, opts ...rest.RequestOpt) ([]ApplicationDeployment, error) {
	data, err := d.rest.Do(ctx, http.MethodGet, appPath(id, "/deploys"), nil, nil, "", opts...)
	if err != nil {
		return nil, err
	}
	return rest.DecodeJSON[[]ApplicationDeployment](data)
}

func (d *appsDeploysServiceImpl) Webhook() AppsDeploysWebhookService {
	return &appsDeploysWebhookServiceImpl{rest: d.rest}
}

// AppsDeploysWebhookService groups the /v1/apps/:id/deploys/webhook routes.
type AppsDeploysWebhookService interface {
	// Get: GET /v1/apps/:id/deploys/webhook — scope apps:read.
	Get(ctx context.Context, id string, opts ...rest.RequestOpt) (ApplicationWebhook, error)
	// Create: POST /v1/apps/:id/deploys/webhook — scope apps:write.
	Create(ctx context.Context, id string, body ApplicationWebhookCreateBody, opts ...rest.RequestOpt) (ApplicationWebhook, error)
	// Delete: DELETE /v1/apps/:id/deploys/webhook — scope apps:write.
	Delete(ctx context.Context, id string, opts ...rest.RequestOpt) error
}

type appsDeploysWebhookServiceImpl struct{ rest rest.Client }

func (w *appsDeploysWebhookServiceImpl) Get(ctx context.Context, id string, opts ...rest.RequestOpt) (ApplicationWebhook, error) {
	data, err := w.rest.Do(ctx, http.MethodGet, appPath(id, "/deploys/webhook"), nil, nil, "", opts...)
	if err != nil {
		return ApplicationWebhook{}, err
	}
	return rest.DecodeJSON[ApplicationWebhook](data)
}

func (w *appsDeploysWebhookServiceImpl) Create(ctx context.Context, id string, body ApplicationWebhookCreateBody, opts ...rest.RequestOpt) (ApplicationWebhook, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return ApplicationWebhook{}, fmt.Errorf("vertracloud: encode request body: %w", err)
	}
	data, err := w.rest.Do(ctx, http.MethodPost, appPath(id, "/deploys/webhook"), nil, bytes.NewReader(payload), "application/json", opts...)
	if err != nil {
		return ApplicationWebhook{}, err
	}
	return rest.DecodeJSON[ApplicationWebhook](data)
}

func (w *appsDeploysWebhookServiceImpl) Delete(ctx context.Context, id string, opts ...rest.RequestOpt) error {
	_, err := w.rest.Do(ctx, http.MethodDelete, appPath(id, "/deploys/webhook"), nil, nil, "", opts...)
	return err
}

// ---------------------------------------------------------------------------
// Network
// ---------------------------------------------------------------------------

// AppsNetworkService groups the /v1/apps/:id/network/* routes.
type AppsNetworkService interface {
	// PurgeCache: POST /v1/apps/:id/network/purge-cache — scope apps:write.
	// body may be nil, sent as an empty {} object.
	PurgeCache(ctx context.Context, id string, body *ApplicationPurgeCacheBody, opts ...rest.RequestOpt) error
	// SetSubdomain: PATCH /v1/apps/:id/network/subdomain — scope apps:write.
	SetSubdomain(ctx context.Context, id, subdomain string, opts ...rest.RequestOpt) (ApplicationSubdomainResponse, error)
	// Publish: POST /v1/apps/:id/network/publish — scope apps:write.
	// subdomain empty lets the platform pick one (a plan without
	// PlanFeatures.CustomSubdomain always gets a random one).
	Publish(ctx context.Context, id, subdomain string, opts ...rest.RequestOpt) (ApplicationWebPublish, error)
	// PublishWithPort is Publish plus the port the app listens on (1–65535).
	// Required for an app on a custom image created without web; ignored for
	// other apps. A nil port leaves it out.
	PublishWithPort(ctx context.Context, id, subdomain string, port *int, opts ...rest.RequestOpt) (ApplicationWebPublish, error)
	// Unpublish: DELETE /v1/apps/:id/network/publish — scope apps:write.
	// Frees the subdomain, removes the custom domains, and makes the app
	// private.
	Unpublish(ctx context.Context, id string, opts ...rest.RequestOpt) (ApplicationWebPublish, error)
}

type appsNetworkServiceImpl struct{ rest rest.Client }

func (s *appsServiceImpl) Network() AppsNetworkService { return &appsNetworkServiceImpl{rest: s.rest} }

func (n *appsNetworkServiceImpl) PurgeCache(ctx context.Context, id string, body *ApplicationPurgeCacheBody, opts ...rest.RequestOpt) error {
	var b ApplicationPurgeCacheBody
	if body != nil {
		b = *body
	}
	payload, err := json.Marshal(b)
	if err != nil {
		return fmt.Errorf("vertracloud: encode request body: %w", err)
	}
	_, err = n.rest.Do(ctx, http.MethodPost, appPath(id, "/network/purge-cache"), nil, bytes.NewReader(payload), "application/json", opts...)
	return err
}

func (n *appsNetworkServiceImpl) SetSubdomain(ctx context.Context, id, subdomain string, opts ...rest.RequestOpt) (ApplicationSubdomainResponse, error) {
	body := struct {
		Subdomain string `json:"subdomain"`
	}{Subdomain: subdomain}
	payload, err := json.Marshal(body)
	if err != nil {
		return ApplicationSubdomainResponse{}, fmt.Errorf("vertracloud: encode request body: %w", err)
	}
	data, err := n.rest.Do(ctx, http.MethodPatch, appPath(id, "/network/subdomain"), nil, bytes.NewReader(payload), "application/json", opts...)
	if err != nil {
		return ApplicationSubdomainResponse{}, err
	}
	return rest.DecodeJSON[ApplicationSubdomainResponse](data)
}

func (n *appsNetworkServiceImpl) Publish(ctx context.Context, id, subdomain string, opts ...rest.RequestOpt) (ApplicationWebPublish, error) {
	return n.PublishWithPort(ctx, id, subdomain, nil, opts...)
}

func (n *appsNetworkServiceImpl) PublishWithPort(ctx context.Context, id, subdomain string, port *int, opts ...rest.RequestOpt) (ApplicationWebPublish, error) {
	body := struct {
		Subdomain string `json:"subdomain,omitempty"`
		Port      *int   `json:"port,omitempty"`
	}{Subdomain: subdomain, Port: port}
	payload, err := json.Marshal(body)
	if err != nil {
		return ApplicationWebPublish{}, fmt.Errorf("vertracloud: encode request body: %w", err)
	}
	data, err := n.rest.Do(ctx, http.MethodPost, appPath(id, "/network/publish"), nil, bytes.NewReader(payload), "application/json", opts...)
	if err != nil {
		return ApplicationWebPublish{}, err
	}
	return rest.DecodeJSON[ApplicationWebPublish](data)
}

func (n *appsNetworkServiceImpl) Unpublish(ctx context.Context, id string, opts ...rest.RequestOpt) (ApplicationWebPublish, error) {
	data, err := n.rest.Do(ctx, http.MethodDelete, appPath(id, "/network/publish"), nil, nil, "", opts...)
	if err != nil {
		return ApplicationWebPublish{}, err
	}
	return rest.DecodeJSON[ApplicationWebPublish](data)
}

// ---------------------------------------------------------------------------
// Domains
// ---------------------------------------------------------------------------

// AppsDomainsService groups the /v1/apps/:id/domains/* routes.
type AppsDomainsService interface {
	// List: GET /v1/apps/:id/domains — scope apps:read.
	List(ctx context.Context, id string, opts ...rest.RequestOpt) ([]ApplicationDomain, error)
	// Add: POST /v1/apps/:id/domains — scope apps:write. Returns the created
	// domain and its automatic companion, when there is one.
	Add(ctx context.Context, id string, body ApplicationDomainAddBody, opts ...rest.RequestOpt) ([]ApplicationDomain, error)
	// Update: PATCH /v1/apps/:id/domains/:domainId — scope apps:write.
	Update(ctx context.Context, id, domainID string, body ApplicationDomainUpdateBody, opts ...rest.RequestOpt) ([]ApplicationDomain, error)
	// Remove: DELETE /v1/apps/:id/domains/:domainId — scope apps:write. Also
	// removes the automatic companion.
	Remove(ctx context.Context, id, domainID string, opts ...rest.RequestOpt) error
	// DNS: GET /v1/apps/:id/domains/:domainId/dns — scope apps:read.
	DNS(ctx context.Context, id, domainID string, opts ...rest.RequestOpt) ([]ApplicationDomainDNSRecord, error)
	// Connect: POST /v1/apps/:id/domains/:domainId/connect — scope apps:write.
	// Fails with 404 DOMAIN_CONNECT_UNAVAILABLE when the provider is not supported.
	Connect(ctx context.Context, id, domainID string, opts ...rest.RequestOpt) (ApplicationDomainConnect, error)
}

type appsDomainsServiceImpl struct{ rest rest.Client }

func (s *appsServiceImpl) Domains() AppsDomainsService { return &appsDomainsServiceImpl{rest: s.rest} }

func domainPath(id, domainID, suffix string) string {
	return appPath(id, "/domains/"+url.PathEscape(domainID)+suffix)
}

func (d *appsDomainsServiceImpl) List(ctx context.Context, id string, opts ...rest.RequestOpt) ([]ApplicationDomain, error) {
	data, err := d.rest.Do(ctx, http.MethodGet, appPath(id, "/domains"), nil, nil, "", opts...)
	if err != nil {
		return nil, err
	}
	return rest.DecodeJSON[[]ApplicationDomain](data)
}

func (d *appsDomainsServiceImpl) Add(ctx context.Context, id string, body ApplicationDomainAddBody, opts ...rest.RequestOpt) ([]ApplicationDomain, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("vertracloud: encode request body: %w", err)
	}
	data, err := d.rest.Do(ctx, http.MethodPost, appPath(id, "/domains"), nil, bytes.NewReader(payload), "application/json", opts...)
	if err != nil {
		return nil, err
	}
	return rest.DecodeJSON[[]ApplicationDomain](data)
}

func (d *appsDomainsServiceImpl) Update(ctx context.Context, id, domainID string, body ApplicationDomainUpdateBody, opts ...rest.RequestOpt) ([]ApplicationDomain, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("vertracloud: encode request body: %w", err)
	}
	data, err := d.rest.Do(ctx, http.MethodPatch, domainPath(id, domainID, ""), nil, bytes.NewReader(payload), "application/json", opts...)
	if err != nil {
		return nil, err
	}
	return rest.DecodeJSON[[]ApplicationDomain](data)
}

func (d *appsDomainsServiceImpl) Remove(ctx context.Context, id, domainID string, opts ...rest.RequestOpt) error {
	_, err := d.rest.Do(ctx, http.MethodDelete, domainPath(id, domainID, ""), nil, nil, "", opts...)
	return err
}

func (d *appsDomainsServiceImpl) DNS(ctx context.Context, id, domainID string, opts ...rest.RequestOpt) ([]ApplicationDomainDNSRecord, error) {
	data, err := d.rest.Do(ctx, http.MethodGet, domainPath(id, domainID, "/dns"), nil, nil, "", opts...)
	if err != nil {
		return nil, err
	}
	return rest.DecodeJSON[[]ApplicationDomainDNSRecord](data)
}

func (d *appsDomainsServiceImpl) Connect(ctx context.Context, id, domainID string, opts ...rest.RequestOpt) (ApplicationDomainConnect, error) {
	data, err := d.rest.Do(ctx, http.MethodPost, domainPath(id, domainID, "/connect"), nil, nil, "", opts...)
	if err != nil {
		return ApplicationDomainConnect{}, err
	}
	return rest.DecodeJSON[ApplicationDomainConnect](data)
}

// ---------------------------------------------------------------------------
// Envs
// ---------------------------------------------------------------------------

// AppsEnvsService groups the /v1/apps/:id/envs* routes.
type AppsEnvsService interface {
	// List: GET /v1/apps/:id/envs — scope apps:envs.
	List(ctx context.Context, id string, opts ...rest.RequestOpt) ([]ApplicationEnvironment, error)
	// Set: POST /v1/apps/:id/envs — scope apps:envs. The wire body accepts
	// one env object or an array of them with no repeated key; this SDK
	// always sends an array (pass a single-element slice to set just one).
	Set(ctx context.Context, id string, envs []ApplicationEnvironmentInput, opts ...rest.RequestOpt) ([]ApplicationEnvironment, error)
	// Delete: DELETE /v1/apps/:id/envs/:envId — scope apps:envs.
	Delete(ctx context.Context, id, envID string, opts ...rest.RequestOpt) error
}

type appsEnvsServiceImpl struct{ rest rest.Client }

func (s *appsServiceImpl) Envs() AppsEnvsService { return &appsEnvsServiceImpl{rest: s.rest} }

func (e *appsEnvsServiceImpl) List(ctx context.Context, id string, opts ...rest.RequestOpt) ([]ApplicationEnvironment, error) {
	data, err := e.rest.Do(ctx, http.MethodGet, appPath(id, "/envs"), nil, nil, "", opts...)
	if err != nil {
		return nil, err
	}
	return rest.DecodeJSON[[]ApplicationEnvironment](data)
}

func (e *appsEnvsServiceImpl) Set(ctx context.Context, id string, envs []ApplicationEnvironmentInput, opts ...rest.RequestOpt) ([]ApplicationEnvironment, error) {
	payload, err := json.Marshal(envs)
	if err != nil {
		return nil, fmt.Errorf("vertracloud: encode request body: %w", err)
	}
	data, err := e.rest.Do(ctx, http.MethodPost, appPath(id, "/envs"), nil, bytes.NewReader(payload), "application/json", opts...)
	if err != nil {
		return nil, err
	}
	return rest.DecodeJSON[[]ApplicationEnvironment](data)
}

func (e *appsEnvsServiceImpl) Delete(ctx context.Context, id, envID string, opts ...rest.RequestOpt) error {
	_, err := e.rest.Do(ctx, http.MethodDelete, appPath(id, "/envs/"+url.PathEscape(envID)), nil, nil, "", opts...)
	return err
}

// ---------------------------------------------------------------------------
// Files
// ---------------------------------------------------------------------------

// AppsFilesService groups the /v1/apps/:id/files* routes. The file manager
// accepts files of up to 10 MiB; a larger one fails with 413 FILE_TOO_LARGE
// (ErrCodeFileTooLarge), and FileTooLargeMaxBytes gives the limit.
type AppsFilesService interface {
	// List: GET /v1/apps/:id/files — scope apps:files. path filters to a
	// directory; empty lists the root.
	List(ctx context.Context, id string, params ApplicationFileListParams, opts ...rest.RequestOpt) ([]ApplicationFile, error)
	// Tree: GET /v1/apps/:id/files/tree — scope apps:files.
	Tree(ctx context.Context, id string, opts ...rest.RequestOpt) ([]ApplicationFileTree, error)
	// Read: GET /v1/apps/:id/files/content — scope apps:files. path is
	// required.
	Read(ctx context.Context, id string, params ApplicationFileReadParams, opts ...rest.RequestOpt) (ApplicationFileContent, error)
	// Write: PUT /v1/apps/:id/files — scope apps:files. Creates or
	// overwrites the file at body.Path.
	Write(ctx context.Context, id string, body ApplicationFileWriteBody, opts ...rest.RequestOpt) error
	// Move: PATCH /v1/apps/:id/files — scope apps:files. Renames/moves
	// body.Path to body.To.
	Move(ctx context.Context, id string, body ApplicationFileMoveBody, opts ...rest.RequestOpt) error
	// Delete: DELETE /v1/apps/:id/files — scope apps:files. The answer says when the space of the file is released.
	Delete(ctx context.Context, id string, body ApplicationFileDeleteBody, opts ...rest.RequestOpt) (ApplicationFileDeleteResponse, error)
	// Upload: POST /v1/apps/:id/files/upload — scope apps:files.
	// multipart/form-data, streamed from params.File.
	Upload(ctx context.Context, id string, params ApplicationFileUploadParams, opts ...rest.RequestOpt) (ApplicationFileUploadResponse, error)
}

// ApplicationFileUploadParams is the input of AppsFilesService.Upload.
type ApplicationFileUploadParams struct {
	File     io.Reader
	FileName string
	// Restart, when non-nil, restarts (true) or not (false) the app after
	// the upload lands; nil uses the API default.
	Restart *bool
	// Path is the destination folder inside the application; empty means the root. A ZIP is extracted into it.
	Path string
	// Message is the commit message shown in the release history. Optional, up
	// to 500 characters; sent only when non-empty.
	Message string
	// ConfirmDetach: see ApplicationFileWriteBody.ConfirmDetach. Sent as the confirm_detach
	// query parameter, only when true.
	ConfirmDetach bool
}

// ApplicationFileUploadResponse is the successful response from POST /v1/apps/:id/files/upload.
type ApplicationFileUploadResponse struct {
	AppID              string    `json:"app_id"`
	UpdatedAt          time.Time `json:"updated_at"`
	RemovedDirectories []string  `json:"removed_directories,omitempty"`
	// ImageBuild is set only when the app runs a custom image: the upload was
	// a commit that rebuilds the image. Nil for a regular app.
	ImageBuild *ApplicationImageBuild `json:"image_build,omitempty"`
	// Message is a readable summary, for example that the image is rebuilding.
	// Empty when the API sends none.
	Message string `json:"message,omitempty"`
}

// ApplicationImageBuild is the image build started by a commit to an app on a
// custom image. Follow it with ImagesService.Logs(ctx, ImageID, ...) and the
// BuildID is the version it produces.
type ApplicationImageBuild struct {
	ImageID string `json:"image_id"`
	BuildID string `json:"build_id"`
}

type appsFilesServiceImpl struct{ rest rest.Client }

func (s *appsServiceImpl) Files() AppsFilesService { return &appsFilesServiceImpl{rest: s.rest} }

func (f *appsFilesServiceImpl) List(ctx context.Context, id string, params ApplicationFileListParams, opts ...rest.RequestOpt) ([]ApplicationFile, error) {
	q := url.Values{}
	addQueryParam(q, "path", params.Path)
	data, err := f.rest.Do(ctx, http.MethodGet, appPath(id, "/files"), q, nil, "", opts...)
	if err != nil {
		return nil, err
	}
	return rest.DecodeJSON[[]ApplicationFile](data)
}

func (f *appsFilesServiceImpl) Tree(ctx context.Context, id string, opts ...rest.RequestOpt) ([]ApplicationFileTree, error) {
	data, err := f.rest.Do(ctx, http.MethodGet, appPath(id, "/files/tree"), nil, nil, "", opts...)
	if err != nil {
		return nil, err
	}
	return rest.DecodeJSON[[]ApplicationFileTree](data)
}

func (f *appsFilesServiceImpl) Read(ctx context.Context, id string, params ApplicationFileReadParams, opts ...rest.RequestOpt) (ApplicationFileContent, error) {
	q := url.Values{}
	addQueryParam(q, "path", params.Path)
	data, err := f.rest.Do(ctx, http.MethodGet, appPath(id, "/files/content"), q, nil, "", opts...)
	if err != nil {
		return ApplicationFileContent{}, err
	}
	return rest.DecodeJSON[ApplicationFileContent](data)
}

func (f *appsFilesServiceImpl) Write(ctx context.Context, id string, body ApplicationFileWriteBody, opts ...rest.RequestOpt) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("vertracloud: encode request body: %w", err)
	}
	_, err = f.rest.Do(ctx, http.MethodPut, appPath(id, "/files"), nil, bytes.NewReader(payload), "application/json", opts...)
	return err
}

func (f *appsFilesServiceImpl) Move(ctx context.Context, id string, body ApplicationFileMoveBody, opts ...rest.RequestOpt) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("vertracloud: encode request body: %w", err)
	}
	_, err = f.rest.Do(ctx, http.MethodPatch, appPath(id, "/files"), nil, bytes.NewReader(payload), "application/json", opts...)
	return err
}

func (f *appsFilesServiceImpl) Delete(ctx context.Context, id string, body ApplicationFileDeleteBody, opts ...rest.RequestOpt) (ApplicationFileDeleteResponse, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return ApplicationFileDeleteResponse{}, fmt.Errorf("vertracloud: encode request body: %w", err)
	}
	data, err := f.rest.Do(ctx, http.MethodDelete, appPath(id, "/files"), nil, bytes.NewReader(payload), "application/json", opts...)
	if err != nil {
		return ApplicationFileDeleteResponse{}, err
	}
	return rest.DecodeJSON[ApplicationFileDeleteResponse](data)
}

func (f *appsFilesServiceImpl) Upload(ctx context.Context, id string, params ApplicationFileUploadParams, opts ...rest.RequestOpt) (ApplicationFileUploadResponse, error) {
	q := url.Values{}
	addQueryBool(q, "restart", params.Restart)
	addQueryParam(q, "path", params.Path)
	if params.ConfirmDetach {
		q.Set("confirm_detach", "true")
	}
	fields := []multipartField{{Name: "file", FileName: params.FileName, Reader: params.File}}
	if params.Message != "" {
		fields = append(fields, multipartField{Name: "message", Value: params.Message})
	}
	body, contentType := newMultipartBody(fields)
	data, err := f.rest.Do(ctx, http.MethodPost, appPath(id, "/files/upload"), q, body, contentType, opts...)
	if err != nil {
		return ApplicationFileUploadResponse{}, err
	}
	return rest.DecodeJSON[ApplicationFileUploadResponse](data)
}

// ---------------------------------------------------------------------------
// Releases
// ---------------------------------------------------------------------------

// AppsReleasesService groups the /v1/apps/:id/releases* routes.
type AppsReleasesService interface {
	// List: GET /v1/apps/:id/releases — scope apps:read. Newest first.
	List(ctx context.Context, id string, params ApplicationReleasesListParams, opts ...rest.RequestOpt) (ApplicationReleasePage, error)
	// Log: GET /v1/apps/:id/releases/:release_id/log — scope apps:read.
	Log(ctx context.Context, id, releaseID string, opts ...rest.RequestOpt) (ApplicationReleaseLog, error)
	// Preview: GET /v1/apps/:id/releases/:release_id/rollback — scope apps:envs.
	// Changes nothing; returns only the names of the environment variables a
	// rollback with RestoreEnvironment would change, never their values. Returns
	// 403 PLAN_DOES_NOT_SUPPORT_ROLLBACK when the plan has no rollback.
	Preview(ctx context.Context, id, releaseID string, opts ...rest.RequestOpt) (ApplicationRollbackPreview, error)
	// Rollback: POST /v1/apps/:id/releases/:release_id/rollback — scope
	// apps:write (plus apps:envs when body.RestoreEnvironment is true).
	// Restores the release's code, leaves data the app created untouched and
	// restarts the app. Returns the new release, with source "rollback".
	// Errors: 403 PLAN_DOES_NOT_SUPPORT_ROLLBACK, 404 RELEASE_NOT_FOUND,
	// 409 RELEASE_ALREADY_ACTIVE, 410 RELEASE_EXPIRED, 409 OPERATION_IN_PROGRESS,
	// 429 RESTORE_COOLDOWN, 429 DEPLOY_RATE_LIMITED.
	Rollback(ctx context.Context, id, releaseID string, body ApplicationRollbackBody, opts ...rest.RequestOpt) (ApplicationRelease, error)
}

type appsReleasesServiceImpl struct{ rest rest.Client }

func (s *appsServiceImpl) Releases() AppsReleasesService {
	return &appsReleasesServiceImpl{rest: s.rest}
}

func (r *appsReleasesServiceImpl) List(ctx context.Context, id string, params ApplicationReleasesListParams, opts ...rest.RequestOpt) (ApplicationReleasePage, error) {
	q := url.Values{}
	if params.Page > 0 {
		q.Set("page", strconv.Itoa(params.Page))
	}
	if params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}
	if params.WorkspaceID != "" {
		opts = append([]rest.RequestOpt{rest.WithWorkspaceID(params.WorkspaceID)}, opts...)
	}
	data, err := r.rest.Do(ctx, http.MethodGet, appPath(id, "/releases"), q, nil, "", opts...)
	if err != nil {
		return ApplicationReleasePage{}, err
	}
	return rest.DecodeJSON[ApplicationReleasePage](data)
}

func (r *appsReleasesServiceImpl) Log(ctx context.Context, id, releaseID string, opts ...rest.RequestOpt) (ApplicationReleaseLog, error) {
	data, err := r.rest.Do(ctx, http.MethodGet, appPath(id, "/releases/"+url.PathEscape(releaseID)+"/log"), nil, nil, "", opts...)
	if err != nil {
		return ApplicationReleaseLog{}, err
	}
	return rest.DecodeJSON[ApplicationReleaseLog](data)
}

func (r *appsReleasesServiceImpl) Preview(ctx context.Context, id, releaseID string, opts ...rest.RequestOpt) (ApplicationRollbackPreview, error) {
	data, err := r.rest.Do(ctx, http.MethodGet, appPath(id, "/releases/"+url.PathEscape(releaseID)+"/rollback"), nil, nil, "", opts...)
	if err != nil {
		return ApplicationRollbackPreview{}, err
	}
	return rest.DecodeJSON[ApplicationRollbackPreview](data)
}

func (r *appsReleasesServiceImpl) Rollback(ctx context.Context, id, releaseID string, body ApplicationRollbackBody, opts ...rest.RequestOpt) (ApplicationRelease, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return ApplicationRelease{}, fmt.Errorf("vertracloud: encode request body: %w", err)
	}
	data, err := r.rest.Do(ctx, http.MethodPost, appPath(id, "/releases/"+url.PathEscape(releaseID)+"/rollback"), nil, bytes.NewReader(payload), "application/json", opts...)
	if err != nil {
		return ApplicationRelease{}, err
	}
	return rest.DecodeJSON[ApplicationRelease](data)
}

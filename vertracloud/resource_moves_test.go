package vertracloud

import (
	"context"
	"testing"

	"github.com/vertracloud/sdk-api-go/internal/vertratest"
)

const moveJSON = `{"id":"mv_1","resource_id":"app_1","resource_type":"app","origin":"user","from_region":"ny","to_region":"sp","status":"running","phase":"copying","progress":{"percent":40,"done_bytes":10,"total_bytes":25,"eta_seconds":12},"created_at":"2026-12-03T10:00:00.000Z","started_at":"2026-12-03T10:00:05.000Z"}`

func TestResourceMoves_AppsListAndGet(t *testing.T) {
	ctx := context.Background()
	fake := vertratest.NewFakeRestClient(t)
	fake.EnqueueJSON(200, `[`+moveJSON+`]`)
	fake.EnqueueJSON(200, moveJSON)
	moves := newAppsService(fake).Moves()

	list, err := moves.List(ctx, "app_1", &ResourceMovesParams{Limit: 3})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if r := fake.Requests[0]; r.Path != "/v1/apps/app_1/moves" || r.Query.Get("limit") != "3" {
		t.Errorf("request = %s %v", r.Path, r.Query)
	}
	m := list[0]
	if len(list) != 1 || m.Status != ResourceMoveStatusRunning || m.Phase != ResourceMovePhaseCopying || m.FromRegion != RegionNewYork || m.ToRegion != RegionSaoPaulo ||
		m.ResourceType != ResourceMoveResourceTypeApp || m.Origin != ResourceMoveOriginUser || m.StartedAt == nil || m.FinishedAt != nil {
		t.Errorf("move = %#v", m)
	}
	if p := m.Progress; p == nil || p.Percent != 40 || p.DoneBytes == nil || *p.DoneBytes != 10 || p.TotalBytes == nil || *p.TotalBytes != 25 || p.ETASeconds == nil || *p.ETASeconds != 12 {
		t.Errorf("progress = %#v", m.Progress)
	}

	got, err := moves.Get(ctx, "app_1", "mv_1")
	if err != nil || got.ID != "mv_1" {
		t.Fatalf("Get = %#v, %v", got, err)
	}
	if fake.Requests[1].Path != "/v1/apps/app_1/moves/mv_1" || len(fake.Requests[1].Query) != 0 {
		t.Errorf("request = %s %v", fake.Requests[1].Path, fake.Requests[1].Query)
	}
}

func TestResourceMoves_DatabasesNoParamsAndResult(t *testing.T) {
	ctx := context.Background()
	fake := vertratest.NewFakeRestClient(t)
	fake.EnqueueJSON(200, `[]`)
	fake.EnqueueJSON(200, `{"id":"mv_2","resource_id":"db_1","resource_type":"database","origin":"platform","from_region":"sp","to_region":"sp","status":"ready","phase":"cleaning","reason":"MOVE_FAILED","created_at":"2026-12-03T10:00:00.000Z","finished_at":"2026-12-03T10:05:00.000Z","downtime_seconds":42.5,"result":{"host":"h.example","port":5433,"client_variables_with_old_host":[{"app_id":"app_9","key":"DB_URL"}],"apps_to_restart":["app_9"]}}`)
	moves := newDatabasesService(fake).Moves()

	list, err := moves.List(ctx, "db_1", nil)
	if err != nil || len(list) != 0 {
		t.Fatalf("List = %#v, %v", list, err)
	}
	if r := fake.Requests[0]; r.Path != "/v1/databases/db_1/moves" || len(r.Query) != 0 {
		t.Errorf("request = %s %v", r.Path, r.Query)
	}

	m, err := moves.Get(ctx, "db_1", "mv_2")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !m.Status.Done() || ResourceMoveStatusRunning.Done() || m.Reason != ErrCodeMoveFailed || m.DowntimeSeconds == nil || *m.DowntimeSeconds != 42.5 || m.Origin != ResourceMoveOriginPlatform {
		t.Errorf("move = %#v", m)
	}
	r := m.Result
	if r == nil || r.Host != "h.example" || r.Port != 5433 || len(r.ClientVariablesWithOldHost) != 1 || r.ClientVariablesWithOldHost[0].Key != "DB_URL" || len(r.AppsToRestart) != 1 {
		t.Errorf("result = %#v", r)
	}
}

func TestStatus_MoveJobID(t *testing.T) {
	ctx := context.Background()
	fake := vertratest.NewFakeRestClient(t)
	fake.EnqueueJSON(200, `{"id":"app_1","move_job_id":"mv_1"}`)
	app, err := newAppsService(fake).Status(ctx, "app_1")
	if err != nil || app.MoveJobID == nil || *app.MoveJobID != "mv_1" {
		t.Fatalf("app status = %#v, err = %v", app, err)
	}
	fake.EnqueueJSON(200, `[{"id":"app_1","move_job_id":"mv_1"},{"id":"app_2","move_job_id":null}]`)
	apps, err := newAppsService(fake).StatusAll(ctx)
	if err != nil || apps[0].MoveJobID == nil || apps[1].MoveJobID != nil {
		t.Fatalf("apps = %#v, err = %v", apps, err)
	}
	fake.EnqueueJSON(200, `{"id":"db_1","move_job_id":"mv_3"}`)
	db, err := newDatabasesService(fake).Status(ctx, "db_1")
	if err != nil || db.MoveJobID == nil || *db.MoveJobID != "mv_3" {
		t.Fatalf("db status = %#v, err = %v", db, err)
	}
	fake.EnqueueJSON(200, `[{"id":"db_1","move_job_id":null}]`)
	dbs, err := newDatabasesService(fake).StatusAll(ctx)
	if err != nil || dbs[0].MoveJobID != nil {
		t.Fatalf("dbs = %#v, err = %v", dbs, err)
	}
}

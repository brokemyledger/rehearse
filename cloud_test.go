package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"
	"unicode/utf8"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

type step struct {
	method, path, body string
	status             int
}

func fake(t *testing.T, steps ...step) *cloud {
	t.Helper()
	t.Cleanup(func() {
		if len(steps) > 0 {
			t.Errorf("missed %d API calls", len(steps))
		}
	})
	return &cloud{key: "placeholder", universe: 11, place: 22, revision: 7, client: &http.Client{Transport: transport(func(req *http.Request) (*http.Response, error) {
		if len(steps) == 0 {
			t.Fatalf("unexpected request %s", req.URL)
		}
		s := steps[0]
		steps = steps[1:]
		if req.Method != s.method || req.URL.RequestURI() != "/"+s.path || req.Header.Get("x-api-key") != "placeholder" {
			t.Fatalf("unexpected %s %s", req.Method, req.URL.Path)
		}
		b, _ := io.ReadAll(req.Body)
		if s.method == "PATCH" && !strings.Contains(string(b), `"published":false`) {
			t.Fatal("missing save-only flag")
		}
		if s.method == "POST" && !strings.Contains(string(b), "TEAM_TEST") && !strings.Contains(string(b), "game.PlaceVersion==7") {
			t.Fatal("missing version guard")
		}
		return &http.Response{StatusCode: s.status, Body: io.NopCloser(strings.NewReader(s.body))}, nil
	})}}
}

const base = "universes/11/places/22"
const pinned = base + "/versions/7"
const engine = "cloud/v2/" + pinned + "/luau-execution-session-tasks"
const task = pinned + "/luau-execution-sessions/x/tasks/y"
const startRoute = "game-runtime/v1/" + pinned + "/game-servers"
const job = "game-runtime/v1/" + base + "/game-servers/job"
const patch = "assets/v1/assets/22"

func TestSaveAndExecute(t *testing.T) {
	r := fake(t, step{"PATCH", patch, "", 429}, step{"PATCH", patch, `{"path":"operations/q"}`, 200}, step{"GET", "assets/v1/operations/q", `{"done":true,"response":{"assetId":"22","revisionId":"7","isPublished":false}}`, 200}, step{"POST", engine, `{"path":"` + task + `","state":"QUEUED"}`, 200}, step{"GET", "cloud/v2/" + task, `{"state":"COMPLETE","output":{"results":[true]}}`, 200})
	r.revision = 0
	if e := r.save(t.Context(), []byte("test")); e != nil {
		t.Fatal(e)
	}
	if e := r.test(t.Context(), "return true", 90, false, new(string)); e != nil {
		t.Fatal(e)
	}
}
func TestRejectUnverifiedSave(t *testing.T) {
	for _, response := range []string{`{"assetId":22,"revisionId":"99999999999999999999999","isPublished":false}`, `{"assetId":22,"revisionId":7,"isPublished":true}`, `{"assetId":22,"revisionId":7}`, `{"assetId":99,"revisionId":7,"isPublished":false}`, `{"assetId":22,"revisionId":0,"isPublished":false}`} {
		r := fake(t, step{"PATCH", patch, `{"done":true,"response":` + response + `}`, 200})
		if r.save(t.Context(), nil) == nil {
			t.Fatal(response)
		}
	}
}
func TestRejectFalseSuccess(t *testing.T) {
	for _, value := range []string{"", "1", "false", `"true"`, "null", "{}"} {
		r := fake(t, step{"POST", engine, `{"path":"` + task + `","state":"COMPLETE","output":{"results":[` + value + `]}}`, 200}, step{"GET", "cloud/v2/" + task + "/logs", "{}", 200})
		if r.test(t.Context(), "", 90, false, new(string)) == nil {
			t.Fatal(value)
		}
	}
	r := fake(t, step{"POST", engine, `{"path":"` + strings.Replace(task, "/7/", "/8/", 1) + `","state":"COMPLETE","output":{"results":[true]}}`, 200})
	if r.test(t.Context(), "", 90, false, new(string)) == nil {
		t.Fatal("wrong revision")
	}
}
func TestServerRegistration(t *testing.T) {
	r := fake(t, step{"POST", startRoute, `{"status":"PENDING","path":"game-servers/job"}`, 200}, step{"GET", job, "", 404}, step{"GET", job, `{"serverType":"TEAM_TEST","placeVersion":7,"status":"READY"}`, 200}, step{"POST", job + "/tasks", `{"path":"tasks/t","state":"COMPLETE","output":{"results":["true"]}}`, 200}, step{"DELETE", job, "", 204})
	if e := r.start(t.Context()); e != nil {
		t.Fatal(e)
	}
	if e := r.test(t.Context(), "", 90, false, new(string)); e != nil {
		t.Fatal(e)
	}
	if e := r.stop(t.Context()); e != nil {
		t.Fatal(e)
	}
}
func TestPendingServerCanBeStopped(t *testing.T) {
	r := fake(t, step{"POST", startRoute, `{"status":"STARTING","path":"game-servers/job"}`, 200}, step{"DELETE", job, "", 204})
	r.interval = time.Minute
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if r.start(ctx) == nil {
		t.Fatal("expected timeout")
	}
	if e := r.stop(t.Context()); e != nil {
		t.Fatal(e)
	}
}

func TestInterruptedCreateRetainsJob(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	r := fake(t, step{"POST", startRoute, `{"status":"STARTING","path":"game-servers/job"}`, 200}, step{"DELETE", job, "", 204})
	original := r.client.Transport
	r.client.Transport = transport(func(req *http.Request) (*http.Response, error) {
		if req.Method == "POST" {
			cancel()
			if req.Context().Err() != nil {
				t.Fatal("lost create response on interrupt")
			}
		}
		return original.RoundTrip(req)
	})
	if r.start(ctx) != context.Canceled || r.server != job {
		t.Fatal("missing pending job")
	}
	if err := r.stop(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func TestLostServerResponseWarns(t *testing.T) {
	r := fake(t, step{"POST", startRoute, "{}", 200})
	if err := r.start(t.Context()); err == nil || !strings.Contains(err.Error(), "idle shutdown") {
		t.Fatal(err)
	}
}

func TestSlowServerCreationUsesConfiguredDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
		defer cancel()
		r := fake(t, step{"POST", startRoute, `{"status":"READY","serverType":"TEAM_TEST","placeVersion":7,"path":"game-servers/job"}`, 200})
		original := r.client.Transport
		r.client.Transport = transport(func(req *http.Request) (*http.Response, error) {
			if err := wait(req.Context(), 45*time.Second); err != nil {
				return nil, err
			}
			return original.RoundTrip(req)
		})
		if err := r.start(ctx); err != nil {
			t.Fatal(err)
		}
	})
}

func TestGuardPreservesSourceLines(t *testing.T) {
	r := fake(t)
	src := "--!strict\r\n-- comment\n\nprint(1)\nassert(false)"
	got := r.script("\ufeff" + src)
	if !strings.HasPrefix(got, "--!strict\r\n-- comment\n\nassert(game.") || !strings.HasSuffix(got, "; print(1)\nassert(false)") || strings.Count(got, "\n") != strings.Count(src, "\n") {
		t.Fatal(got)
	}
	if strings.HasPrefix(r.script("--[[ comment ]] return true"), "--") {
		t.Fatal("code before guard")
	}
}

func TestFailureLogs(t *testing.T) {
	r := fake(t, step{"POST", engine, `{"path":"` + task + `","state":"FAILED","error":{"message":"line 2: placeholder"}}`, 200},
		step{"GET", "cloud/v2/" + task + "/logs", `{"luauExecutionSessionTaskLogs":[{"messages":["hello","placeholder"]}],"nextPageToken":"b"}`, 200},
		step{"GET", "cloud/v2/" + task + "/logs?pageToken=b", `{"luauExecutionSessionTaskLogs":[{"messages":["world"]}]}`, 200})
	var log string
	err := r.test(t.Context(), "", 90, false, &log)
	if err == nil || err.Error() != "test failed: line 2: [redacted]" || log != "hello\n[redacted]\nworld" {
		t.Fatal(err, log)
	}
}
func TestServerVerboseLogs(t *testing.T) {
	for _, tc := range []struct {
		status int
		want   string
	}{{200, "hello"}, {403, "[remote logs unavailable]"}} {
		r := fake(t, step{"POST", job + "/tasks", `{"path":"tasks/t","state":"COMPLETE","output":{"results":["true"]}}`, 200}, step{"GET", job + "/tasks/t/logs", `{"gameServerLogs":[{"message":"hello"}]}`, tc.status})
		r.server = job
		var log string
		if err := r.test(t.Context(), "", 90, true, &log); err != nil || log != tc.want {
			t.Fatal(err, log)
		}
	}
}

func TestGuardBeforeCodeAfterBareCR(t *testing.T) {
	r := fake(t)
	for _, source := range []string{"--!strict\rprint(1)\nreturn true", "-- comment\rreturn true\n", "-- comment\r\rprint(1)\r\n"} {
		if !strings.HasPrefix(r.script(source), "assert(game.") {
			t.Fatal("skipped code after CR")
		}
	}
}

func TestLogBudgetAfterTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := fake(t, step{"POST", engine, `{"path":"` + task + `","state":"RUNNING"}`, 200},
			step{"GET", "cloud/v2/" + task + "/logs", `{"luauExecutionSessionTaskLogs":[{"messages":["before timeout"]}]}`, 200})
		r.interval = time.Second
		var log string
		if err := r.test(t.Context(), "", 1, false, &log); err != context.DeadlineExceeded || log != "before timeout" {
			t.Fatal(err, log)
		}
	})
}
func TestTruncatedRemoteLogs(t *testing.T) {
	r := fake(t, step{"GET", job + "/logs", `{"gameServerLogs":[{"message":"` + strings.Repeat("⚡", 25000) + `"}]}`, 200})
	got := r.logs(t.Context(), job)
	if len(got) > 65536 || !strings.HasSuffix(got, "\n[remote logs truncated]") || !utf8.ValidString(got) {
		t.Fatal(len(got))
	}
}
func TestTaskErrorDetails(t *testing.T) {
	for _, raw := range []string{`"TIMEOUT"`, `{"code":"TIMEOUT"}`} {
		err := (&cloud{}).outcome(reply{State: "FAILED", Error: []byte(raw)})
		if err == nil || err.Error() != "test failed: TIMEOUT" {
			t.Fatal(err)
		}
	}
}

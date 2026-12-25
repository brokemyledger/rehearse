package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type cloud struct {
	key, runID                string
	universe, place, revision int64
	server                    string
	client                    *http.Client
	interval                  time.Duration
}

func (r *cloud) base() string   { return fmt.Sprintf("universes/%d/places/%d", r.universe, r.place) }
func (r *cloud) pinned() string { return fmt.Sprintf("%s/versions/%d", r.base(), r.revision) }
func wait(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(d):
		return nil
	}
}

type reply struct {
	LuauExecutionSessionTaskLogs    []struct{ Messages []string }
	GameServerLogs                  []struct{ Message string }
	NextPageToken                   string
	Path, Status, State, ServerType string
	PlaceVersion                    json.Number
	Done                            bool
	Error                           json.RawMessage
	Response                        struct {
		AssetID, RevisionID json.Number
		IsPublished         *bool
	}
	Output struct{ Results []any }
}

func (r *cloud) request(ctx context.Context, method, route string, data any) (reply, error) {
	var empty reply
	var body []byte
	typ := "application/json"
	switch v := data.(type) {
	case upload:
		body = v.body
		typ = v.typ
	case nil:
	default:
		body, _ = json.Marshal(v)
	}
	started := time.Now()
	for n := 0; ; n++ {
		if err := ctx.Err(); err != nil {
			return empty, err
		}
		// Once a create is sent, allow a short grace period to recover the job
		// ID even if SIGINT arrives. Retries and readiness still use the caller.
		attempt := ctx
		if method == "POST" && strings.HasSuffix(route, "/game-servers") {
			detached, cancel := context.WithCancel(context.WithoutCancel(ctx))
			defer cancel()
			stop := context.AfterFunc(ctx, func() { time.AfterFunc(5*time.Second, cancel) })
			defer stop()
			attempt = detached
		}
		req, e := http.NewRequestWithContext(attempt, method, "https://apis.roblox.com/"+route, bytes.NewReader(body))
		if e != nil {
			return empty, e
		}
		req.Header.Set("x-api-key", r.key)
		req.Header.Set("Content-Type", typ)
		res, e := r.client.Do(req)
		if e != nil {
			return empty, fmt.Errorf("%s %s: %w", method, route, e)
		}
		b, e := io.ReadAll(io.LimitReader(res.Body, 8<<20))
		res.Body.Close()
		if e != nil {
			return empty, e
		}
		registration := res.StatusCode == 404 && (method == "GET" || method == "DELETE") && strings.Contains(route, "/game-servers/") && !strings.Contains(route, "/tasks") && time.Since(started) < time.Minute
		if (res.StatusCode == 429 && n < 4) || (registration && n < 6) {
			d := time.Duration(1<<n) * r.interval
			if sec, e := strconv.Atoi(res.Header.Get("Retry-After")); e == nil && sec > 0 && sec < 86400 {
				d = time.Duration(sec) * time.Second
			}
			if e := wait(ctx, d); e != nil {
				return empty, e
			}
			continue
		}
		if bytes.Contains(b, []byte("PlaceOngoingTeamCreateSession")) && (res.StatusCode >= 400 || routeHasUpload(route)) {
			return empty, errors.New("close the testing place in Studio and wait for Team Create to stop")
		}
		if res.StatusCode < 200 || res.StatusCode >= 300 {
			return empty, fmt.Errorf("HTTP %d on %s %s", res.StatusCode, method, route)
		}
		if method == "DELETE" {
			return empty, nil
		}
		var out reply
		if e = json.Unmarshal(b, &out); e != nil {
			return empty, fmt.Errorf("invalid Roblox response on %s: %w", route, e)
		}
		return out, nil
	}
}
func routeHasUpload(route string) bool { return strings.HasPrefix(route, "assets/") }

type upload struct {
	body []byte
	typ  string
}

var safeID = regexp.MustCompile("^[a-zA-Z0-9_-]+$")

func id(path, kind string) (string, error) {
	p := strings.Split(path, "/")
	n := len(p)
	if n < 2 || p[n-2] != kind || !safeID.MatchString(p[n-1]) {
		return "", fmt.Errorf("unexpected %s path", kind)
	}
	return p[n-1], nil
}
func (r *cloud) save(ctx context.Context, data []byte) error {
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	meta := fmt.Sprintf(`{"assetId":%d,"assetType":"Place","published":false}`, r.place)
	if e := w.WriteField("request", meta); e != nil {
		return e
	}
	f, e := w.CreateFormFile("fileContent", "test.rbxl")
	if e != nil {
		return e
	}
	if _, e = f.Write(data); e != nil {
		return e
	}
	if e = w.Close(); e != nil {
		return e
	}
	op, e := r.request(ctx, "PATCH", fmt.Sprintf("assets/v1/assets/%d", r.place), upload{b.Bytes(), w.FormDataContentType()})
	if e != nil {
		return e
	}
	if !op.Done {
		token, e := id(op.Path, "operations")
		if e != nil {
			return e
		}
		for !op.Done {
			if e = wait(ctx, r.interval); e != nil {
				return e
			}
			op, e = r.request(ctx, "GET", "assets/v1/operations/"+token, nil)
			if e != nil {
				return e
			}
		}
	}
	v := op.Response
	place, placeErr := v.AssetID.Int64()
	revision, revisionErr := v.RevisionID.Int64()
	if len(op.Error) > 0 && string(op.Error) != "null" || placeErr != nil || revisionErr != nil || place != r.place || revision <= 0 || v.IsPublished == nil || *v.IsPublished {
		return errors.New("Roblox did not confirm an unpublished revision for this place")
	}
	r.revision = revision
	return nil
}
func (r *cloud) start(ctx context.Context) error {
	if e := ctx.Err(); e != nil {
		return e
	}
	res, e := r.request(ctx, "POST", "game-runtime/v1/"+r.pinned()+"/game-servers", map[string]string{"serverType": "TEAM_TEST"})
	if e != nil {
		return fmt.Errorf("could not confirm Team Test creation; a server may remain until idle shutdown: %w", e)
	}
	job, e := id(res.Path, "game-servers")
	if e != nil {
		return fmt.Errorf("could not confirm Team Test creation; a server may remain until idle shutdown: %w", e)
	}
	// Record the job before polling so the caller can stop a pending server.
	r.server = "game-runtime/v1/" + r.base() + "/game-servers/" + job
	if e := ctx.Err(); e != nil {
		return e
	}
	for res.Status == "PENDING" || res.Status == "STARTING" {
		if e = wait(ctx, 2*r.interval); e != nil {
			return e
		}
		res, e = r.request(ctx, "GET", r.server, nil)
		if e != nil {
			return e
		}
	}
	v, parseErr := res.PlaceVersion.Int64()
	if parseErr != nil || res.Status != "READY" || res.ServerType != "TEAM_TEST" || v != r.revision {
		return errors.New("unexpected Team Test server status, type or revision")
	}
	return nil
}
func (r *cloud) stop(ctx context.Context) error {
	_, e := r.request(ctx, "DELETE", r.server, nil)
	return e
}

var testFailure = errors.New("test failed")

// Keep Luau directives at the top and put the guard on the first code
// line. Never skip a block comment, which can end before code on that line.
func (r *cloud) script(source string) string {
	source = strings.TrimPrefix(source, "\ufeff")
	rest := source
	for len(rest) > 0 {
		line, tail, found := strings.Cut(rest, "\n")
		// Luau also ends a line comment at a lone CR. Never skip code after it.
		if strings.ContainsRune(strings.TrimSuffix(line, "\r"), '\r') {
			break
		}
		trimmed := strings.TrimSpace(line)
		if !found || (trimmed != "" && (!strings.HasPrefix(trimmed, "--") || strings.HasPrefix(trimmed, "--["))) {
			break
		}
		rest = tail
	}
	guard := fmt.Sprintf("assert(game.GameId==%d and game.PlaceId==%d and game.PlaceVersion==%d,'Unexpected place version'); local REHEARSE_RUN_ID=%q; ", r.universe, r.place, r.revision, r.runID)
	return source[:len(source)-len(rest)] + guard + rest
}

func (r *cloud) redact(s string) string {
	if r.key == "" {
		return s
	}
	return strings.ReplaceAll(s, r.key, "[redacted]")
}

func logNotice(out *capped, notice string) string {
	data := out.buf.Bytes()
	data = data[:min(len(data), 65536-len(notice)-1)]
	text := strings.TrimRight(strings.ToValidUTF8(string(data), ""), "\r\n")
	if text == "" {
		return notice
	}
	return text + "\n" + notice
}

func (r *cloud) logs(ctx context.Context, poll string) string {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	var out capped
	route := poll + "/logs"
	for range 5 {
		page, err := r.request(ctx, "GET", route, nil)
		if err != nil {
			return logNotice(&out, "[remote logs unavailable]")
		}
		for _, chunk := range page.LuauExecutionSessionTaskLogs {
			for _, msg := range chunk.Messages {
				fmt.Fprintln(&out, r.redact(msg))
			}
		}
		for _, line := range page.GameServerLogs {
			fmt.Fprintln(&out, r.redact(line.Message))
		}
		if out.truncated {
			break
		}
		if page.NextPageToken == "" {
			return strings.TrimRight(out.buf.String(), "\r\n")
		}
		if out.buf.Len() >= 65536 {
			break
		}
		route = poll + "/logs?pageToken=" + url.QueryEscape(page.NextPageToken)
	}
	return logNotice(&out, "[remote logs truncated]")
}

func (r *cloud) test(parent context.Context, source string, seconds int, verbose bool, log *string) (err error) {
	ctx, cancel := deadline(parent, seconds)
	defer cancel()
	data := map[string]any{"script": r.script(source)}
	route := "cloud/v2/" + r.pinned() + "/luau-execution-session-tasks"
	if r.server != "" {
		route = r.server + "/tasks"
		data["timeoutSeconds"] = seconds
	} else {
		data["timeout"] = fmt.Sprintf("%ds", seconds)
	}
	task, e := r.request(ctx, "POST", route, data)
	if e != nil {
		return e
	}
	token, e := id(task.Path, "tasks")
	if e != nil {
		return e
	}
	poll := route + "/" + token
	if r.server == "" {
		prefix := r.pinned() + "/luau-execution-sessions/"
		session, ok := strings.CutPrefix(task.Path, prefix)
		if !ok || !safeID.MatchString(strings.TrimSuffix(session, "/tasks/"+token)) {
			return errors.New("unexpected engine task revision or path")
		}
		poll = "cloud/v2/" + task.Path
	}
	// A timed-out poll can still have useful partial logs. Keep the log
	// budget independent of the task deadline while respecting interruption.
	defer func() {
		if parent.Err() == nil && (verbose || err != nil) {
			*log = r.logs(parent, poll)
		}
	}()
	for task.State == "PENDING" || task.State == "QUEUED" || task.State == "PROCESSING" || task.State == "RUNNING" {
		if e = wait(ctx, 2*r.interval); e != nil {
			return e
		}
		task, e = r.request(ctx, "GET", poll, nil)
		if e != nil {
			return e
		}
	}
	return r.outcome(task)
}
func (r *cloud) outcome(task reply) error {
	if task.State != "COMPLETE" {
		var detail struct{ Message, Code string }
		if json.Unmarshal(task.Error, &detail) != nil {
			_ = json.Unmarshal(task.Error, &detail.Message)
		}
		if detail.Message == "" {
			detail.Message = detail.Code
		}
		if detail.Message == "" {
			detail.Message = "Roblox task " + task.State
		}
		return fmt.Errorf("%w: %.1200s", testFailure, r.redact(detail.Message))
	}
	results := task.Output.Results
	if len(results) == 0 || !(results[0] == true || r.server != "" && results[0] == "true") {
		return fmt.Errorf("%w: expected explicit return true", testFailure)
	}
	return nil
}

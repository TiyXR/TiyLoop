package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

const upstreamResponseLimit = 4 << 20

type LoopForge struct {
	origin  string
	http    *http.Client
	timeout time.Duration
}

// NewLoopForge accepts the configured internal origin of the native API.
func NewLoopForge(origin string) (*LoopForge, error) {
	base, err := url.Parse(origin)
	if err != nil || (base.Scheme != "https" && base.Scheme != "http") ||
		base.Hostname() == "" || base.User != nil || base.ForceQuery || base.RawQuery != "" ||
		base.Fragment != "" || base.RawPath != "" || (base.Path != "" && base.Path != "/") {
		return nil, errors.New("catalog: expected an HTTP(S) LoopForge origin")
	}

	return &LoopForge{
		origin:  strings.TrimSuffix(base.String(), "/"),
		timeout: 5 * time.Second,
		http: &http.Client{
			Transport:     &http.Transport{IdleConnTimeout: 90 * time.Second},
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

type nativeProject struct {
	reference
	OwnerID    int64   `json:"ownerId"`
	ArchivedAt *string `json:"archivedAt"`
	Members    []struct {
		UserID int64  `json:"userId"`
		Role   string `json:"role"`
	} `json:"members"`
}

func (p nativeProject) hasWritableMember(userID int64) bool {
	if p.OwnerID == userID {
		return true
	}
	for _, member := range p.Members {
		if member.UserID == userID && !strings.EqualFold(strings.TrimSpace(member.Role), "viewer") {
			return true
		}
	}
	return false
}

type nativeRepository struct {
	reference
	ProjectID string `json:"projectId"`
}

type nativeRunner struct {
	reference
	OwnerID         int64           `json:"ownerUserId"`
	OS              string          `json:"os"`
	Status          string          `json:"status"`
	CanUseInProject bool            `json:"canUseInProject"`
	Runtimes        []nativeRuntime `json:"runtimes"`
}

type nativeRuntime struct {
	Provider     string   `json:"provider"`
	Status       string   `json:"status"`
	AuthMode     string   `json:"authMode"`
	Capabilities []string `json:"capabilities"`
}

func (r nativeRunner) machine(readiness *readinessRecord) machine {
	checks := machineChecks{shared: knownCheck(r.CanUseInProject)}
	switch r.Status {
	case "online":
		checks.online = checkReady
	case "offline":
		checks.online = checkUnavailable
	}

	if r.OS == "windows" && readiness.matchesBinding(r.OwnerID, r.ID, time.Now()) {
		checks.desktop = r.runtimeCheck("windows-desktop", "", "")
		checks.account = r.runtimeCheck("codex", "local", "non_interactive")
		if r.runtimeCheck("terminal", "", "windows-direct-v1") == checkReady {
			checks.workspace = readiness.workspaceCheck()
			checks.space = readiness.spaceCheck()
		}
	}
	return checks.project(r.reference)
}

func (r nativeRunner) runtimeCheck(provider, authMode, capability string) readinessCheck {
	var unavailable, incomplete bool
	for _, runtime := range r.Runtimes {
		if runtime.Provider != provider || (authMode != "" && runtime.AuthMode != authMode) {
			continue
		}
		switch {
		case runtime.Status == "online" && (capability == "" || slices.Contains(runtime.Capabilities, capability)):
			return checkReady
		case runtime.Status == "offline" || runtime.Status == "disabled":
			unavailable = true
		default:
			incomplete = true
		}
	}
	if unavailable && !incomplete {
		return checkUnavailable
	}
	return checkUnknown
}

func (l *LoopForge) developmentFacts(ctx context.Context, caller Caller, scope ProductScope) (developmentFacts, error) {
	project, err := l.project(ctx, caller, scope.ProjectID)
	if err != nil {
		return developmentFacts{}, err
	}
	return l.developmentFactsForProject(ctx, caller, scope, project, nil)
}

func (l *LoopForge) developmentFactsForProject(ctx context.Context, caller Caller, scope ProductScope, project nativeProject, loadReadiness func() *readinessRecord) (developmentFacts, error) {
	if scope.RepositoryID == "" {
		return developmentFacts{}, errRepositoryUnconfigured
	}

	repository, err := l.boundRepository(ctx, caller, project.ID, scope.RepositoryID)
	if errors.Is(err, ErrProductNotFound) {
		// A native 403 at this step concerns the bound repository. The product
		// and its development project have already passed their read checks.
		return developmentFacts{}, errInvalidBinding
	}
	if err != nil {
		return developmentFacts{}, err
	}

	facts := developmentFacts{
		project:    project.reference,
		repository: repository.reference,
		writable:   project.hasWritableMember(caller.UserID),
	}
	if facts.writable && len(scope.LocalRunnerIDs) > 0 {
		runners, err := l.runners(ctx, caller, project.ID)
		if err != nil {
			return developmentFacts{}, err
		}
		// A withdrawal during the native query must affect this response.
		var readiness *readinessRecord
		if loadReadiness != nil {
			readiness = loadReadiness()
		}
		for _, runner := range runners {
			projected := runner.machine(readiness)
			if projected.State == "selectable" {
				projected.capacity = readiness.currentCapacity()
			}
			facts.machines = append(facts.machines, ownedMachine{machine: projected, ownerID: runner.OwnerID})
		}
	}
	return facts, nil
}

func (l *LoopForge) project(ctx context.Context, caller Caller, id string) (nativeProject, error) {
	var project nativeProject
	if !validNativeID(id) {
		return project, errInvalidBinding
	}
	err := l.read(ctx, caller, "/api/projects/"+url.PathEscape(id), &project)
	if err != nil {
		return project, err
	}
	if project.ID != id || strings.TrimSpace(project.Name) == "" {
		return project, errors.New("catalog: invalid project response")
	}
	if project.ArchivedAt != nil {
		return project, errInvalidBinding
	}
	return project, nil
}

func (l *LoopForge) boundRepository(ctx context.Context, caller Caller, projectID, repositoryID string) (nativeRepository, error) {
	repository, err := l.repository(ctx, caller, repositoryID)
	if err == nil && repository.ProjectID != projectID {
		err = errInvalidBinding
	}
	return repository, err
}

func (l *LoopForge) repository(ctx context.Context, caller Caller, id string) (nativeRepository, error) {
	var repository nativeRepository
	if !validNativeID(id) {
		return repository, errInvalidBinding
	}
	err := l.read(ctx, caller, "/api/repositories/"+url.PathEscape(id), &repository)
	if err == nil && (repository.ID != id || strings.TrimSpace(repository.Name) == "" || repository.ProjectID == "") {
		err = errors.New("catalog: invalid repository response")
	}
	return repository, err
}

func (l *LoopForge) runners(ctx context.Context, caller Caller, projectID string) ([]nativeRunner, error) {
	query := url.Values{"projectId": {projectID}}
	return l.runnerList(ctx, caller, "/api/runners?"+query.Encode(), false)
}

func (l *LoopForge) runnerList(ctx context.Context, caller Caller, path string, complete bool) ([]nativeRunner, error) {
	var runners []nativeRunner
	err := l.readJSON(ctx, caller, path, &runners, complete)
	if errors.Is(err, errInvalidBinding) {
		return nil, errors.New("catalog: runner list unavailable")
	}
	if err != nil {
		return nil, err
	}
	if runners == nil {
		return nil, errors.New("catalog: invalid runner list")
	}
	seen := make(map[string]bool, len(runners))
	for _, runner := range runners {
		if runner.ID == "" || strings.TrimSpace(runner.Name) == "" || seen[runner.ID] {
			return nil, errors.New("catalog: invalid runner record")
		}
		seen[runner.ID] = true
	}
	return runners, nil
}

func validNativeID(id string) bool {
	return id != "" && id != "." && id != ".." && !strings.ContainsAny(id, "/\\")
}

func (c Caller) sessionCookie() *http.Cookie {
	return &http.Cookie{Name: authCookieName, Value: c.LoopForgeSession}
}

func (l *LoopForge) read(ctx context.Context, caller Caller, path string, out any) error {
	return l.readJSON(ctx, caller, path, out, false)
}

func (l *LoopForge) readJSON(ctx context.Context, caller Caller, path string, out any, completeList bool) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, l.origin+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.AddCookie(caller.sessionCookie())
	resp, err := l.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
		// The two native list routes used by the store promise complete arrays.
		if completeList && (resp.Header.Get("Content-Range") != "" || resp.Header.Get("Link") != "" ||
			resp.Header.Get("X-Next-Page") != "") {
			return errors.New("catalog: incomplete upstream list")
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, upstreamResponseLimit+1))
		if err != nil {
			return err
		}
		if len(body) > upstreamResponseLimit {
			return errors.New("catalog: upstream response exceeds limit")
		}
		return json.Unmarshal(body, out)
	case http.StatusUnauthorized:
		return ErrAuthenticationRequired
	case http.StatusForbidden:
		return ErrProductNotFound
	case http.StatusNotFound:
		return errInvalidBinding
	default:
		return errors.New("catalog: upstream read failed")
	}
}

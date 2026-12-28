package catalog

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"
)

func TestDemoDevelopmentContextSelectsOnlyOwnedReadyMachines(t *testing.T) {
	ready := DemoMachine{
		ID: "default", Name: "示例默认机", OwnerID: 11,
		ProjectGranted: true, Online: true, DesktopReady: true, AccountReady: true,
		WorkspaceReady: true, SingleDiskReady: true,
	}
	alternate := ready
	alternate.ID, alternate.Name = "alternate", "示例备选机"
	offline := ready
	offline.ID, offline.Name, offline.Online = "offline", "示例离线机", false
	busyDisk := ready
	busyDisk.ID, busyDisk.Name, busyDisk.SingleDiskReady = "low-space", "示例空间不足", false
	other := ready
	other.ID, other.Name, other.OwnerID = "other", "第二人示例机", 22
	fixture := DemoFixture{
		ProductID: "demo", ProjectID: "development", ProjectName: "示例研发",
		RepositoryID: "repository", RepositoryName: "示例仓库",
		WritableUserIDs: []int64{11, 22},
		Machines:        []DemoMachine{ready, alternate, offline, busyDisk, other},
	}

	lookup := func(ctx context.Context, userID int64, productID string) (ProductScope, error) {
		scope, err := projectScope(ctx, userID, productID)
		if userID == 11 {
			scope.LocalRunnerIDs = []string{"default", "offline", "alternate", "low-space", "other"}
			scope.DefaultMachineID = "default"
		}
		if userID == 22 {
			scope.LocalRunnerIDs = []string{"other", "default"}
			scope.DefaultMachineID = "other"
		}
		return scope, err
	}

	actor := int64(11)
	handler, err := NewDemoHandler(func(*http.Request) (Caller, error) { return Caller{UserID: actor}, nil }, lookup, fixture)
	if err != nil {
		t.Fatal(err)
	}

	first := demoContext(t, handler, contextPath+"?deliveryProjectId=site-a&source=live")
	second := demoContext(t, handler, contextPath+"?deliveryProjectId=site-b")
	if first.Source != "demo" || !first.CanDevelop ||
		first.DevelopmentProject != (reference{ID: "development", Name: "示例研发"}) ||
		first.Repository != (reference{ID: "repository", Name: "示例仓库"}) ||
		second.DevelopmentProject != first.DevelopmentProject || second.Repository != first.Repository {
		t.Fatalf("inconsistent demo development scope: %+v, %+v", first, second)
	}
	want := []machine{
		{reference: reference{ID: "alternate", Name: "示例备选机"}, State: "selectable"},
		{reference: reference{ID: "default", Name: "示例默认机"}, State: "selectable"},
		{reference: reference{ID: "low-space", Name: "示例空间不足"}, State: "blocked", Reason: "insufficient_space"},
		{reference: reference{ID: "offline", Name: "示例离线机"}, State: "blocked", Reason: "offline"},
	}
	if first.DefaultMachineID == nil || *first.DefaultMachineID != "default" ||
		!slices.Equal(first.Machines, want) || !slices.Equal(second.Machines, want) {
		t.Fatalf("unexpected demo machine choices: %+v", first)
	}
	actor = 22
	another := demoContext(t, handler, contextPath)
	if another.Source != "demo" || !another.CanDevelop || another.DefaultMachineID == nil ||
		*another.DefaultMachineID != "other" || len(another.Machines) != 1 ||
		another.Machines[0].ID != "other" || another.Machines[0].State != "selectable" {
		t.Fatalf("unexpected second developer choices: %+v", another)
	}

	actor = 33
	viewer := demoContext(t, handler, contextPath)
	if viewer.CanDevelop || viewer.DefaultMachineID != nil || len(viewer.Machines) != 0 {
		t.Fatalf("viewer got demo machine choices: %+v", viewer)
	}
	actor = 11
	expectCode(t, handler, "/api/catalog/v1/products/another/development-context", 404, "product_not_found")
	actor = 0
	expectCode(t, handler, contextPath, 401, "authentication_required")
}

func demoContext(t *testing.T, handler http.Handler, path string) developmentContext {
	t.Helper()
	response := perform(t, handler, path, 200)
	var result developmentContext
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

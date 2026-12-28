package catalog

type readinessCheck uint8

const (
	checkUnknown readinessCheck = iota
	checkUnavailable
	checkReady
)

func knownCheck(ready bool) readinessCheck {
	if ready {
		return checkReady
	}
	return checkUnavailable
}

type machineChecks struct {
	shared, online, desktop, account, workspace, space readinessCheck
}

func (checks machineChecks) project(ref reference) machine {
	for _, item := range [...]struct {
		check  readinessCheck
		reason string
	}{
		{checks.shared, "project_not_granted"},
		{checks.online, "offline"},
		{checks.desktop, "desktop_unavailable"},
		{checks.account, "account_unavailable"},
		{checks.workspace, "workspace_unavailable"},
		{checks.space, "insufficient_space"},
	} {
		switch item.check {
		case checkUnavailable:
			return machine{reference: ref, State: "blocked", Reason: item.reason}
		case checkUnknown:
			return machine{reference: ref, State: "blocked", Reason: "unverified"}
		}
	}
	return machine{reference: ref, State: "selectable"}
}

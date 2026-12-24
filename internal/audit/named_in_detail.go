// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// named_in_detail.go holds the parts of a detail text that [AuditLog.Query]
// searches. An entry is filed under one agent and one task, but a hand-off has
// two agents, a canceled task can stop a token that names another task, and a
// running agent can be refused because of its app's limit. The second name is in
// the detail, so one event stays one entry and the stored format does not
// change. Changing this wording makes saved entries unfindable.

package audit

import (
	"slices"
	"strings"
)

const canceledTasksLabel = " | canceled_tasks="

// HandOff is the start of a delegation_created detail. Called by
// deleg.DelegSvc.Delegate. Hand-offs saved before the search read it start the
// same way, so they are found too.
func HandOff(giver, receiver string) string {
	return handOffFrom(giver) + Value(receiver)
}

func handOffFrom(giver string) string {
	return "delegation from " + Value(giver) + " to "
}

// CanceledTasks is the end of a token_revoked_access detail, or nothing when no
// canceled task covers the token. Called by authz.RefuseRevoked. It must stay
// last in the detail: see namesCanceledTask.
func CanceledTasks(tasks []string) string {
	if len(tasks) == 0 {
		return ""
	}
	return canceledTasksLabel + Values(tasks, " ")
}

// OfApp is the end of the detail when a running agent is refused because of its
// app's current record (ADR 034): the app, then the token that was tried. The
// entry is filed under the agent; a search for app:<id>, the name an app has
// everywhere else in the log, finds it too. It must stay last in the detail, so
// that only the broker's own words are read: see namesApp.
func OfApp(appID, jti string) string { return ofApp(appID) + jti }

func ofApp(appID string) string { return " | app_id=" + Value(appID) + " | jti=" }

// agentSearch is what a search for one agent looks for, built once and not for
// every entry. asApp is empty unless the search is for an app.
type agentSearch struct{ agentID, asGiver, asApp string }

func searchFor(agentID string) agentSearch {
	s := agentSearch{agentID: agentID, asGiver: handOffFrom(agentID)}
	if appID, ok := strings.CutPrefix(agentID, "app:"); ok {
		s.asApp = ofApp(appID)
	}
	return s
}

func (s agentSearch) matches(evt AuditEvent) bool {
	return evt.AgentID == s.agentID ||
		(evt.EventType == EventDelegationCreated && strings.HasPrefix(evt.Detail, s.asGiver)) ||
		(s.asApp != "" && evt.Outcome == "denied" && namesApp(evt.Detail, s.asApp))
}

// namesApp reads only the end of the detail: asApp and then the token's ID, which
// is hexadecimal. A caller's value that spells out the same words is in quotes,
// so the detail then ends in a quote, or has one before " | jti=".
func namesApp(detail, asApp string) bool {
	return strings.HasSuffix(strings.TrimRight(detail, "0123456789abcdef"), asApp)
}

func aboutTask(evt AuditEvent, taskID string) bool {
	return evt.TaskID == taskID || (evt.EventType == EventTokenRevokedAccess && namesCanceledTask(evt.Detail, taskID))
}

// namesCanceledTask reads only a list that ends the detail. The request path
// before it is the caller's text: one that spells out such a list is quoted by
// [Value], and what follows the quote is the broker's own text.
func namesCanceledTask(detail, taskID string) bool {
	if !strings.HasSuffix(detail, "]") {
		return false
	}
	i := strings.LastIndex(detail, canceledTasksLabel)
	if i < 0 {
		return false
	}
	return slices.Contains(listItem.FindAllString(detail[i+len(canceledTasksLabel):], -1), Value(taskID))
}

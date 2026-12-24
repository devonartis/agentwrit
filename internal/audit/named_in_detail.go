// SPDX-License-Identifier: LicenseRef-PolyForm-Internal-Use-1.0.0

// named_in_detail.go holds the parts of a detail text that [AuditLog.Query]
// searches. An entry is filed under one agent and one task, but a hand-off has
// two agents, and a canceled task can stop a token that names another task. The
// second name is in the detail, so one event stays one entry and the stored
// format does not change. Changing this wording makes saved entries unfindable.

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

// aboutAgent takes asGiver, handOffFrom(agentID), from the caller, so a search
// builds it once and not for every entry.
func aboutAgent(evt AuditEvent, agentID, asGiver string) bool {
	return evt.AgentID == agentID ||
		(evt.EventType == EventDelegationCreated && strings.HasPrefix(evt.Detail, asGiver))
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

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package panel

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// Key names a sentence of ha-airlock's own that the page shows: an error
// answer or a notice. The page draws it from its catalogue in its own
// language (web/src/i18n), with the parameters filled in; the English text
// below travels along for a reader without the catalogue and for the log.
// A cause that is not ha-airlock's own sentence, such as what Home
// Assistant answered or why a rule is not valid, stays English and travels
// as the detail. Every constant here is in the page's English catalogue
// with this same text, and every error answer and notice names one of them
// (internal/repoguard).
type Key string

// The error answers, by the view that sends them.
const (
	KeyRequestTooLarge     Key = "error.request.too_large"
	KeyRequestShape        Key = "error.request.shape"
	KeyRequestNotJSON      Key = "error.request.not_json"
	KeyNotAdministrator    Key = "error.request.not_administrator"
	KeyPageOutOfDate       Key = "error.request.page_out_of_date"
	KeyAnswerNotEncoded    Key = "error.answer_not_encoded"
	KeyHomeAssistantUnread Key = "error.home_assistant_unread"

	KeyAuditRecordNumber  Key = "error.audit.record_number"
	KeyAuditUnread        Key = "error.audit.unread"
	KeyAuditUnnamed       Key = "error.audit.remove_unnamed"
	KeyAuditNotRemovable  Key = "error.audit.not_removable"
	KeyAuditBackup        Key = "error.audit.backup"
	KeyAuditPending       Key = "error.audit.removal_pending"
	KeyAuditNotRemoved    Key = "error.audit.not_removed"
	KeyAuditAnnouncements Key = "error.audit.announcements"
	KeyAuditFailed        Key = "error.audit.failed"
	KeyPageLimit          Key = "error.page.limit"

	KeyChangeUnnamed        Key = "error.changes.unnamed"
	KeyChangeUnknown        Key = "error.changes.unknown"
	KeyChangeCursor         Key = "error.changes.cursor"
	KeyListCursor           Key = "error.list.cursor"
	KeyUndoUndone           Key = "error.changes.undone"
	KeyUndoNotMade          Key = "error.changes.not_made"
	KeyUndoNotUndoable      Key = "error.changes.not_undoable"
	KeyUndoChangedSince     Key = "error.changes.changed_since"
	KeyUndoExpired          Key = "error.changes.expired"
	KeyUndoRuleLabel        Key = "error.changes.rule_label"
	KeyUndoRulesUnread      Key = "error.changes.rules_unread"
	KeyUndoGone             Key = "error.changes.gone"
	KeyUndoInUse            Key = "error.changes.in_use"
	KeyUndoUnchecked        Key = "error.changes.unchecked"
	KeyUndoFailed           Key = "error.changes.failed"
	KeyUndoForgotten        Key = "error.changes.forgotten"
	KeyUndoNotAnnounced     Key = "error.changes.not_announced"
	KeyChangeBusy           Key = "error.changes.busy"
	KeyForgetForgotten      Key = "error.forget.forgotten"
	KeyForgetUndone         Key = "error.forget.undone"
	KeyForgetNotForgettable Key = "error.forget.not_forgettable"
	KeyForgetNotGone        Key = "error.forget.not_gone"
	KeyForgetUnchecked      Key = "error.forget.unchecked"
	KeyForgetWriting        Key = "error.forget.writing"
	KeyForgetFailed         Key = "error.forget.failed"
	KeyForgetNotAnnounced   Key = "error.forget.not_announced"
	KeyDecisionUnrecorded   Key = "error.decision_unrecorded"
	KeyCallDecisionUnnamed  Key = "error.approvals.unnamed"
	KeyCallGone             Key = "error.approvals.gone"

	KeyClientDecisionUnnamed Key = "error.clients.unnamed"
	KeyClientProfile         Key = "error.clients.profile"
	KeyClientRequestGone     Key = "error.clients.gone"
	KeyGrantUnnamed          Key = "error.clients.grant_unnamed"
	KeyGrantGone             Key = "error.clients.grant_gone"
	KeyRevokeUnsaved         Key = "error.clients.revoke_unsaved"

	KeyRestoreUnnamed    Key = "error.restore.unnamed"
	KeyRestoreNotPending Key = "error.restore.not_pending"
	KeyRestoreUnrecorded Key = "error.restore.unrecorded"

	KeySessionUnnamed          Key = "error.session.unnamed"
	KeySessionInvalid          Key = "error.session.invalid"
	KeySessionOpen             Key = "error.session.open"
	KeySessionUnreviewed       Key = "error.session.unreviewed"
	KeySessionHalted           Key = "error.session.halted"
	KeySessionRules            Key = "error.session.rules"
	KeySessionClient           Key = "error.session.client"
	KeySessionUnrecorded       Key = "error.session.unrecorded"
	KeySessionGone             Key = "error.session.gone"
	KeySessionEndUnrecorded    Key = "error.session.end_unrecorded"
	KeySessionNotPending       Key = "error.session.not_pending"
	KeySessionReviewUnrecorded Key = "error.session.review_unrecorded"

	KeyClientUnnamed       Key = "error.in_force.client_unnamed"
	KeyClientUnknown       Key = "error.in_force.client_unknown"
	KeyClientProfiles      Key = "error.in_force.client_profiles"
	KeyEntityShape         Key = "error.in_force.entity_shape"
	KeyEntityUnknown       Key = "error.in_force.entity_unknown"
	KeyNameKind            Key = "error.names.kind"
	KeyInForceClass        Key = "error.in_force.class"
	KeyInForceGroup        Key = "error.in_force.group"
	KeyRulesNotInForce     Key = "error.rules.not_in_force"
	KeyRulesTooLong        Key = "error.rules.too_long"
	KeyRulesStaleDraft     Key = "error.rules.stale_draft"
	KeyRulesStale          Key = "error.rules.stale"
	KeyRulesInvalid        Key = "error.rules.invalid"
	KeyRulesNotChecked     Key = "error.rules.not_checked"
	KeyRulesLoosen         Key = "error.rules.loosen"
	KeyRulesShownUnnamed   Key = "error.rules.shown_unnamed"
	KeyRulesInOrder        Key = "error.rules.in_order"
	KeyRulesBroken         Key = "error.rules.broken"
	KeyRulesFailed         Key = "error.rules.failed"
	KeyHaltUnnamed         Key = "error.halt.unnamed"
	KeyHaltUnrecorded      Key = "error.halt.engaged_unrecorded"
	KeyReleaseUnrecorded   Key = "error.halt.release_unrecorded"
	KeyPressUnrecorded     Key = "error.halt.press_unrecorded"
	KeyWhatIfShape         Key = "error.what_if.shape"
	KeyWhatIfToolUnnamed   Key = "error.what_if.tool_unnamed"
	KeyWhatIfArgsNotObject Key = "error.what_if.arguments_not_object"
	KeyLanguageUnknown     Key = "error.preferences.language_unknown"
	KeyAppearanceUnknown   Key = "error.preferences.appearance_unknown"
	KeyPreferenceNone      Key = "error.preferences.none"
	KeyPreferenceUnstored  Key = "error.preferences.unstored"
	KeyFilterView          Key = "error.filters.view"
	KeyFilterName          Key = "error.filters.name"
	KeyFilterQuery         Key = "error.filters.query"
	KeyFilterTooMany       Key = "error.filters.too_many"
	KeyFilterUnknown       Key = "error.filters.unknown"
	KeyOpenedUnnamed       Key = "error.opened.unnamed"
	KeyOpenedNotAsShown    Key = "error.opened.not_as_shown"
	KeyOpenedUnrecorded    Key = "error.opened.unrecorded"
)

// The notices.
const (
	// KeyNoticePolicyFile takes the file's path as "path".
	KeyNoticePolicyFile Key = "notice.policy_file"
	// KeyNoticeNotConfined takes the kernel's label as "label", or
	// "unknown" where none could be read (ADR 0038).
	KeyNoticeNotConfined Key = "notice.not_confined"
	// KeyNoticeAuditSize and KeyNoticeDiskFree take a number of MiB as
	// "mib": what the audit log takes, and what is free on its disk.
	KeyNoticeAuditSize Key = "notice.audit_size"
	KeyNoticeDiskFree  Key = "notice.disk_free"
)

// english is each key's English text. {name} is a parameter.
var english = map[Key]string{
	KeyRequestTooLarge:     "The request is too large.",
	KeyRequestShape:        "The page sent an incomplete request. Reload it.",
	KeyRequestNotJSON:      "The request must be JSON.",
	KeyNotAdministrator:    "Only a Home Assistant administrator can manage ha-airlock.",
	KeyPageOutOfDate:       "The page is out of date. Open ha-airlock again.",
	KeyAnswerNotEncoded:    "The answer could not be encoded.",
	KeyHomeAssistantUnread: "Home Assistant could not be read.",

	KeyAuditRecordNumber:  "That is not a record number.",
	KeyAuditUnread:        "The audit log could not be read.",
	KeyAuditUnnamed:       "The page sent an incomplete request. Reload it.",
	KeyAuditNotRemovable:  "No closed file of the audit log ends with that record. Reload the page.",
	KeyAuditBackup:        "Nothing was removed: a backup is under way. Try again when it has ended; if none is, restart the App.",
	KeyAuditPending:       "Nothing was removed: a removal of more files is on record and not ended. Remove up to that record or further, or restart the App when no backup is under way.",
	KeyAuditNotRemoved:    "The files were not removed, or not all of them. Check the App's log; if the audit log has a record of the removal, the next start with no backup under way ends it.",
	KeyAuditAnnouncements: "The list does not know that choice for the announced records.",
	KeyAuditFailed:        "The audit log takes no more records after a failed write, so ha-airlock refuses every write until it is restarted. Restart ha-airlock; the cause that follows says what became of this one.",
	KeyPageLimit:          "That is not a number of entries per page.",

	KeyChangeUnnamed:        "The page sent an incomplete request. Reload it.",
	KeyChangeUnknown:        "That change does not exist (any more).",
	KeyChangeCursor:         "That change does not exist (any more).",
	KeyListCursor:           "The list no longer holds the item this page started after.",
	KeyUndoUndone:           "Not undone: the change was undone already.",
	KeyUndoNotMade:          "Not undone: the change was not made; there is nothing to undo.",
	KeyUndoNotUndoable:      "Not undone: this change cannot be undone by this server.",
	KeyUndoChangedSince:     "Not undone: the object has changed since.",
	KeyUndoExpired:          "Not undone: Home Assistant no longer keeps what belonged to the deleted object.",
	KeyUndoRuleLabel:        "Not undone: the object is a label the owner's rules name, which ha-airlock does not change.",
	KeyUndoRulesUnread:      "Not undone: the owner's rules cannot be read, so no label is changed back.",
	KeyUndoGone:             "Not undone: Home Assistant does not find the object any more.",
	KeyUndoInUse:            "Not undone: the object is still in use.",
	KeyUndoUnchecked:        "Not undone: the object could not be read from Home Assistant.",
	KeyUndoFailed:           "The undo reported a problem.",
	KeyUndoForgotten:        "Not undone: the object was forgotten.",
	KeyUndoNotAnnounced:     "Not undone: the undo could not be recorded in the audit log first, so nothing was changed.",
	KeyChangeBusy:           "Nothing done: another undo or forget is still running. Try again shortly.",
	KeyForgetForgotten:      "Not forgotten: the object was forgotten already.",
	KeyForgetUndone:         "Not forgotten: the change was undone.",
	KeyForgetNotForgettable: "Not forgotten: only the newest change of a scene, script or automation that stands can be forgotten.",
	KeyForgetNotGone:        "Not forgotten: Home Assistant still holds the object.",
	KeyForgetUnchecked:      "Not forgotten: the object could not be read from Home Assistant.",
	KeyForgetWriting:        "Not forgotten: a write of the object is still running.",
	KeyForgetFailed:         "Forgetting reported a problem.",
	KeyForgetNotAnnounced:   "Not forgotten: forgetting the object could not be recorded in the audit log first, so nothing was changed.",
	KeyDecisionUnrecorded:   "The decision could not be recorded and did not take effect.",
	KeyCallDecisionUnnamed:  "The page sent an incomplete request. Reload it.",
	KeyCallGone:             "That call has expired or was already decided.",

	KeyClientDecisionUnnamed: "The page sent an incomplete request. Reload it.",
	KeyClientProfile:         "Choose the profile the application is approved with.",
	KeyClientRequestGone:     "That request has expired or was already decided.",
	KeyGrantUnnamed:          "The page sent an incomplete request. Reload it.",
	KeyGrantGone:             "That application is not approved any more.",
	KeyRevokeUnsaved: "Access ended now, but that could not be recorded or saved. If ha-airlock restarts before it can " +
		"write again, the application may get its access back: check the App's log, and look at this list after a restart.",

	KeyRestoreUnnamed:    "The page sent an incomplete request. Reload it.",
	KeyRestoreNotPending: "That restore was already acknowledged, or another came after it. Reload the page.",
	KeyRestoreUnrecorded: "Not acknowledged: it could not be recorded. Check the App's log.",

	KeySessionUnnamed:          "The page sent an incomplete request. Reload it.",
	KeySessionInvalid:          "No work session was opened: tick what it covers, and stay within the numbers offered.",
	KeySessionOpen:             "No work session was opened: one is open already.",
	KeySessionUnreviewed:       "No work session was opened: look at what the last one changed and acknowledge it first.",
	KeySessionHalted:           "No work session is open: ha-airlock is halted. Release it first.",
	KeySessionRules:            "No work session is open: the rules are not in order, or were changed just now.",
	KeySessionClient:           "No work session is open: the application is not approved with the profile local.",
	KeySessionUnrecorded:       "No work session was opened: it could not be recorded. Check the App's log.",
	KeySessionGone:             "That work session has ended already.",
	KeySessionEndUnrecorded:    "The work session has ended, but that could not be recorded. Check the App's log.",
	KeySessionNotPending:       "That work session does not wait to be acknowledged. Reload the page.",
	KeySessionReviewUnrecorded: "Not acknowledged: it could not be recorded. Check the App's log.",

	KeyClientUnnamed:       "The page sent an incomplete request. Reload it.",
	KeyClientUnknown:       "No approved application has that id.",
	KeyClientProfiles:      "The application holds grants of different profiles; choose one of them.",
	KeyEntityShape:         "That is not an entity id.",
	KeyEntityUnknown:       "Home Assistant does not know that entity.",
	KeyNameKind:            "The page sent an incomplete request. Reload it.",
	KeyInForceClass:        "The page sent an incomplete request. Reload it.",
	KeyInForceGroup:        "The page sent an incomplete request. Reload it.",
	KeyRulesNotInForce:     "ha-airlock refuses every call: its rules are not the ones last recorded.",
	KeyRulesTooLong:        "The rules are longer than {limit} bytes.",
	KeyRulesStaleDraft:     "Nothing changed: the rules changed since they were shown. Check your changes again.",
	KeyRulesStale:          "Nothing changed: the rules changed since they were shown. Look at them again.",
	KeyRulesInvalid:        "Nothing changed: the rules are not valid.",
	KeyRulesNotChecked:     "Nothing changed: the changes were not checked against the rules in force. Check them again.",
	KeyRulesLoosen:         "Nothing changed: the changes loosen the rules. Check them and look at what they open first.",
	KeyRulesShownUnnamed:   "The page sent an incomplete request. Reload it.",
	KeyRulesInOrder:        "Nothing changed: the stored rules are in order.",
	KeyRulesBroken:         "Nothing changed: the stored rules are not the ones last recorded.",
	KeyRulesFailed:         "The rules reported a problem.",
	KeyHaltUnnamed:         "The page sent an incomplete request. Reload it.",
	KeyHaltUnrecorded:      "Halted now, but that could not be recorded or stored: a restart may release it. Check the App's log.",
	KeyReleaseUnrecorded:   "Still halted: the release could not be recorded or stored. Check the App's log, then release again.",
	KeyPressUnrecorded:     "Not halted, but the press could not be recorded or stored. Check the App's log.",
	KeyWhatIfShape:         "The page sent an incomplete request. Reload it.",
	KeyWhatIfToolUnnamed:   "The page sent an incomplete request. Reload it.",
	KeyWhatIfArgsNotObject: "The arguments must be a JSON object.",
	KeyLanguageUnknown:     "Choose English, German or the browser's language.",
	KeyAppearanceUnknown:   "Choose light, dark or the browser's setting.",
	KeyPreferenceNone:      "The page sent an incomplete request. Reload it.",
	KeyPreferenceUnstored:  "The choice could not be stored. Check the App's log.",
	KeyFilterView:          "The page sent an incomplete request. Reload it.",
	KeyFilterName:          "A saved filter needs a name of at most 64 characters.",
	KeyFilterQuery:         "The filter is too long, or not a list's query.",
	KeyFilterTooMany:       "A list keeps at most 20 saved filters. Remove one first.",
	KeyFilterUnknown:       "There is no saved filter of that name.",
	KeyOpenedUnnamed:       "The page sent an incomplete request. Reload it.",
	KeyOpenedNotAsShown:    "Nothing acknowledged: an entity changed again, or is no longer waiting. Look at the list again.",
	KeyOpenedUnrecorded:    "Nothing acknowledged: it could not be recorded or stored. Check the App's log.",

	KeyNoticePolicyFile: "The policy file {path} is no longer read: the rules on this page decide what an " +
		"application may do. Remove the file once your rules are set.",
	KeyNoticeNotConfined: "ha-airlock runs without its AppArmor profile in force (the kernel says: {label}). " +
		"The profile is what keeps the server, should it be taken over, from writing outside its data folder " +
		"and from executing programs. Check that AppArmor is enabled on the host and that the App's protection mode is on.",
	KeyNoticeAuditSize: "The audit log takes {mib} MiB. Nothing removes old records by itself: remove the oldest files " +
		"under Activity, Audit log, once you no longer need them.",
	KeyNoticeDiskFree: "Only {mib} MiB are free on the disk that holds the App's data. If it fills up, the audit log " +
		"takes no more records and every call is refused. Free some space, or remove the audit log's oldest files under " +
		"Activity, Audit log.",
}

// English is the key's English text with each {name} replaced by its
// parameter; a parameter not given leaves its placeholder, as the page's
// t() does.
func (k Key) English(params map[string]string) string {
	text := english[k]
	for name, value := range params {
		text = strings.ReplaceAll(text, "{"+name+"}", value)
	}
	return text
}

// Notice is what the owner must know about the App's files, such as a
// policy file an earlier version read. The page draws it from Key in its
// own language.
type Notice struct {
	Key    Key               `json:"key"`
	Params map[string]string `json:"params,omitempty"`
}

// English is the notice's English text, for the log.
func (n Notice) English() string { return n.Key.English(n.Params) }

// statusClientClosedRequest answers a request that went away before its
// answer: nginx's 499, which no client reads.
const statusClientClosedRequest = 499

// writeGone answers a request that went away: a status and no body, as
// nobody is left to read a sentence.
func writeGone(w http.ResponseWriter) {
	w.WriteHeader(statusClientClosedRequest)
}

// writeError answers a refused or failed request with the key of
// ha-airlock's own sentence and nothing else.
func writeError(w http.ResponseWriter, status int, key Key) {
	writeErrorWith(w, status, key, nil, "")
}

// writeErrorWith answers with the key, its parameters and the detail: a
// cause in English that is not ha-airlock's own sentence. It can quote a
// client or Home Assistant, so what cannot be seen in it is an escape. Error
// is the whole English answer, the sentence followed by the detail.
func writeErrorWith(w http.ResponseWriter, status int, key Key, params map[string]string, detail string) {
	detail = legible(detail)
	text := key.English(params)
	if detail != "" {
		text += " Cause: " + detail
	}
	data, _ := json.Marshal(struct {
		Key    Key               `json:"key"`
		Params map[string]string `json:"params,omitempty"`
		Error  string            `json:"error"`
		Detail string            `json:"detail,omitempty"`
	}{key, params, text, detail})
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(append(data, '\n'))
}

// beyond is what err says beyond the sentinel that the key already
// states: empty for the sentinel itself, the wrapped cause where err is
// "sentinel: cause", and the whole text otherwise.
func beyond(err, sentinel error) string {
	if errors.Is(err, sentinel) && err.Error() == sentinel.Error() {
		return ""
	}
	return strings.TrimPrefix(err.Error(), sentinel.Error()+": ")
}

// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package phrase

// AuthorizeWords are the fixed words of the authorization server's two
// pages: the one a browser waits on while the administrator decides, and
// the one that refuses a request. The client's name, its host and the code
// are filled in by the page; they are never part of these words.
type AuthorizeWords struct {
	WaitTitle, WaitHeading string
	// Asks follows the client's name and host.
	Asks string
	// OpenBefore and OpenAfter surround the App's name.
	OpenBefore, OpenAfter string
	WaitNote              string

	RefusedTitle, RefusedHeading string
}

// AuthorizeWordsIn returns the pages' words in the language l.
func AuthorizeWordsIn(l Language) AuthorizeWords {
	if l == German {
		return AuthorizeWords{
			WaitTitle:   "ha-airlock: Warten auf Freigabe",
			WaitHeading: "Warten auf Freigabe",
			Asks:        "bittet über ha-airlock um Zugriff auf Home Assistant.",
			OpenBefore:  "Öffne",
			OpenAfter:   "in der Seitenleiste von Home Assistant und gib die Anfrage frei, die diesen Code zeigt:",
			WaitNote: "Gib sie nur frei, wenn du dies selbst gestartet hast und der Code übereinstimmt. " +
				"Diese Seite geht von selbst weiter, sobald du entschieden hast. Die Anfrage verfällt nach zehn Minuten.",
			RefusedTitle:   "ha-airlock: Anfrage abgelehnt",
			RefusedHeading: "Anfrage abgelehnt",
		}
	}
	return AuthorizeWords{
		WaitTitle:   "ha-airlock: waiting for approval",
		WaitHeading: "Waiting for approval",
		Asks:        "asks for access to Home Assistant through ha-airlock.",
		OpenBefore:  "Open",
		OpenAfter:   "in the Home Assistant sidebar and approve the request that shows this code:",
		WaitNote: "Approve only if you started this yourself and the code matches. " +
			"This page continues on its own once you have decided. The request expires after ten minutes.",
		RefusedTitle:   "ha-airlock: request refused",
		RefusedHeading: "Request refused",
	}
}

// Reason is why the authorization server refuses a request on its own
// page, before it knows where to send the client an error.
type Reason int

// The reasons.
const (
	// RepeatedParameter: the request names a parameter more than once.
	RepeatedParameter Reason = iota + 1
	// UnknownClient: the client's metadata could not be fetched.
	UnknownClient
	// UnregisteredRedirect: the redirect URI is not one the client registered.
	UnregisteredRedirect
	// RequestGone: the waiting request expired or was completed.
	RequestGone
	// UnsupportedRequest: the request lacks what the server requires of it,
	// or holds it in a form the server does not take.
	UnsupportedRequest
	// OtherResource: the request asks for access to another address.
	OtherResource
	// TooManyRequests: too many requests wait or are being looked at.
	TooManyRequests
)

// Reasons returns every reason, for a check that each is said in every
// language.
func Reasons() []Reason {
	return []Reason{RepeatedParameter, UnknownClient, UnregisteredRedirect, RequestGone, UnsupportedRequest, OtherResource, TooManyRequests}
}

// Refusal states why a request is refused.
type Refusal struct {
	Reason Reason
	// Parameter is the repeated parameter's name, for RepeatedParameter.
	Parameter string
}

// In renders the refusal in the language l.
func (r Refusal) In(l Language) string {
	if l == German {
		switch r.Reason {
		case RepeatedParameter:
			return "Die Anfrage wiederholt den Parameter " + r.Parameter + "."
		case UnknownClient:
			return "Die Anwendung, die dich hierher geschickt hat, konnte nicht erkannt werden."
		case UnregisteredRedirect:
			return "Die Anwendung möchte die Antwort an einer Adresse erhalten, die sie nicht registriert hat."
		case RequestGone:
			return "Diese Anfrage ist abgelaufen oder wurde bereits abgeschlossen. Beginne erneut in der Anwendung."
		case UnsupportedRequest:
			return "Die Anfrage der Anwendung ist unvollständig oder hat eine Form, die ha-airlock nicht annimmt."
		case OtherResource:
			return "Die Anwendung bittet um Zugriff auf eine andere Adresse als die dieses Servers. Prüfe die Adresse, die du in der Anwendung eingetragen hast."
		case TooManyRequests:
			return "Im Moment warten zu viele Anfragen. Versuche es in ein paar Minuten erneut, oder lehne in ha-airlock Anfragen ab, die nicht von dir sind."
		}
		return ""
	}
	switch r.Reason {
	case RepeatedParameter:
		return "The request repeats the parameter " + r.Parameter + "."
	case UnknownClient:
		return "The application that sent you here could not be identified."
	case UnregisteredRedirect:
		return "The application asked to be answered at an address it has not registered."
	case RequestGone:
		return "This request has expired or was already completed. Start again from the application."
	case UnsupportedRequest:
		return "The application's request is incomplete or has a form ha-airlock does not accept."
	case OtherResource:
		return "The application asks for access to another address than this server's. Check the address you entered in the application."
	case TooManyRequests:
		return "Too many requests are waiting at the moment. Try again in a few minutes, or deny requests in ha-airlock that are not yours."
	}
	return ""
}

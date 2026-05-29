// Package msgs defines shared Bubble Tea message types used across the tui and views packages.
package msgs

import "time"

// StatusLevel categorizes status bar messages by severity.
type StatusLevel int

const (
	StatusInfo  StatusLevel = iota
	StatusWarn
	StatusError
)

// StatusMsg carries a human-readable status line for the TUI status bar.
type StatusMsg struct {
	Text  string
	Level StatusLevel
}

// TickMsg is sent on each timer tick for periodic UI updates.
type TickMsg struct{ Time time.Time }

// DaemonReadyMsg signals that the anytype daemon is ready to accept connections.
// Addr is the discovered native gRPC address to connect to.
type DaemonReadyMsg struct{ Addr string }

// DaemonFailedMsg signals that the daemon failed to start.
type DaemonFailedMsg struct{ Err error }

// AuthSuccessMsg signals that authentication succeeded.
type AuthSuccessMsg struct {
	AccountID string
}

// AuthFailedMsg signals that authentication failed.
type AuthFailedMsg struct{ Err error }

// SpaceInfo is a compact summary of an Anytype space.
type SpaceInfo struct {
	ID        string
	Name      string
	IsDeleted bool
}

// SpacesLoadedMsg carries the list of available spaces after a GetSpaces call.
type SpacesLoadedMsg struct{ Spaces []SpaceInfo }

// SpaceSelectedMsg signals that the user has chosen a space to browse.
// An empty SpaceID signals "go back" to the space list.
type SpaceSelectedMsg struct{ SpaceID string }

// ObjectSummary is a compact summary of an Anytype object.
type ObjectSummary struct {
	ID       string
	Name     string
	TypeName string
}

// ObjectsLoadedMsg carries the objects loaded for the current space.
type ObjectsLoadedMsg struct{ Objects []ObjectSummary }

// ObjectOpenedMsg signals that an object has been opened for viewing.
type ObjectOpenedMsg struct{ ObjectID string }

// FolderOpenedMsg signals that a collection or type folder has been opened for browsing.
type FolderOpenedMsg struct {
	ID     string
	Name   string
	Filter string
}

// SearchResultsMsg carries results from an ObjectSearch call.
type SearchResultsMsg struct{ Results []ObjectSummary }

// ErrorMsg carries an error to display to the user.
type ErrorMsg struct{ Err error }

// BackMsg signals a navigation "go back one level" event.
type BackMsg struct{}

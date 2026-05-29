package tui

import "github.com/dariy/anytype-tui/internal/msgs"

// Re-export shared message types so callers that only know about this package still work.
type (
	StatusLevel   = msgs.StatusLevel
	StatusMsg     = msgs.StatusMsg
	TickMsg       = msgs.TickMsg
	DaemonReadyMsg  = msgs.DaemonReadyMsg
	DaemonFailedMsg = msgs.DaemonFailedMsg
	AuthSuccessMsg  = msgs.AuthSuccessMsg
	AuthFailedMsg   = msgs.AuthFailedMsg
	SpaceInfo       = msgs.SpaceInfo
	SpacesLoadedMsg = msgs.SpacesLoadedMsg
	SpaceSelectedMsg = msgs.SpaceSelectedMsg
	ObjectSummary   = msgs.ObjectSummary
	ObjectsLoadedMsg = msgs.ObjectsLoadedMsg
	ObjectOpenedMsg  = msgs.ObjectOpenedMsg
	FolderOpenedMsg  = msgs.FolderOpenedMsg
	SearchResultsMsg = msgs.SearchResultsMsg
	ErrorMsg         = msgs.ErrorMsg
	BackMsg          = msgs.BackMsg
)

const (
	StatusInfo  = msgs.StatusInfo
	StatusWarn  = msgs.StatusWarn
	StatusError = msgs.StatusError
)

package state

type State string

const (
	Empty               State = ""
	AwaitingTrackLink   State = "awaiting_track_link"
	AwaitingUntrackLink State = "awaiting_untrack_link"
	AwaitingTags        State = "awaiting_tags"
)

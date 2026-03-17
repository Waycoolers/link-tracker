package state

type State string

const (
	Empty                  State = ""
	AwaitingTrackLink      State = "awaiting_track_link"
	AwaitingUntrackLink    State = "awaiting_untrack_link"
	AwaitingTags           State = "awaiting_tags"
	AwaitingTagsForGetList State = "awaiting_tags_for_get_list"
)

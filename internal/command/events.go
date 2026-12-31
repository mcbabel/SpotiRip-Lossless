package command

// EventsEnv requests one JSON event per stdout line from a child process.
// Stdin is reserved for the user's format choice. Normal CLI text is unchanged.
const EventsEnv = "SPOTIRIP_TUI_EVENTS"

type Kind string

const (
	Message      Kind = "message"
	Failure      Kind = "error"
	Version      Kind = "version"
	Login        Kind = "login"
	SignedIn     Kind = "signed_in"
	ChooseFormat Kind = "choose_format"
	Progress     Kind = "progress"
	AudioSaved   Kind = "audio_saved"
	VideoSaved   Kind = "video_saved"
	Summary      Kind = "summary"
	Batch        Kind = "batch"
	Warning      Kind = "warning"
)

// Login URL and code are transient. They must never be copied into activity logs.
type Event struct {
	Counts     *Counts  `json:"counts,omitempty"`
	Detail     string   `json:"detail,omitempty"`
	Kind       Kind     `json:"kind"`
	Text       string   `json:"text,omitempty"`
	URL        string   `json:"url,omitempty"`
	Code       string   `json:"code,omitempty"`
	Choices    []string `json:"choices,omitempty"`
	Stream     string   `json:"stream,omitempty"`
	Percent    int      `json:"percent,omitempty"`
	Path       string   `json:"path,omitempty"`
	Succeeded  int      `json:"succeeded,omitempty"`
	Failed     int      `json:"failed,omitempty"`
	NotStarted int      `json:"not_started,omitempty"`
}

// Counts refer to distinct items, even if they produce more than one file.
type Counts struct {
	Total     int `json:"total"`
	Completed int `json:"completed"`
	Existing  int `json:"existing"`
	Failed    int `json:"failed"`
}

func (c Counts) Remaining() int { return max(0, c.Total-c.Completed-c.Existing-c.Failed) }
func (c Counts) Percent() int {
	if c.Total <= 0 {
		return 0
	}
	return (c.Total - c.Remaining()) * 100 / c.Total
}

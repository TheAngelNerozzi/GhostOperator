//go:build !windows

package record

// stubPoller is the graceful simulation poller used on macOS, Linux and
// headless/CI environments: it reports no cursor and no key state, so a
// recording session simply captures zero clicks instead of crashing. Tests
// inject their own scripted Poller implementations.
type stubPoller struct{}

// NewPlatformPoller returns the platform poller (no-op outside Windows).
func NewPlatformPoller() Poller { return stubPoller{} }

func (stubPoller) Position() (int, int, bool) { return 0, 0, false }
func (stubPoller) PrimaryDown() bool          { return false }
func (stubPoller) EscapePressed() bool        { return false }

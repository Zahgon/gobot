package particle

import (
	"net/url"

	"github.com/donovanhide/eventsource"

	"gobot.io/x/gobot/v2"
)

type Adaptor struct {
	gobot.Eventer

	name        string
	DeviceID    string
	AccessToken string
	APIServer   string
	servoPins   map[string]bool
}

type Event struct {
	Name  string
	Data  string
	Error error
}

var eventSource = func(url string) (chan eventsource.Event, chan error, error) {
	stream, err := eventsource.Subscribe(url, "")
	if err != nil {
		return nil, nil, err
	}
	return stream.Events, stream.Errors, nil
}

func NewAdaptor(deviceID string, accessToken string) *Adaptor {
	_ = "STUB: not implemented"
	return nil
}

func (s *Adaptor) Name() string { _ = "STUB: not implemented"; return "" }

func (s *Adaptor) SetName(n string) { _ = "STUB: not implemented"; return }

func (s *Adaptor) Connect() error { _ = "STUB: not implemented"; return nil }

func (s *Adaptor) Finalize() error { _ = "STUB: not implemented"; return nil }

func (s *Adaptor) AnalogRead(pin string) (int, error) { _ = "STUB: not implemented"; return 0, nil }

//nolint:forcetypeassert // ok here

func (s *Adaptor) PwmWrite(pin string, level byte) error { _ = "STUB: not implemented"; return nil }

func (s *Adaptor) AnalogWrite(pin string, level byte) error { _ = "STUB: not implemented"; return nil }

func (s *Adaptor) DigitalWrite(pin string, level byte) error { _ = "STUB: not implemented"; return nil }

func (s *Adaptor) DigitalRead(pin string) (int, error) { _ = "STUB: not implemented"; return 0, nil }

//nolint:forcetypeassert // ok here

func (s *Adaptor) ServoWrite(pin string, angle byte) error { _ = "STUB: not implemented"; return nil }

func (s *Adaptor) EventStream(source string, name string) (*gobot.Event, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

//nolint:nilnil // seems ok here

func (s *Adaptor) Variable(name string) (string, error) { _ = "STUB: not implemented"; return "", nil }

func (s *Adaptor) Function(name string, args string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

//nolint:forcetypeassert // ok here

func (s *Adaptor) setAPIServer(server string) { _ = "STUB: not implemented"; return }

func (s *Adaptor) deviceURL() string { _ = "STUB: not implemented"; return "" }

func (s *Adaptor) pinLevel(level byte) string { _ = "STUB: not implemented"; return "" }

//nolint:bodyclose,noctx // not changed yet
func (s *Adaptor) request(method string, url string, params url.Values) (map[string]interface{}, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

//nolint:gosec // accepted, because local function and no exposed routing

//nolint:gosec // accepted, because local function and no exposed routing

//nolint:forcetypeassert // ok here

func (s *Adaptor) servoPinOpen(pin string) error { _ = "STUB: not implemented"; return nil }

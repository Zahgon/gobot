package bebop

type testDrone struct{}

func (t testDrone) TakeOff() error                    { _ = "STUB: not implemented"; return nil }
func (t testDrone) Land() error                       { _ = "STUB: not implemented"; return nil }
func (t testDrone) Up(n int) error                    { _ = "STUB: not implemented"; return nil }
func (t testDrone) Down(n int) error                  { _ = "STUB: not implemented"; return nil }
func (t testDrone) Left(n int) error                  { _ = "STUB: not implemented"; return nil }
func (t testDrone) Right(n int) error                 { _ = "STUB: not implemented"; return nil }
func (t testDrone) Forward(n int) error               { _ = "STUB: not implemented"; return nil }
func (t testDrone) Backward(n int) error              { _ = "STUB: not implemented"; return nil }
func (t testDrone) Clockwise(n int) error             { _ = "STUB: not implemented"; return nil }
func (t testDrone) CounterClockwise(n int) error      { _ = "STUB: not implemented"; return nil }
func (t testDrone) Stop() error                       { _ = "STUB: not implemented"; return nil }
func (t testDrone) Connect() error                    { _ = "STUB: not implemented"; return nil }
func (t testDrone) Video() chan []byte                { _ = "STUB: not implemented"; return nil }
func (t testDrone) StartRecording() error             { _ = "STUB: not implemented"; return nil }
func (t testDrone) StopRecording() error              { _ = "STUB: not implemented"; return nil }
func (t testDrone) HullProtection(protect bool) error { _ = "STUB: not implemented"; return nil }
func (t testDrone) Outdoor(outdoor bool) error        { _ = "STUB: not implemented"; return nil }
func (t testDrone) VideoEnable(enable bool) error     { _ = "STUB: not implemented"; return nil }
func (t testDrone) VideoStreamMode(mode int8) error   { _ = "STUB: not implemented"; return nil }

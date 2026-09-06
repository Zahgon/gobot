package ardrone

type testDrone struct{}

func (t testDrone) Takeoff() bool              { _ = "STUB: not implemented"; return false }
func (t testDrone) Land()                      { _ = "STUB: not implemented"; return }
func (t testDrone) Up(a float64)               { _ = "STUB: not implemented"; return }
func (t testDrone) Down(a float64)             { _ = "STUB: not implemented"; return }
func (t testDrone) Left(a float64)             { _ = "STUB: not implemented"; return }
func (t testDrone) Right(a float64)            { _ = "STUB: not implemented"; return }
func (t testDrone) Forward(a float64)          { _ = "STUB: not implemented"; return }
func (t testDrone) Backward(a float64)         { _ = "STUB: not implemented"; return }
func (t testDrone) Clockwise(a float64)        { _ = "STUB: not implemented"; return }
func (t testDrone) Counterclockwise(a float64) { _ = "STUB: not implemented"; return }
func (t testDrone) Hover()                     { _ = "STUB: not implemented"; return }

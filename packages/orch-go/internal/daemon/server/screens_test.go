package server_test

type testScreenOutput struct {
	lines     []string
	blockNext bool
	drain     func()
}

func (o *testScreenOutput) Write(data string) bool {
	o.lines = append(o.lines, data)
	accepted := !o.blockNext
	o.blockNext = false
	return accepted
}
func (o *testScreenOutput) Destroyed() bool        { return false }
func (o *testScreenOutput) WritableEnded() bool    { return false }
func (o *testScreenOutput) OnDrain(handler func()) { o.drain = handler }

type testScreenSource struct {
	refresh int
	release int
}

func (*testScreenSource) Input(string) <-chan error        { return nil }
func (*testScreenSource) Resize(int64, int64) <-chan error { return nil }
func (s *testScreenSource) Refresh()                       { s.refresh++ }
func (s *testScreenSource) Release()                       { s.release++ }

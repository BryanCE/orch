package sample

// Clock has one adapter: a seam nothing varies at.
type Clock interface{ Now() int64 }

type wall struct{}

func (wall) Now() int64 { return 0 }

// Sink has two adapters.
type Sink interface{ Write(line string) }

type file struct{}

func (*file) Write(string) {}

type memory struct{}

func (memory) Write(string) {}

// Reader has no adapter in the module: a caller passes one in.
type Reader interface{ Read() string }

// Any has no method.
type Any interface{}

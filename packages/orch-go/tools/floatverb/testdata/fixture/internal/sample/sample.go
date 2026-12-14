package sample

import "fmt"

type Status struct {
	Pid    float64
	Held   int64
	Socket string
}

func Running(status Status) string {
	return fmt.Sprintf("running (pid %v, %v held, 100%%, %5v) %s", status.Pid, status.Held, status.Socket, "x")
}

func Exact(status Status) string {
	return fmt.Sprintf("pid %d cost %.2f %*d", int64(status.Pid), status.Pid, 4, status.Held)
}

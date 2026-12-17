package sample

import (
	"fmt"
	"io"
)

type Status struct {
	Pid    float64
	Held   int64
	Socket string
}

func Running(status Status) string {
	return fmt.Sprintf("running (pid %v, %v held, 100%%, %5v) %s", status.Pid, status.Held, status.Socket, "x")
}

func Printed() string {
	return fmt.Sprint(1.5)
}

func PrintedLine() string {
	return fmt.Sprintln(1.5)
}

func PrintedToWriter() {
	fmt.Fprint(io.Discard, 1.5)
}

func PrintedLineToWriter() {
	fmt.Fprintln(io.Discard, 1.5)
}

func PrintedToStdout() {
	fmt.Print(1.5)
}

func PrintedLineToStdout() {
	fmt.Println(1.5)
}

func Exact(status Status) string {
	return fmt.Sprintf("pid %d cost %.2f %*d", int64(status.Pid), status.Pid, 4, status.Held)
}

func Indexed(status Status) string {
	return fmt.Sprintf("%[2]v held, pid %[1]v, %*v", status.Pid, status.Held, 6, status.Socket)
}

func IndexedExact(status Status) string {
	return fmt.Sprintf("%[2]d held, cost %[1].2f", status.Pid, status.Held)
}

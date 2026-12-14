//go:build windows

package pty

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const (
	createUnicodeEnvironment         = 0x00000400
	extendedStartupInfo              = 0x00080000
	procThreadAttributePseudoConsole = 0x00020016
)

type coord struct{ X, Y int16 }
type startupInfoEx struct {
	StartupInfo   syscall.StartupInfo
	AttributeList uintptr
}
type processInformation struct {
	Process, Thread     syscall.Handle
	ProcessID, ThreadID uint32
}

type windowsPtyProvider struct{}
type windowsPtyProcess struct {
	pseudoConsole uintptr
	input         *os.File
	output        *os.File
	process       syscall.Handle
	pid           int64
	mu            sync.Mutex
	data          []func(string)
	exit          []func(types.PtyExit)
	exitResult    *types.PtyExit
}

var (
	kernel32                          = syscall.NewLazyDLL("kernel32.dll")
	createPseudoConsole               = kernel32.NewProc("CreatePseudoConsole")
	resizePseudoConsole               = kernel32.NewProc("ResizePseudoConsole")
	closePseudoConsole                = kernel32.NewProc("ClosePseudoConsole")
	initializeProcThreadAttributeList = kernel32.NewProc("InitializeProcThreadAttributeList")
	updateProcThreadAttribute         = kernel32.NewProc("UpdateProcThreadAttribute")
	deleteProcThreadAttributeList     = kernel32.NewProc("DeleteProcThreadAttributeList")
	createProcessW                    = kernel32.NewProc("CreateProcessW")
	waitForSingleObject               = kernel32.NewProc("WaitForSingleObject")
	getExitCodeProcess                = kernel32.NewProc("GetExitCodeProcess")
	terminateProcess                  = kernel32.NewProc("TerminateProcess")
)

// NodePtyProvider opens the host OS's native PTY device.
func NodePtyProvider() types.PtyProvider { return windowsPtyProvider{} }

func (windowsPtyProvider) Spawn(ctx context.Context, request types.PtySpawnRequest) (types.PtyProcess, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var inputRead, inputWrite, outputRead, outputWrite syscall.Handle
	if err := syscall.CreatePipe(&inputRead, &inputWrite, nil, 0); err != nil {
		return nil, err
	}
	cleanupPipes := true
	defer func() {
		if cleanupPipes {
			_ = syscall.CloseHandle(inputRead)
			_ = syscall.CloseHandle(inputWrite)
			_ = syscall.CloseHandle(outputRead)
			_ = syscall.CloseHandle(outputWrite)
		}
	}()
	if err := syscall.CreatePipe(&outputRead, &outputWrite, nil, 0); err != nil {
		return nil, err
	}
	pseudo := uintptr(0)
	_, _, callErr := createPseudoConsole.Call(uintptr(uint16(request.Cols)), uintptr(uint16(request.Rows)), uintptr(inputRead), uintptr(outputWrite), 0, uintptr(unsafe.Pointer(&pseudo)))
	if pseudo == 0 {
		return nil, winCallError("CreatePseudoConsole", callErr)
	}
	defer func() {
		if cleanupPipes {
			_, _, _ = closePseudoConsole.Call(pseudo)
		}
	}()
	_ = syscall.CloseHandle(inputRead)
	inputRead = 0
	_ = syscall.CloseHandle(outputWrite)
	outputWrite = 0
	var attributeBytes uintptr
	_, _, _ = initializeProcThreadAttributeList.Call(0, 1, 0, uintptr(unsafe.Pointer(&attributeBytes)))
	attributes := make([]byte, attributeBytes)
	attributeList := uintptr(unsafe.Pointer(&attributes[0]))
	ok, _, callErr := initializeProcThreadAttributeList.Call(attributeList, 1, 0, uintptr(unsafe.Pointer(&attributeBytes)))
	if ok == 0 {
		return nil, winCallError("InitializeProcThreadAttributeList", callErr)
	}
	defer deleteProcThreadAttributeList.Call(attributeList)
	ok, _, callErr = updateProcThreadAttribute.Call(attributeList, 0, procThreadAttributePseudoConsole, uintptr(unsafe.Pointer(&pseudo)), unsafe.Sizeof(pseudo), 0, 0)
	if ok == 0 {
		return nil, winCallError("UpdateProcThreadAttribute", callErr)
	}
	startup := startupInfoEx{AttributeList: attributeList}
	startup.StartupInfo.Cb = uint32(unsafe.Sizeof(startup))
	application, err := syscall.UTF16PtrFromString(request.File)
	if err != nil {
		return nil, err
	}
	command := request.File
	for _, arg := range request.Args {
		command += " " + syscall.EscapeArg(arg)
	}
	commandLine, err := syscall.UTF16FromString(command)
	if err != nil {
		return nil, err
	}
	env, err := windowsEnvironment(request.Env)
	if err != nil {
		return nil, err
	}
	var envPtr *uint16
	if len(env) > 0 {
		envPtr = &env[0]
	}
	var cwd *uint16
	if request.Cwd != "" {
		cwd, err = syscall.UTF16PtrFromString(request.Cwd)
		if err != nil {
			return nil, err
		}
	}
	var info processInformation
	flags := uintptr(createUnicodeEnvironment | extendedStartupInfo)
	ok, _, callErr = createProcessW.Call(uintptr(unsafe.Pointer(application)), uintptr(unsafe.Pointer(&commandLine[0])), 0, 0, 0, flags, uintptr(unsafe.Pointer(envPtr)), uintptr(unsafe.Pointer(cwd)), uintptr(unsafe.Pointer(&startup)), uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return nil, winCallError("CreateProcessW", callErr)
	}
	_ = syscall.CloseHandle(info.Thread)
	process := &windowsPtyProcess{pseudoConsole: pseudo, input: os.NewFile(uintptr(inputWrite), "pty-input"), output: os.NewFile(uintptr(outputRead), "pty-output"), process: info.Process, pid: int64(info.ProcessID)}
	inputWrite, outputRead = 0, 0
	cleanupPipes = false
	if request.Cols > 0 && request.Rows > 0 {
		process.Resize(request.Cols, request.Rows)
	}
	go process.readOutput()
	go process.wait()
	return process, nil
}

func windowsEnvironment(values map[string]*string) ([]uint16, error) {
	keys := make([]string, 0, len(values))
	for key, value := range values {
		if value != nil {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+*values[key])
	}
	return syscall.UTF16FromString(strings.Join(parts, "\x00") + "\x00")
}
func winCallError(name string, err error) error {
	if err == syscall.Errno(0) {
		return fmt.Errorf("%s failed", name)
	}
	return fmt.Errorf("%s: %w", name, err)
}
func (p *windowsPtyProcess) Pid() int64        { return p.pid }
func (p *windowsPtyProcess) Write(data string) { _, _ = p.input.Write([]byte(data)) }
func (p *windowsPtyProcess) Resize(cols, rows int64) {
	size := coord{X: int16(cols), Y: int16(rows)}
	_, _, _ = resizePseudoConsole.Call(p.pseudoConsole, uintptr(*(*uint32)(unsafe.Pointer(&size))))
}
func (p *windowsPtyProcess) Kill() { _, _, _ = terminateProcess.Call(uintptr(p.process), 1) }
func (p *windowsPtyProcess) OnData(listener func(string)) {
	p.mu.Lock()
	p.data = append(p.data, listener)
	p.mu.Unlock()
}
func (p *windowsPtyProcess) OnExit(listener func(types.PtyExit)) {
	p.mu.Lock()
	if p.exitResult != nil {
		result := *p.exitResult
		p.mu.Unlock()
		listener(result)
		return
	}
	p.exit = append(p.exit, listener)
	p.mu.Unlock()
}
func (p *windowsPtyProcess) readOutput() {
	buffer := make([]byte, 4096)
	for {
		n, err := p.output.Read(buffer)
		if n > 0 {
			p.mu.Lock()
			listeners := append([]func(string){}, p.data...)
			p.mu.Unlock()
			text := string(buffer[:n])
			for _, listener := range listeners {
				listener(text)
			}
		}
		if err != nil {
			return
		}
	}
}
func (p *windowsPtyProcess) wait() {
	_, _, _ = waitForSingleObject.Call(uintptr(p.process), ^uintptr(0))
	var code uint32
	_, _, _ = getExitCodeProcess.Call(uintptr(p.process), uintptr(unsafe.Pointer(&code)))
	_ = p.input.Close()
	_ = p.output.Close()
	_ = syscall.CloseHandle(p.process)
	_, _, _ = closePseudoConsole.Call(p.pseudoConsole)
	result := types.PtyExit{ExitCode: int64(int32(code))}
	p.mu.Lock()
	saved := result
	p.exitResult = &saved
	listeners := append([]func(types.PtyExit){}, p.exit...)
	p.mu.Unlock()
	for _, listener := range listeners {
		listener(result)
	}
}

var _ types.PtyProvider = windowsPtyProvider{}
var _ types.PtyProcess = (*windowsPtyProcess)(nil)

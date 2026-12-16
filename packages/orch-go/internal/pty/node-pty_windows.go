//go:build windows

package pty

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	orchlog "github.com/BryanCE/orch/packages/orch-go/internal/log"
	"github.com/BryanCE/orch/packages/orch-go/internal/types"
)

const (
	createUnicodeEnvironment         = 0x00000400
	extendedStartupInfo              = 0x00080000
	procThreadAttributePseudoConsole = 0x00020016
)

type coord struct{ x, y int16 }
type startupInfoEx struct {
	startupInfo   syscall.StartupInfo
	attributeList uintptr
}
type processInformation struct {
	process, thread     syscall.Handle
	processID, threadID uint32
}

// NodePtyProvider opens the host OS's native PTY device.
type NodePtyProvider struct {
	// Logger gets what no caller can act on: a failure while a program ends.
	Logger types.Logger `json:"-"`
}
type windowsPtyProcess struct {
	logger        types.Logger
	pseudoConsole uintptr
	input         *os.File
	output        *os.File
	process       syscall.Handle
	pid           int64
	listeners     listeners
}

func (provider NodePtyProvider) Spawn(ctx context.Context, request types.PtySpawnRequest) (*types.PtyProcess, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	child, err := provider.spawn(request)
	if err != nil {
		return nil, err
	}
	return child.handle(), nil
}

func (provider NodePtyProvider) spawn(request types.PtySpawnRequest) (result *windowsPtyProcess, err error) {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	createPseudoConsole := kernel32.NewProc("CreatePseudoConsole")
	closePseudoConsole := kernel32.NewProc("ClosePseudoConsole")
	inputRead, inputWrite, outputRead, outputWrite, err := createPtyPipes()
	if err != nil {
		return nil, err
	}
	cleanupPipes := true
	defer func() {
		if cleanupPipes {
			err = errors.Join(err, closeHandle(inputRead), closeHandle(inputWrite), closeHandle(outputRead), closeHandle(outputWrite))
		}
	}()
	pseudo, err := createWindowsPseudoConsole(createPseudoConsole, request, inputRead, outputWrite)
	if err != nil {
		return nil, err
	}
	defer func() {
		if cleanupPipes {
			err = errors.Join(err, closeProcCall("ClosePseudoConsole", closePseudoConsole, pseudo))
		}
	}()
	if err = closePtyChildPipeEnds(&inputRead, &outputWrite); err != nil {
		return nil, err
	}
	attributes, attributeList, err := createPtyAttributes(kernel32, pseudo)
	if err != nil {
		return nil, err
	}
	defer func() {
		err = errors.Join(err, closeProcCall("DeleteProcThreadAttributeList", kernel32.NewProc("DeleteProcThreadAttributeList"), attributeList))
	}()
	startup := startupInfoEx{attributeList: attributeList}
	startup.startupInfo.Cb = uint32(unsafe.Sizeof(startup))
	application, commandLine, envPtr, cwd, err := windowsPtyCommand(request)
	if err != nil {
		return nil, err
	}
	var info processInformation
	flags := uintptr(createUnicodeEnvironment | extendedStartupInfo)
	ok, _, callErr := kernel32.NewProc("CreateProcessW").Call(uintptr(unsafe.Pointer(application)), uintptr(unsafe.Pointer(&commandLine[0])), 0, 0, 0, flags, uintptr(unsafe.Pointer(envPtr)), uintptr(unsafe.Pointer(cwd)), uintptr(unsafe.Pointer(&startup)), uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return nil, winCallError("CreateProcessW", callErr)
	}
	process := provider.adoptWindowsProcess(request, info, pseudo, inputWrite, outputRead)
	inputWrite, outputRead = 0, 0
	cleanupPipes = false
	runtime.KeepAlive(attributes)
	return process, nil
}

func createPtyPipes() (syscall.Handle, syscall.Handle, syscall.Handle, syscall.Handle, error) {
	var inputRead, inputWrite, outputRead, outputWrite syscall.Handle
	if err := syscall.CreatePipe(&inputRead, &inputWrite, nil, 0); err != nil {
		return 0, 0, 0, 0, err
	}
	if err := syscall.CreatePipe(&outputRead, &outputWrite, nil, 0); err != nil {
		return 0, 0, 0, 0, errors.Join(err, closeHandle(inputRead), closeHandle(inputWrite))
	}
	return inputRead, inputWrite, outputRead, outputWrite, nil
}

func createWindowsPseudoConsole(proc *syscall.LazyProc, request types.PtySpawnRequest, inputRead, outputWrite syscall.Handle) (uintptr, error) {
	var pseudo uintptr
	_, _, callErr := proc.Call(uintptr(uint16(request.Cols)), uintptr(uint16(request.Rows)), uintptr(inputRead), uintptr(outputWrite), 0, uintptr(unsafe.Pointer(&pseudo)))
	if pseudo == 0 {
		return 0, winCallError("CreatePseudoConsole", callErr)
	}
	return pseudo, nil
}

func closePtyChildPipeEnds(inputRead, outputWrite *syscall.Handle) error {
	if err := closeHandle(*inputRead); err != nil {
		return err
	}
	*inputRead = 0
	if err := closeHandle(*outputWrite); err != nil {
		return err
	}
	*outputWrite = 0
	return nil
}

func createPtyAttributes(kernel32 *syscall.LazyDLL, pseudo uintptr) ([]byte, uintptr, error) {
	initialize := kernel32.NewProc("InitializeProcThreadAttributeList")
	var size uintptr
	_, _, callErr := initialize.Call(0, 1, 0, uintptr(unsafe.Pointer(&size)))
	if callErr != syscall.ERROR_INSUFFICIENT_BUFFER || size == 0 {
		return nil, 0, winCallError("InitializeProcThreadAttributeList", callErr)
	}
	attributes := make([]byte, size)
	list := uintptr(unsafe.Pointer(&attributes[0]))
	ok, _, callErr := initialize.Call(list, 1, 0, uintptr(unsafe.Pointer(&size)))
	if ok == 0 {
		return nil, 0, winCallError("InitializeProcThreadAttributeList", callErr)
	}
	ok, _, callErr = kernel32.NewProc("UpdateProcThreadAttribute").Call(list, 0, procThreadAttributePseudoConsole, uintptr(unsafe.Pointer(&pseudo)), unsafe.Sizeof(pseudo), 0, 0)
	if ok == 0 {
		return nil, 0, errors.Join(winCallError("UpdateProcThreadAttribute", callErr), closeProcCall("DeleteProcThreadAttributeList", kernel32.NewProc("DeleteProcThreadAttributeList"), list))
	}
	return attributes, list, nil
}

func windowsPtyCommand(request types.PtySpawnRequest) (*uint16, []uint16, *uint16, *uint16, error) {
	application, err := syscall.UTF16PtrFromString(request.File)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	command := request.File
	for _, arg := range request.Args {
		command += " " + syscall.EscapeArg(arg)
	}
	commandLine, err := syscall.UTF16FromString(command)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	env, err := syscall.UTF16FromString(strings.Join(ptyEnvironment(request.Env), "\x00") + "\x00")
	if err != nil {
		return nil, nil, nil, nil, err
	}
	var cwd *uint16
	if request.Cwd != "" {
		cwd, err = syscall.UTF16PtrFromString(request.Cwd)
		if err != nil {
			return nil, nil, nil, nil, err
		}
	}
	return application, commandLine, &env[0], cwd, nil
}

func (provider NodePtyProvider) adoptWindowsProcess(request types.PtySpawnRequest, info processInformation, pseudo uintptr, inputWrite, outputRead syscall.Handle) *windowsPtyProcess {
	if err := syscall.CloseHandle(info.thread); err != nil {
		provider.Logger.Warn("pty.thread-close-failed", orchlog.Text("error", err.Error()))
	}
	process := &windowsPtyProcess{logger: provider.Logger, pseudoConsole: pseudo, input: os.NewFile(uintptr(inputWrite), "pty-input"), output: os.NewFile(uintptr(outputRead), "pty-output"), process: info.process, pid: int64(info.processID)}
	if request.Cols > 0 && request.Rows > 0 {
		if err := process.Resize(request.Cols, request.Rows); err != nil {
			provider.Logger.Warn("pty.resize-failed", orchlog.Text("error", err.Error()))
		}
	}
	go process.readOutput()
	go process.wait()
	return process
}

func closeProcCall(name string, proc *syscall.LazyProc, args ...uintptr) error {
	_, _, callErr := proc.Call(args...)
	if callErr == syscall.Errno(0) {
		return nil
	}
	return winCallError(name, callErr)
}

func closeHandle(handle syscall.Handle) error {
	if handle == 0 {
		return nil
	}
	return syscall.CloseHandle(handle)
}

func winCallError(name string, err error) error {
	if err == syscall.Errno(0) {
		return fmt.Errorf("%s failed", name)
	}
	return fmt.Errorf("%s: %w", name, err)
}
func (p *windowsPtyProcess) Pid() int64 { return p.pid }
func (p *windowsPtyProcess) Write(data string) error {
	_, err := p.input.Write([]byte(data))
	return err
}

// Resize answers an HRESULT: zero is success.
func (p *windowsPtyProcess) Resize(cols, rows int64) error {
	size := coord{x: int16(cols), y: int16(rows)}
	hresult, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("ResizePseudoConsole").Call(p.pseudoConsole, uintptr(*(*uint32)(unsafe.Pointer(&size))))
	if hresult != 0 {
		return fmt.Errorf("ResizePseudoConsole failed: HRESULT 0x%x", hresult)
	}
	return nil
}
func (p *windowsPtyProcess) Kill() error {
	ok, _, callErr := syscall.NewLazyDLL("kernel32.dll").NewProc("TerminateProcess").Call(uintptr(p.process), 1)
	if ok == 0 {
		return winCallError("TerminateProcess", callErr)
	}
	return nil
}
func (p *windowsPtyProcess) OnData(listener func(string))        { p.listeners.onData(listener) }
func (p *windowsPtyProcess) OnExit(listener func(types.PtyExit)) { p.listeners.onExit(listener) }

// handle lends the process's operations as a types.PtyProcess.
func (p *windowsPtyProcess) handle() *types.PtyProcess {
	return &types.PtyProcess{Pid: p.Pid, Write: p.Write, Resize: p.Resize, Kill: p.Kill, OnData: p.OnData, OnExit: p.OnExit}
}
func (p *windowsPtyProcess) readOutput() {
	buffer := make([]byte, readChunk)
	for {
		n, err := p.output.Read(buffer)
		if n > 0 {
			p.listeners.emit(buffer[:n])
		}
		if err != nil {
			return
		}
	}
}
func (p *windowsPtyProcess) wait() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	_, err := syscall.WaitForSingleObject(p.process, syscall.INFINITE)
	var code uint32
	err = errors.Join(err, syscall.GetExitCodeProcess(p.process, &code), p.input.Close(), p.output.Close(), syscall.CloseHandle(p.process))
	if closeErr := closeProcCall("ClosePseudoConsole", kernel32.NewProc("ClosePseudoConsole"), p.pseudoConsole); closeErr != nil {
		err = errors.Join(err, closeErr)
	}
	if err != nil {
		p.logger.Warn("pty.end-failed", orchlog.Text("error", err.Error()))
	}
	result := types.PtyExit{ExitCode: int64(int32(code))}
	p.listeners.finish(result)
}

var _ types.PtyProvider = NodePtyProvider{}

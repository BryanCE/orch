//go:build windows

package pty

import (
	"context"
	"errors"
	"fmt"
	"os"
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

func (provider NodePtyProvider) Spawn(ctx context.Context, request types.PtySpawnRequest) (result types.PtyProcess, err error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	createPseudoConsole := kernel32.NewProc("CreatePseudoConsole")
	closePseudoConsole := kernel32.NewProc("ClosePseudoConsole")
	initializeProcThreadAttributeList := kernel32.NewProc("InitializeProcThreadAttributeList")
	updateProcThreadAttribute := kernel32.NewProc("UpdateProcThreadAttribute")
	deleteProcThreadAttributeList := kernel32.NewProc("DeleteProcThreadAttributeList")
	createProcessW := kernel32.NewProc("CreateProcessW")
	var inputRead, inputWrite, outputRead, outputWrite syscall.Handle
	if err := syscall.CreatePipe(&inputRead, &inputWrite, nil, 0); err != nil {
		return nil, err
	}
	cleanupPipes := true
	defer func() {
		if cleanupPipes {
			err = errors.Join(err, closeHandle(inputRead), closeHandle(inputWrite), closeHandle(outputRead), closeHandle(outputWrite))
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
			closePseudoConsole.Call(pseudo)
		}
	}()
	if err := closeHandle(inputRead); err != nil {
		return nil, err
	}
	inputRead = 0
	if err := closeHandle(outputWrite); err != nil {
		return nil, err
	}
	outputWrite = 0
	var attributeBytes uintptr
	_, _, callErr = initializeProcThreadAttributeList.Call(0, 1, 0, uintptr(unsafe.Pointer(&attributeBytes)))
	if callErr != syscall.ERROR_INSUFFICIENT_BUFFER || attributeBytes == 0 {
		return nil, winCallError("InitializeProcThreadAttributeList", callErr)
	}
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
	startup := startupInfoEx{attributeList: attributeList}
	startup.startupInfo.Cb = uint32(unsafe.Sizeof(startup))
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
	env, err := syscall.UTF16FromString(strings.Join(ptyEnvironment(request.Env), "\x00") + "\x00")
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
	if err := syscall.CloseHandle(info.thread); err != nil {
		provider.Logger.Warn("pty.thread-close-failed", orchlog.Text("error", err.Error()))
	}
	process := &windowsPtyProcess{logger: provider.Logger, pseudoConsole: pseudo, input: os.NewFile(uintptr(inputWrite), "pty-input"), output: os.NewFile(uintptr(outputRead), "pty-output"), process: info.process, pid: int64(info.processID)}
	inputWrite, outputRead = 0, 0
	cleanupPipes = false
	if request.Cols > 0 && request.Rows > 0 {
		if err := process.Resize(request.Cols, request.Rows); err != nil {
			provider.Logger.Warn("pty.resize-failed", orchlog.Text("error", err.Error()))
		}
	}
	go process.readOutput()
	go process.wait()
	return process, nil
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
func (p *windowsPtyProcess) Pid() int64        { return p.pid }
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
	kernel32.NewProc("ClosePseudoConsole").Call(p.pseudoConsole)
	if err != nil {
		p.logger.Warn("pty.end-failed", orchlog.Text("error", err.Error()))
	}
	result := types.PtyExit{ExitCode: int64(int32(code))}
	p.listeners.finish(result)
}

var _ types.PtyProvider = NodePtyProvider{}
var _ types.PtyProcess = (*windowsPtyProcess)(nil)

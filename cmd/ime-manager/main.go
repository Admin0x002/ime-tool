package main

import (
	"ime-tool/pkg/keepime"
	"ime-tool/pkg/mousehover"
	"log"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	kernel32        = syscall.NewLazyDLL("kernel32.dll")
	procCreateMutex = kernel32.NewProc("CreateMutexW")
	procCloseHandle = kernel32.NewProc("CloseHandle")
)

const (
	ERROR_ALREADY_EXISTS = 183 // 互斥体已存在的错误码
	// 定义互斥体名称，确保全局唯一
	AppMutexName = "Global\\KeepIMESeparate_Monitor_Mutex_v1"
)

// setupLogging 配置日志输出到 exe同级目录/logs/monitor.log
func setupLogging() {
	exePath, err := os.Executable()
	if err != nil {
		return
	}
	exeDir := filepath.Dir(exePath)
	logDir := filepath.Join(exeDir, "logs")

	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		_ = os.Mkdir(logDir, 0755)
	}

	logFilePath := filepath.Join(logDir, "monitor.log")
	file, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}

	log.SetOutput(file)
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
}

// checkSingleInstance 检查是否已经有实例在运行
func checkSingleInstance() (uintptr, bool) {
	namePtr, _ := syscall.UTF16PtrFromString(AppMutexName)
	handle, _, err := procCreateMutex.Call(
		0,                                // 默认安全属性
		1,                                // 初始拥有者 (TRUE)
		uintptr(unsafe.Pointer(namePtr)), // 互斥体名称
	)

	if err == syscall.Errno(ERROR_ALREADY_EXISTS) {
		return handle, true
	}
	return handle, false
}

func main() {
	// 1. 初始化日志
	setupLogging()

	// 2. 检查单实例运行
	mutexHandle, alreadyRunning := checkSingleInstance()
	if alreadyRunning {
		log.Println("[提示] 程序已在运行中，本次启动终止。")
		if mutexHandle != 0 {
			procCloseHandle.Call(mutexHandle)
		}
		return
	}
	defer procCloseHandle.Call(mutexHandle)

	log.Printf("=== IME 管理工具启动 (PID: %d) ===\n", os.Getpid())

	// 3. 启动后台监控子服务 (Keep IME Separate)
	go keepime.Start()

	// 4. 启动 UI 子服务 (Mouse IME Hover)
	// 注意：UI 服务包含 Windows 消息循环，必须在主线程/阻塞当前线程运行
	mousehover.Start()
}

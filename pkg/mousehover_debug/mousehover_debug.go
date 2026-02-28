package mousehover_debug

import (
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32 = syscall.NewLazyDLL("user32.dll")
	imm32  = syscall.NewLazyDLL("imm32.dll")

	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procGetKeyboardLayout        = user32.NewProc("GetKeyboardLayout")
	procGetGUIThreadInfo         = user32.NewProc("GetGUIThreadInfo")

	procSendMessageTimeoutW    = user32.NewProc("SendMessageTimeoutW")
	procImmGetDefaultIMEWnd    = imm32.NewProc("ImmGetDefaultIMEWnd")
	procImmGetContext          = imm32.NewProc("ImmGetContext")
	procImmReleaseContext      = imm32.NewProc("ImmReleaseContext")
	procImmGetConversionStatus = imm32.NewProc("ImmGetConversionStatus")
	procImmGetOpenStatus       = imm32.NewProc("ImmGetOpenStatus")
)

type RECT struct{ Left, Top, Right, Bottom int32 }
type GUITHREADINFO struct {
	CbSize        uint32
	Flags         uint32
	HwndActive    syscall.Handle
	HwndFocus     syscall.Handle
	HwndCapture   syscall.Handle
	HwndMenuOwner syscall.Handle
	HwndMoveSize  syscall.Handle
	HwndCaret     syscall.Handle
	RcCaret       RECT
}

const (
	WM_IME_CONTROL        = 0x0283
	IMC_GETCONVERSIONMODE = 0x0001
	IMC_GETOPENSTATUS     = 0x0005
	SMTO_ABORTIFHUNG      = 0x0002
)

func main() {
	fmt.Println("=== Windows 11 输入法底层状态诊断工具 ===")
	fmt.Println("请依次进行以下操作，并观察控制台输出：")
	fmt.Println("1. 切换到【美式键盘 (ENG)】，并在编辑器里随便点一下光标。")
	fmt.Println("2. 切换到【微软拼音】，按 Shift 确保是【英文模式】，点一下光标。")
	fmt.Println("3. 保持【微软拼音】，按 Shift 切换到【中文模式】，点一下光标。")
	fmt.Println("---------------------------------------------------------")

	var lastLog string

	// 每 500ms 检测一次状态
	for {
		time.Sleep(500 * time.Millisecond)

		fgWin, _, _ := procGetForegroundWindow.Call()
		if fgWin == 0 {
			continue
		}

		var fgThread uint32
		procGetWindowThreadProcessId.Call(fgWin, uintptr(unsafe.Pointer(&fgThread)))

		var guiInfo GUITHREADINFO
		guiInfo.CbSize = uint32(unsafe.Sizeof(guiInfo))
		procGetGUIThreadInfo.Call(uintptr(fgThread), uintptr(unsafe.Pointer(&guiInfo)))

		hwndTarget := fgWin
		targetThread := fgThread
		if guiInfo.HwndFocus != 0 {
			hwndTarget = uintptr(guiInfo.HwndFocus)
			var tId uint32
			procGetWindowThreadProcessId.Call(hwndTarget, uintptr(unsafe.Pointer(&tId)))
			if tId != 0 {
				targetThread = tId
			}
		}

		// 获取键盘句柄 HKL
		kbLayout, _, _ := procGetKeyboardLayout.Call(uintptr(targetThread))
		if kbLayout == 0 && targetThread != fgThread {
			kbLayout, _, _ = procGetKeyboardLayout.Call(uintptr(fgThread))
		}

		hkl := uint32(kbLayout)
		layoutID := (hkl >> 16) & 0xFFFF
		langID := hkl & 0xFFFF

		// 获取底层 IME 状态
		openStatus, convMode := getRawIMEState(hwndTarget)
		if openStatus == -1 && hwndTarget != fgWin {
			openStatus, convMode = getRawIMEState(fgWin)
		}

		// 格式化输出 (只有当状态发生改变时才打印，防止刷屏)
		currentLog := fmt.Sprintf("HKL: %08X [Layout: %04X, Lang: %04X] | OpenStatus: %2d, ConvMode: %2d",
			hkl, layoutID, langID, openStatus, convMode)

		if currentLog != lastLog {
			fmt.Println(currentLog)
			lastLog = currentLog
		}
	}
}

// 获取最原始的 IME 状态
func getRawIMEState(hwnd uintptr) (int, int) {
	imeWnd, _, _ := procImmGetDefaultIMEWnd.Call(hwnd)
	if imeWnd != 0 {
		var openStatus uintptr
		r1, _, _ := procSendMessageTimeoutW.Call(imeWnd, WM_IME_CONTROL, IMC_GETOPENSTATUS, 0, SMTO_ABORTIFHUNG, 50, uintptr(unsafe.Pointer(&openStatus)))

		var convMode uintptr
		r2, _, _ := procSendMessageTimeoutW.Call(imeWnd, WM_IME_CONTROL, IMC_GETCONVERSIONMODE, 0, SMTO_ABORTIFHUNG, 50, uintptr(unsafe.Pointer(&convMode)))

		if r1 != 0 && r2 != 0 {
			return int(openStatus), int(convMode)
		}
	}

	imc, _, _ := procImmGetContext.Call(hwnd)
	if imc != 0 {
		isOpen, _, _ := procImmGetOpenStatus.Call(imc)
		var convMode, sentMode uint32
		procImmGetConversionStatus.Call(imc, uintptr(unsafe.Pointer(&convMode)), uintptr(unsafe.Pointer(&sentMode)))
		procImmReleaseContext.Call(hwnd, imc)
		return int(isOpen), int(convMode)
	}

	return -1, -1 // 返回 -1 代表完全没有输入法上下文 (通常是纯英文键盘)
}

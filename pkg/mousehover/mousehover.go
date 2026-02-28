package mousehover

import (
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// --- Windows API 声明 ---
var (
	user32 = syscall.NewLazyDLL("user32.dll")
	gdi32  = syscall.NewLazyDLL("gdi32.dll")
	imm32  = syscall.NewLazyDLL("imm32.dll")
)

var (
	// User32 相关的过程调用
	procGetForegroundWindow        = user32.NewProc("GetForegroundWindow")        // 获取当前活动窗口句柄
	procGetWindowThreadProcessId   = user32.NewProc("GetWindowThreadProcessId")   // 获取窗口所属线程和进程ID
	procGetKeyboardLayout          = user32.NewProc("GetKeyboardLayout")          // 获取指定线程的键盘布局
	procGetCursorPos               = user32.NewProc("GetCursorPos")               // 获取鼠标当前位置
	procGetGUIThreadInfo           = user32.NewProc("GetGUIThreadInfo")           // 获取指定线程的 GUI 信息
	procSendMessageTimeoutW        = user32.NewProc("SendMessageTimeoutW")        // 带超时的消息发送
	procCreateWindowExW            = user32.NewProc("CreateWindowExW")            // 创建扩展风格窗口
	procRegisterClassExW           = user32.NewProc("RegisterClassExW")           // 注册窗口类
	procDefWindowProcW             = user32.NewProc("DefWindowProcW")             // 默认窗口过程
	procShowWindow                 = user32.NewProc("ShowWindow")                 // 显示/隐藏窗口
	procUpdateWindow               = user32.NewProc("UpdateWindow")               // 立即更新窗口重绘
	procSetWindowPos               = user32.NewProc("SetWindowPos")               // 设置窗口位置和层级
	procGetMessageW                = user32.NewProc("GetMessageW")                // 从消息队列获取消息
	procDispatchMessageW           = user32.NewProc("DispatchMessageW")           // 分发消息到窗口过程
	procTranslateMessage           = user32.NewProc("TranslateMessage")           // 转换虚拟键消息
	procInvalidateRect             = user32.NewProc("InvalidateRect")             // 标记窗口区域为无效，触发重绘
	procSetLayeredWindowAttributes = user32.NewProc("SetLayeredWindowAttributes") // 设置分层窗口属性（如透明色）
	procBeginPaint                 = user32.NewProc("BeginPaint")                 // 开始绘图准备
	procEndPaint                   = user32.NewProc("EndPaint")                   // 结束绘图
	procFillRect                   = user32.NewProc("FillRect")                   // 填充矩形区域
	procSetTimer                   = user32.NewProc("SetTimer")                   // 创建定时器
	procKillTimer                  = user32.NewProc("KillTimer")                  // 销毁定时器

	// GDI32 相关的过程调用（绘图相关）
	procCreateFontW      = gdi32.NewProc("CreateFontW")      // 创建逻辑字体
	procSetTextColor     = gdi32.NewProc("SetTextColor")     // 设置文本颜色
	procSetBkMode        = gdi32.NewProc("SetBkMode")        // 设置背景模式（透明/不透明）
	procSelectObject     = gdi32.NewProc("SelectObject")     // 将对象选入设备上下文
	procDeleteObject     = gdi32.NewProc("DeleteObject")     // 删除图形对象，释放资源
	procTextOutW         = gdi32.NewProc("TextOutW")         // 在指定位置绘制文本
	procCreateSolidBrush = gdi32.NewProc("CreateSolidBrush") // 创建实心画刷

	// IMM32 相关的过程调用（输入法相关）
	procImmGetDefaultIMEWnd    = imm32.NewProc("ImmGetDefaultIMEWnd")    // 获取窗口的默认 IME 窗口句柄
	procImmGetContext          = imm32.NewProc("ImmGetContext")          // 获取输入法上下文 (HIMC)
	procImmReleaseContext      = imm32.NewProc("ImmReleaseContext")      // 释放输入法上下文
	procImmGetConversionStatus = imm32.NewProc("ImmGetConversionStatus") // 获取转换状态（中英、半角全角等）
	procImmGetOpenStatus       = imm32.NewProc("ImmGetOpenStatus")       // 获取输入法开启状态
)

const (
	// 窗口风格常量
	WS_POPUP         = 0x80000000 // 弹出窗口
	WS_EX_TOPMOST    = 0x00000008 // 总在最前
	WS_EX_TOOLWINDOW = 0x00000080 // 工具窗口（不在任务栏显示）
	WS_EX_NOACTIVATE = 0x08000000 // 不激活窗口（点击时不抢占焦点）
	WS_EX_LAYERED    = 0x00080000 // 分层窗口（支持透明）

	// 显示状态常量
	SW_SHOWNOACTIVATE = 4 // 以不激活状态显示
	SW_HIDE           = 0 // 隐藏

	// 窗口消息常量
	WM_PAINT   = 0x000F // 重绘消息
	WM_TIMER   = 0x0113 // 定时器消息
	WM_DESTROY = 0x0002 // 销毁消息

	LWA_COLORKEY = 0x00000001 // 使用透明色标识

	// IME 控制消息
	WM_IME_CONTROL        = 0x0283 // IME 控制消息
	IMC_GETCONVERSIONMODE = 0x0001 // 获取转换模式
	IMC_GETOPENSTATUS     = 0x0005 // 获取开启状态
	SMTO_ABORTIFHUNG      = 0x0002 // 如果目标线程挂起则放弃
	IME_CMODE_NATIVE      = 0x0001 // 原生转换模式（通常代表中文模式）

	ANTIALIASED_QUALITY = 4 // 抗锯齿字体质量

	// 颜色定义 (BGR 格式)
	COLOR_KEY     = 0x00FF00FF // 透明色（品红）
	COLOR_TEXT_CN = 0x000000FF // 红色（中文提示）
	COLOR_TEXT_EN = 0x0000AA00 // 绿色（英文提示）
)

// Windows 数据结构定义
type POINT struct{ X, Y int32 }                    // 坐标点
type RECT struct{ Left, Top, Right, Bottom int32 } // 矩形区域
type PAINTSTRUCT struct {                          // 绘图结构
	Hdc         syscall.Handle
	Erase       int32
	RcPaint     RECT
	Restore     int32
	IncUpdate   int32
	RgbReserved [32]byte
}
type MSG struct { // 消息结构
	Hwnd    syscall.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}
type WNDCLASSEX struct { // 窗口类扩展结构
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   syscall.Handle
	Icon       syscall.Handle
	Cursor     syscall.Handle
	Background syscall.Handle
	MenuName   *uint16
	ClassName  *uint16
	IconSm     syscall.Handle
}
type GUITHREADINFO struct { // GUI 线程信息结构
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

var (
	hwndIndicator syscall.Handle // 指示器窗口句柄

	lastMouseX, lastMouseY int32     // 上次鼠标位置
	lastMoveTime           time.Time // 上次移动时间

	isVisible    bool   = false         // 当前是否显示
	shouldShow   bool   = false         // 逻辑上是否应该显示
	currentText  string = "中"           // 当前显示的文本
	currentColor uint32 = COLOR_TEXT_CN // 当前显示的颜色
	nextText     string = "中"           // 预备显示的文本
	nextColor    uint32 = COLOR_TEXT_CN // 预备显示的颜色
	tickCount    int    = 0             // 轮询计数器，用于降低 IME 检查频率
)

// Start 启动鼠标悬停 IME 提示指示器
func Start() {
	// 锁定操作系统线程，因为 UI 操作必须在主线程/固定线程中进行
	runtime.LockOSThread()

	className, _ := syscall.UTF16PtrFromString("GoIMEMouseHover")
	hInstance := syscall.Handle(0)

	// 1. 注册窗口类
	wc := WNDCLASSEX{
		Size:      uint32(unsafe.Sizeof(WNDCLASSEX{})),
		WndProc:   syscall.NewCallback(wndProc),
		Instance:  hInstance,
		ClassName: className,
	}
	procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	// 2. 创建指示器窗口（透明、总在最前、不获取焦点）
	hwnd, _, _ := procCreateWindowExW.Call(
		uintptr(WS_EX_TOPMOST|WS_EX_TOOLWINDOW|WS_EX_NOACTIVATE|WS_EX_LAYERED),
		uintptr(unsafe.Pointer(className)),
		0, uintptr(WS_POPUP),
		0, 0, 30, 30, // 初始大小 30x30
		0, 0, uintptr(hInstance), 0,
	)
	hwndIndicator = syscall.Handle(hwnd)

	// 设置透明色，实现异形/透明背景
	procSetLayeredWindowAttributes.Call(hwnd, uintptr(COLOR_KEY), 0, uintptr(LWA_COLORKEY))

	// 3. 设置高频定时器（20ms）检查鼠标和 IME 状态
	procSetTimer.Call(uintptr(hwnd), 1, 20, 0)

	// 4. 标准 Windows 消息循环
	var msg MSG
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if ret == 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
}

// 窗口回调函数
func wndProc(hwnd syscall.Handle, msg uint32, wParam, lParam uintptr) uintptr {
	switch msg {
	case WM_TIMER:
		handleTimerUpdate() // 定时处理逻辑
		return 0

	case WM_PAINT:
		// 绘制提示文字
		var ps PAINTSTRUCT
		hdc, _, _ := procBeginPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))

		// 填充背景透明色
		brush, _, _ := procCreateSolidBrush.Call(uintptr(COLOR_KEY))
		rect := RECT{0, 0, 30, 30}
		procFillRect.Call(hdc, uintptr(unsafe.Pointer(&rect)), brush)
		procDeleteObject.Call(brush)

		// 设置文本属性
		procSetBkMode.Call(hdc, 1) // 透明背景模式
		procSetTextColor.Call(hdc, uintptr(currentColor))

		// 创建并选用字体 ("Microsoft YaHei UI")
		fontName, _ := syscall.UTF16PtrFromString("华文行楷")
		hFont, _, _ := procCreateFontW.Call(
			20, 0, 0, 0, 400, // 字体高度22 (行楷字通常稍大一点更好看), 正常粗细 400
			0, 0, 0, 134, 0, 0,
			ANTIALIASED_QUALITY, 0, uintptr(unsafe.Pointer(fontName)),
		)
		oldFont, _, _ := procSelectObject.Call(hdc, hFont)

		// 绘制文本内容
		textPtr, _ := syscall.UTF16PtrFromString(currentText)
		procTextOutW.Call(hdc, 2, 2, uintptr(unsafe.Pointer(textPtr)), uintptr(len(currentText)))

		// 清理资源
		procSelectObject.Call(hdc, oldFont)
		procDeleteObject.Call(hFont)
		procEndPaint.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&ps)))
		return 0

	case WM_DESTROY:
		procKillTimer.Call(uintptr(hwnd), 1)
		return 0
	}
	res, _, _ := procDefWindowProcW.Call(uintptr(hwnd), uintptr(msg), wParam, lParam)
	return res
}

// 定时器处理逻辑：判断鼠标位置和 IME 状态
func handleTimerUpdate() {
	var pt POINT
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))

	// 1. 如果鼠标在移动，立刻隐藏指示器（避免干扰用户操作）
	if pt.X != lastMouseX || pt.Y != lastMouseY {
		lastMouseX = pt.X
		lastMouseY = pt.Y
		lastMoveTime = time.Now()

		if isVisible {
			procShowWindow.Call(uintptr(hwndIndicator), uintptr(SW_HIDE))
			isVisible = false
		}
		return
	}

	// 2. 如果鼠标静止超过 100ms，开始准备显示
	if time.Since(lastMoveTime).Milliseconds() > 100 {

		// 降低 IME 检查频率，每 60ms (20ms * 3) 检查一次，减少性能消耗
		tickCount++
		if tickCount%3 == 0 {
			checkIMEState()
		}

		if !shouldShow {
			// 如果逻辑判断不该显示（如纯英文环境），则隐藏
			if isVisible {
				procShowWindow.Call(uintptr(hwndIndicator), uintptr(SW_HIDE))
				isVisible = false
			}
		} else {
			stateChanged := false
			// 检查文本或颜色是否发生变化，若变化则需要重绘
			if currentText != nextText || currentColor != nextColor {
				currentText = nextText
				currentColor = nextColor
				stateChanged = true
			}

			// 如果当前未显示，则移动到鼠标右下方并显示
			if !isVisible {
				offsetX, offsetY := int32(8), int32(8) // 状态提示的偏移量 避免挡住光标 减小 offsetY，让提示框更靠近鼠标光标
				procSetWindowPos.Call(
					uintptr(hwndIndicator), 0,
					uintptr(pt.X+offsetX), uintptr(pt.Y+offsetY),
					0, 0, 0x0010|0x0001|0x0004, // SWP_NOZORDER | SWP_NOSIZE | SWP_NOACTIVATE
				)
				procShowWindow.Call(uintptr(hwndIndicator), uintptr(SW_SHOWNOACTIVATE))
				isVisible = true
				stateChanged = true
			}

			// 如果状态改变（文字更新），强制重绘
			if stateChanged {
				procInvalidateRect.Call(uintptr(hwndIndicator), 0, 0)
				procUpdateWindow.Call(uintptr(hwndIndicator))
			}
		}
	}
}

// 核心状态检测：通过活动窗口和键盘布局判断当前输入法状态
func checkIMEState() {
	fgWin, _, _ := procGetForegroundWindow.Call()
	if fgWin == 0 {
		shouldShow = false
		return
	}

	// 获取活动窗口的线程 ID
	fgThread, _, _ := procGetWindowThreadProcessId.Call(fgWin, 0)

	var guiInfo GUITHREADINFO
	guiInfo.CbSize = uint32(unsafe.Sizeof(guiInfo))
	procGetGUIThreadInfo.Call(fgThread, uintptr(unsafe.Pointer(&guiInfo)))

	hwndTarget := fgWin
	targetThread := fgThread

	// 如果有聚焦的控件（如文本框），以控件为准
	if guiInfo.HwndFocus != 0 {
		hwndTarget = uintptr(guiInfo.HwndFocus)
		tId, _, _ := procGetWindowThreadProcessId.Call(hwndTarget, 0)
		if tId != 0 {
			targetThread = uintptr(tId)
		}
	}

	// 获取键盘布局 (HKL)
	kbLayout, _, _ := procGetKeyboardLayout.Call(targetThread)
	if kbLayout == 0 && targetThread != fgThread {
		kbLayout, _, _ = procGetKeyboardLayout.Call(fgThread)
	}

	hkl := uint32(kbLayout)
	layoutID := (hkl >> 16) & 0xFFFF // 物理布局 ID
	langID := hkl & 0xFFFF           // 语言 ID
	primaryLang := langID & 0x03FF   // 主语言标识

	// 规则 1：如果是纯美式键盘布局 (0x0409) 或主语言为英语 (0x09)，则不显示指示器
	if layoutID == 0x0409 || primaryLang == 0x09 {
		shouldShow = false
		return
	}

	// 规则 2：非英文布局下，深度检查 IME 状态（中/英模式）
	hasContext, isChinese := getIMEState(hwndTarget)
	if !hasContext && hwndTarget != fgWin {
		hasContext, isChinese = getIMEState(fgWin)
	}

	if hasContext {
		shouldShow = true
		if isChinese {
			nextText = "中"
			nextColor = uint32(COLOR_TEXT_CN)
		} else {
			nextText = "英"
			nextColor = uint32(COLOR_TEXT_EN)
		}
	} else {
		// 中文布局下的默认兜底：显示为“中”
		shouldShow = true
		nextText = "中"
		nextColor = uint32(COLOR_TEXT_CN)
	}
}

// 获取具体窗口的 IME 开启状态和中英转换模式
func getIMEState(hwnd uintptr) (hasContext bool, isChinese bool) {
	// 方法 A：通过发送消息给默认 IME 窗口（适用于大多数现代应用）
	imeWnd, _, _ := procImmGetDefaultIMEWnd.Call(hwnd)
	if imeWnd != 0 {
		var openStatus uintptr
		// 检查是否开启
		r1, _, _ := procSendMessageTimeoutW.Call(imeWnd, WM_IME_CONTROL, IMC_GETOPENSTATUS, 0, SMTO_ABORTIFHUNG, 50, uintptr(unsafe.Pointer(&openStatus)))
		if r1 != 0 && openStatus == 0 {
			return true, false // 开启了但处于英文状态（关闭状态）
		}

		var convMode uintptr
		// 检查转换模式
		r2, _, _ := procSendMessageTimeoutW.Call(imeWnd, WM_IME_CONTROL, IMC_GETCONVERSIONMODE, 0, SMTO_ABORTIFHUNG, 50, uintptr(unsafe.Pointer(&convMode)))
		if r2 != 0 {
			// 检查是否包含原生模式（中文模式）
			isChinese = (uint32(convMode) & IME_CMODE_NATIVE) != 0
			return true, isChinese
		}
	}

	// 方法 B：通过 ImmGetContext 直接获取上下文（适用于传统 Win32 应用）
	imc, _, _ := procImmGetContext.Call(hwnd)
	if imc != 0 {
		isOpen, _, _ := procImmGetOpenStatus.Call(imc)
		if isOpen == 0 {
			procImmReleaseContext.Call(hwnd, imc)
			return true, false
		}

		var convMode, sentMode uint32
		procImmGetConversionStatus.Call(imc, uintptr(unsafe.Pointer(&convMode)), uintptr(unsafe.Pointer(&sentMode)))
		procImmReleaseContext.Call(hwnd, imc)

		isChinese = (convMode & IME_CMODE_NATIVE) != 0
		return true, isChinese
	}

	return false, false
}

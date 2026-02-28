package keepime

import (
	"log"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32                   = syscall.NewLazyDLL("user32.dll")
	procSystemParametersInfo = user32.NewProc("SystemParametersInfoW")
)

const (
	// 定义 Windows API 常量
	// SPI_GETTHREADLOCALINPUTSETTINGS: 检查是否允许每个窗口使用不同输入法
	SPI_GETTHREADLOCALINPUTSETTINGS = 0x104E
	// SPI_SETTHREADLOCALINPUTSETTINGS: 设置该功能
	SPI_SETTHREADLOCALINPUTSETTINGS = 0x104F

	// 通知标志：更新注册表文件 + 发送更改消息
	SPIF_UPDATEINIFILE = 0x01
	SPIF_SENDCHANGE    = 0x02
)

// systemParametersInfo 封装 Windows API
func systemParametersInfo(action uint32, uiParam uint32, pvParam unsafe.Pointer, fWinIni uint32) error {
	ret, _, err := procSystemParametersInfo.Call(
		uintptr(action),
		uintptr(uiParam),
		uintptr(pvParam),
		uintptr(fWinIni),
	)
	if ret == 0 {
		return err
	}
	return nil
}

// CheckAndFix 核心逻辑
func CheckAndFix() {
	var isEnabled int32 // Windows BOOL 是 int32
	// 获取当前状态
	err := systemParametersInfo(SPI_GETTHREADLOCALINPUTSETTINGS, 0, unsafe.Pointer(&isEnabled), 0)
	if err != nil {
		log.Printf("[错误] 读取设置失败: %v\n", err)
		return
	}

	// 如果 isEnabled 为 0 (FALSE)，说明功能被关闭了
	if isEnabled == 0 {
		log.Println("[警告] 检测到 '允许我为每个应用窗口使用不同的输入法' 被关闭，正在修复...")

		newValue := int32(1) // TRUE
		// 强制开启
		err := systemParametersInfo(
			SPI_SETTHREADLOCALINPUTSETTINGS,
			0,
			unsafe.Pointer(&newValue),
			SPIF_UPDATEINIFILE|SPIF_SENDCHANGE,
		)
		if err != nil {
			log.Printf("[失败] 修复失败: %v\n", err)
		} else {
			log.Println("[成功] 已重新开启该功能。")
		}
	}
}

// Start 启动监控服务
func Start() {
	log.Println("[信息] 启动 IME 隔离状态监控子服务...")
	CheckAndFix() // 立即检查一次

	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		CheckAndFix()
	}
}

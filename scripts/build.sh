#!/bin/bash
echo "=== IME Manager 构建脚本 ==="

# 创建输出目录
mkdir -p bin

# 清理之前的构建
rm -f bin/*.exe

# 构建无控制台窗口版本
echo "正在构建无控制台版本..."
go build -ldflags "-H=windowsgui" -o bin/ime-manager.exe ./cmd/ime-manager

# 检查构建结果
if [ -f "bin/ime-manager.exe" ]; then
    echo "✓ 构建成功！"
    echo "可执行文件位置: bin/ime-manager.exe"
    ls -la bin/ime-manager.exe
else
    echo "✗ 构建失败！"
    exit 1
fi
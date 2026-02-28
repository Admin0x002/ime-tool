@echo off
echo ==============================
echo    IME Manager Build Script
echo ==============================
echo.

:: Create output directory
if not exist "bin" mkdir bin

:: Clean previous builds
del /Q bin\*.exe 2>nul

echo [1/3] Cleaning old files...
timeout /t 1 /nobreak >nul

echo [2/3] Building console-free version...
go build -ldflags "-H=windowsgui" -o bin\ime-manager.exe .\cmd\ime-manager

echo [3/3] Checking build result...
if exist "bin\ime-manager.exe" (
    echo.
    echo ^> Build Success!
    echo File location: %cd%\bin\ime-manager.exe
    echo.
    dir bin\ime-manager.exe | findstr ime-manager
) else (
    echo.
    echo ^> Build Failed!
    echo Please check Go environment and source code.
    pause
    exit /b 1
)

echo.
echo Build completed!
pause
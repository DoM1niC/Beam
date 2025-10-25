@echo off
echo Building Beam Platform...
echo.

echo [1/2] Building Server...
cd server
go build -o beam-server.exe
if %errorlevel% neq 0 (
    echo Server build failed!
    exit /b %errorlevel%
)
echo Server built successfully!
echo.

echo [2/2] Building Client...
cd ..\client
go build -ldflags="-H windowsgui" -o beam-client.exe
if %errorlevel% neq 0 (
    echo Client build failed!
    exit /b %errorlevel%
)
echo Client built successfully!
echo.

cd ..
echo ========================================
echo Build completed successfully!
echo ========================================
echo.
echo Server executable: server\beam-server.exe
echo Client executable: client\beam-client.exe
echo.
echo To run:
echo   Server: cd server ^&^& beam-server.exe
echo   Client: cd client ^&^& beam-client.exe
echo.
pause

@echo off
cd /d "%~dp0"

:: Strip trailing backslash from %~dp0 — CommandLineToArgvW eats \" as escaped quote
set "LUMA_ROOT=%~dp0"
set "LUMA_ROOT=%LUMA_ROOT:~0,-1%"
:: Start services in same console (hidden via VBS means no visible window)
start /B bin\apache\bin\httpd.exe -d "%~dp0bin\apache" -C "Define ROOT_DIR %LUMA_ROOT%"
start /B cmd /c "bin\mysql\current\bin\mysqld.exe --defaults-file="%~dp0bin\mysql\current\my.ini" --datadir="%~dp0bin\mysql\current\data" 2>nul"

:: Check if running interactively (double-click) vs hidden (VBS)
>nul 2>&1 timeout /t 0 && (
	echo Apache + MySQL started.
	echo.
	echo Open http://localhost/ in your browser.
	echo Press any key to stop services...
	echo.
	pause >nul

	echo Stopping...
	taskkill /F /IM httpd.exe /T 2>nul
	bin\mysql\current\bin\mysqladmin.exe -u root shutdown 2>nul
	echo Done.
	pause
)
:: Hidden mode: services stay running, exit silently.

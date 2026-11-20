@echo off
setlocal

cd /d "D:\Go under Gaurav  Sir\Go"

if errorlevel 1 (
    echo ERROR: Go folder not found!
    pause
    exit /b 1
)

echo.
echo ===== GO PRACTICE =====
echo.

git rev-parse --is-inside-work-tree >nul 2>&1
if errorlevel 1 (
    echo ERROR: This is not a Git repository!
    pause
    exit /b 1
)

git add .
if errorlevel 1 goto error

git diff --cached --quiet
set "DIFF_RESULT=%ERRORLEVEL%"

if "%DIFF_RESULT%"=="0" (
    echo No changes to push.
    pause
    exit /b 0
)

if not "%DIFF_RESULT%"=="1" goto error

git commit -m "Daily Go practice"
if errorlevel 1 goto error

git push
if errorlevel 1 goto error

echo.
echo ===== GO PUSH COMPLETE =====
pause
exit /b 0

:error
echo.
echo ===== ERROR: GO PUSH FAILED =====
echo Please check the Git error above.
pause
exit /b 1
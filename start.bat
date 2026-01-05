@echo off
echo ========================================
echo 🚀 Запуск Alpha Strike Server
echo 📅 Дата: %date% %time%
echo 📂 Директория: %cd%
echo 🌐 Порт: 8121
echo ========================================

REM Проверяем установлен ли Go
where go >nul 2>nul
if %errorlevel% neq 0 (
    echo ❌ ОШИБКА: Go не установлен или не добавлен в PATH
    echo 📝 Скачайте Go: https://golang.org/dl/
    echo 💡 После установки перезапустите консоль
    pause
    exit /b 1
)

REM Проверяем версию Go
for /f "tokens=3" %%i in ('go version') do set "go_version=%%i"
echo ✅ Установлен Go версии: %go_version%

REM Создаем папки если их нет
if not exist data mkdir data
if not exist static mkdir static

REM Проверяем наличие HTML файла
if not exist "static\index.html" (
    echo ⚠️  Внимание: static\index.html не найден
    echo 📝 Скопируйте ваш HTML файл в папку static\
    echo 💡 Или создайте простой тестовый файл:
    echo     echo ^<html^>^<body^>^<h1^>Alpha Strike^</h1^>^</body^>^</html^> ^> static\index.html
    echo.
    
    REM Предлагаем создать тестовый файл
    set /p create="Создать тестовый index.html? (y/n): "
    if /i "%create%"=="y" (
        echo ^<html^>^<body^>^<h1^>Alpha Strike Server^</h1^>^<p^>Работает!^</p^>^</body^>^</html^> > static\index.html
        echo ✅ Создан тестовый index.html
    ) else (
        echo ❌ Сервер не может запуститься без index.html
        pause
        exit /b 1
    )
)

REM Проверяем зависимости Go модуля
echo.
echo 🔍 Проверка зависимостей...
call go mod download
if %errorlevel% neq 0 (
    echo ❌ Ошибка загрузки зависимостей
    pause
    exit /b 1
)

REM Инициализируем модуль если go.mod отсутствует
if not exist go.mod (
    echo 📦 Инициализация Go модуля...
    call go mod init alpha-strike
)

REM Собираем проект
echo.
echo ⚙️  Сборка проекта...
call go build -o alpha-strike.exe .
if %errorlevel% neq 0 (
    echo ❌ Ошибка сборки проекта
    echo 📝 Проверьте:
    echo   - Установлен ли Go правильно
    echo   - Нет ли синтаксических ошибок в main.go
    echo   - Достаточно ли прав для записи
    pause
    exit /b 1
)

echo.
echo ✅ Проект успешно собран!

REM Запускаем сервер
echo.
echo 🌐 Запуск сервера на порту 8121...
echo 📌 Для остановки нажмите Ctrl+C
echo.
echo ========================================
echo ⚡ Alpha Strike Server запущен!
echo 🔗 Откройте браузер: http://localhost:8121
echo 📊 API доступен по: http://localhost:8121/api/state
echo 💾 Автосохранение каждые 5 минут
echo ========================================
echo.

REM Запускаем сервер
alpha-strike.exe

REM Пауза после завершения сервера
echo.
echo ⏹️  Сервер остановлен
echo 📅 Дата остановки: %date% %time%
pause
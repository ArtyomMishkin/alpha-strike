#!/bin/bash

echo "🚀 Запуск Alpha Strike Server..."
echo "📅 Дата: $(date)"
echo "📂 Директория: $(pwd)"

# Создаем папки если их нет
mkdir -p data
mkdir -p static

# Проверяем зависимости
echo "🔍 Проверка зависимостей..."
go mod tidy

# Собираем проект
echo "⚙️  Сборка проекта..."
go build -o alpha-strike .

# Проверяем наличие статических файлов
if [ ! -f "static/index.html" ]; then
    echo "⚠️  Предупреждение: static/index.html не найден"
    echo "📝 Создайте HTML файл или скопируйте его в папку static/"
fi

# Запускаем сервер
echo "✅ Запуск сервера..."
./alpha-strike
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

// Структуры данных
type GameState struct {
	Planets     []Planet            `json:"planets"`
	WarRecords  []WarRecord         `json:"warRecords"`
	Players     []Player            `json:"players"`
	PlayerStats map[int]PlayerStats `json:"playerStats"`
	LastSaved   time.Time           `json:"lastSaved"`
}

type Planet struct {
	Name               string    `json:"name"`
	X                  int       `json:"x"`
	Y                  int       `json:"y"`
	Faction            string    `json:"faction"`
	FactionColor       string    `json:"factionColor"`
	FactionName        string    `json:"factionName"`
	Balance            int       `json:"balance"`
	IsBorderPlanet     bool      `json:"isBorderPlanet"`
	Missions           []Mission `json:"missions"`
	IsNeutral          bool      `json:"isNeutral"`
	OriginalFaction    string    `json:"originalFaction"`
	CurrentFactionName string    `json:"currentFactionName"`
}

type Mission struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

type WarRecord struct {
	ID          string    `json:"id"`
	Timestamp   time.Time `json:"timestamp"`
	Type        string    `json:"type"`
	Planet      string    `json:"planet"`
	UserID      int       `json:"userId"`
	UserName    string    `json:"userName"`
	UserRank    string    `json:"userRank"`
	UserFaction string    `json:"userFaction"`
	Details     string    `json:"details"`
}

type Player struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Rank    string `json:"rank"`
	Faction string `json:"faction"`
}

type PlayerStats struct {
	Victories    int       `json:"victories"`
	Defeats      int       `json:"defeats"`
	Draws        int       `json:"draws"`
	TotalGames   int       `json:"totalGames"`
	LastActivity time.Time `json:"lastActivity"`
	LastGame     LastGame  `json:"lastGame"`
}

type LastGame struct {
	Date    time.Time `json:"date"`
	Planet  string    `json:"planet"`
	Result  string    `json:"result"`
	Points  int       `json:"points"`
	Mission string    `json:"mission"`
}

var (
	gameState = &GameState{
		Planets:     make([]Planet, 0),
		WarRecords:  make([]WarRecord, 0),
		Players:     make([]Player, 0),
		PlayerStats: make(map[int]PlayerStats),
		LastSaved:   time.Now(),
	}
	stateFile = "data/game_state.json"
	mu        sync.RWMutex
)

func main() {
	fmt.Println("🚀 Alpha Strike Server запускается...")
	fmt.Println("🌐 Порт: 8121")
	fmt.Println("📂 Текущая директория:", getCurrentDir())

	// Создаем необходимые директории
	createDirs()

	// Загрузка данных
	loadGameState()

	// Настройка маршрутов
	setupRoutes()

	// Автосохранение
	go autoSave()

	// Запуск сервера
	port := getEnv("PORT", "8121")
	fmt.Printf("✅ Сервер запущен: http://localhost:%s\n", port)
	fmt.Println("📁 Статические файлы из: static/")

	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func setupRoutes() {
	// Основной маршрут
	http.HandleFunc("/", serveIndex)

	// API маршруты
	http.HandleFunc("/api/state", getState)
	http.HandleFunc("/api/save", saveState)
	http.HandleFunc("/api/complete-mission", completeMission)
	http.HandleFunc("/api/change-faction", changeFaction)
	http.HandleFunc("/api/reset", resetGame)
	http.HandleFunc("/api/export", exportData)
	http.HandleFunc("/api/import", importData)
	http.HandleFunc("/api/add-player", addPlayer)       // <- НОВЫЙ ЭНДПОИНТ
	http.HandleFunc("/api/remove-player", removePlayer) // <- ЕЩЕ ОДИН НОВЫЙ ЭНДПОИНТ

	// Статические файлы
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
}

// НОВАЯ ФУНКЦИЯ: Добавление игрока
func addPlayer(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Name    string `json:"name"`
		Rank    string `json:"rank"`
		Faction string `json:"faction"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный формат запроса", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	// Генерируем новый ID
	newID := 1
	for _, player := range gameState.Players {
		if player.ID >= newID {
			newID = player.ID + 1
		}
	}

	// Создаем нового игрока
	newPlayer := Player{
		ID:      newID,
		Name:    req.Name,
		Rank:    req.Rank,
		Faction: req.Faction,
	}

	// Добавляем в список
	gameState.Players = append(gameState.Players, newPlayer)

	// Создаем статистику для нового игрока
	gameState.PlayerStats[newID] = PlayerStats{
		Victories:    0,
		Defeats:      0,
		Draws:        0,
		TotalGames:   0,
		LastActivity: time.Now(),
		LastGame:     LastGame{},
	}

	// Записываем в историю
	record := WarRecord{
		ID:          fmt.Sprintf("%d", time.Now().UnixNano()),
		Timestamp:   time.Now(),
		Type:        "PLAYER_ADDED",
		Planet:      "Система",
		UserID:      0,
		UserName:    "Система",
		UserRank:    "Администратор",
		UserFaction: "system",
		Details: fmt.Sprintf("Добавлен новый игрок: %s (%s), фракция: %s",
			req.Name, req.Rank, getFactionName(req.Faction)),
	}

	gameState.WarRecords = append(gameState.WarRecords, record)
	gameState.LastSaved = time.Now()

	// Сохраняем изменения
	saveGameState()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"player":  newPlayer,
		"message": "Игрок успешно добавлен",
	})
}

// НОВАЯ ФУНКЦИЯ: Удаление игрока
func removePlayer(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		PlayerID int `json:"playerId"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный формат запроса", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	// Ищем игрока
	playerIndex := -1
	var playerName string
	for i, player := range gameState.Players {
		if player.ID == req.PlayerID {
			playerIndex = i
			playerName = player.Name
			break
		}
	}

	if playerIndex == -1 {
		http.Error(w, "Игрок не найден", http.StatusNotFound)
		return
	}

	// Удаляем игрока из списка
	gameState.Players = append(gameState.Players[:playerIndex], gameState.Players[playerIndex+1:]...)

	// Удаляем статистику игрока
	delete(gameState.PlayerStats, req.PlayerID)

	// Записываем в историю
	record := WarRecord{
		ID:          fmt.Sprintf("%d", time.Now().UnixNano()),
		Timestamp:   time.Now(),
		Type:        "PLAYER_REMOVED",
		Planet:      "Система",
		UserID:      0,
		UserName:    "Система",
		UserRank:    "Администратор",
		UserFaction: "system",
		Details:     fmt.Sprintf("Удален игрок: %s (ID: %d)", playerName, req.PlayerID),
	}

	gameState.WarRecords = append(gameState.WarRecords, record)
	gameState.LastSaved = time.Now()

	// Сохраняем изменения
	saveGameState()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Игрок %s успешно удален", playerName),
	})
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "static/index.html")
}

func getState(w http.ResponseWriter, r *http.Request) {
	mu.RLock()
	defer mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	json.NewEncoder(w).Encode(gameState)
}

func saveState(w http.ResponseWriter, r *http.Request) {
	if err := saveGameState(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":   true,
		"message":   "Данные сохранены",
		"lastSaved": gameState.LastSaved,
	})
}

func completeMission(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		PlanetName   string `json:"planetName"`
		MissionIndex int    `json:"missionIndex"`
		Participants []struct {
			ID      int    `json:"id"`
			Faction string `json:"faction"`
		} `json:"participants"`
		Points         int    `json:"points"`
		WinningFaction string `json:"winningFaction"`
		Description    string `json:"description"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный формат запроса", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	// Находим планету
	planetIndex := -1
	for i, p := range gameState.Planets {
		if p.Name == req.PlanetName {
			planetIndex = i
			break
		}
	}

	if planetIndex == -1 {
		http.Error(w, "Планета не найдена", http.StatusNotFound)
		return
	}

	planet := &gameState.Planets[planetIndex]

	// Проверяем миссию
	if len(planet.Missions) <= req.MissionIndex {
		http.Error(w, "Миссия не найдена", http.StatusNotFound)
		return
	}

	// Обновляем баланс
	attackerFaction := getAttackerFaction(planet.Faction)
	if req.WinningFaction == planet.Faction {
		// Защитники выиграли
		planet.Balance = max(0, planet.Balance-req.Points)
	} else if req.WinningFaction == attackerFaction {
		// Атакующие выиграли
		planet.Balance = min(500, planet.Balance+req.Points)

		// Проверяем захват
		if planet.Balance >= 500 {
			planet.Faction = attackerFaction
			planet.Balance = 0
			planet.FactionColor = getFactionColor(attackerFaction)
			planet.FactionName = getFactionName(attackerFaction)
			planet.CurrentFactionName = getFactionName(attackerFaction)
			planet.IsNeutral = false
			planet.Missions = generateMissions(3)
		}
	}

	// Удаляем выполненную миссию
	completedMission := planet.Missions[req.MissionIndex]
	planet.Missions = append(planet.Missions[:req.MissionIndex],
		planet.Missions[req.MissionIndex+1:]...)

	// Добавляем новую миссию если есть место
	if planet.IsBorderPlanet && len(planet.Missions) < 3 {
		planet.Missions = append(planet.Missions, Mission{
			Name:   getRandomMission(),
			Status: "active",
		})
	}

	// Обновляем статистику игроков
	for _, participant := range req.Participants {
		stats := gameState.PlayerStats[participant.ID]
		stats.TotalGames++
		stats.LastActivity = time.Now()

		result := "DEFEAT"
		if participant.Faction == req.WinningFaction {
			stats.Victories++
			result = "VICTORY"
		} else {
			stats.Defeats++
		}

		stats.LastGame = LastGame{
			Date:    time.Now(),
			Planet:  req.PlanetName,
			Result:  result,
			Points:  req.Points,
			Mission: completedMission.Name,
		}

		gameState.PlayerStats[participant.ID] = stats
	}

	// Записываем в историю
	record := WarRecord{
		ID:          fmt.Sprintf("%d", time.Now().UnixNano()),
		Timestamp:   time.Now(),
		Type:        "MISSION_COMPLETE",
		Planet:      req.PlanetName,
		UserID:      req.Participants[0].ID,
		UserName:    "Игрок " + fmt.Sprint(req.Participants[0].ID),
		UserRank:    "Участник",
		UserFaction: req.Participants[0].Faction,
		Details:     fmt.Sprintf("Миссия: %s, Очки: %d, Победитель: %s, %s", completedMission.Name, req.Points, req.WinningFaction, req.Description),
	}

	gameState.WarRecords = append(gameState.WarRecords, record)
	gameState.LastSaved = time.Now()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"planet":  planet,
		"record":  record,
	})
}

func changeFaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		PlanetName string `json:"planetName"`
		NewFaction string `json:"newFaction"`
		Reason     string `json:"reason"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Неверный формат запроса", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	for i := range gameState.Planets {
		if gameState.Planets[i].Name == req.PlanetName {
			oldFaction := gameState.Planets[i].Faction

			gameState.Planets[i].Faction = req.NewFaction
			gameState.Planets[i].FactionColor = getFactionColor(req.NewFaction)
			gameState.Planets[i].FactionName = getFactionName(req.NewFaction)
			gameState.Planets[i].CurrentFactionName = getFactionName(req.NewFaction)
			gameState.Planets[i].Balance = 0
			gameState.Planets[i].IsNeutral = !(req.NewFaction == "stives" || req.NewFaction == "capellan")
			gameState.Planets[i].OriginalFaction = oldFaction

			if req.NewFaction == "stives" || req.NewFaction == "capellan" {
				gameState.Planets[i].Missions = generateMissions(3)
				gameState.Planets[i].IsBorderPlanet = true
			} else {
				gameState.Planets[i].Missions = []Mission{}
				gameState.Planets[i].IsBorderPlanet = false
			}

			// Записываем в историю
			record := WarRecord{
				ID:          fmt.Sprintf("%d", time.Now().UnixNano()),
				Timestamp:   time.Now(),
				Type:        "CHANGE_FACTION",
				Planet:      req.PlanetName,
				UserID:      0,
				UserName:    "Система",
				UserRank:    "Администратор",
				UserFaction: req.NewFaction,
				Details: fmt.Sprintf("Фракция изменена: %s → %s. Причина: %s",
					getFactionName(oldFaction), getFactionName(req.NewFaction), req.Reason),
			}

			gameState.WarRecords = append(gameState.WarRecords, record)
			gameState.LastSaved = time.Now()

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": true,
				"planet":  gameState.Planets[i],
				"record":  record,
			})
			return
		}
	}

	http.Error(w, "Планета не найдена", http.StatusNotFound)
}

func resetGame(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	initializeGameState()
	mu.Unlock()

	saveGameState()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Игра сброшена к начальному состоянию",
	})
}

func exportData(w http.ResponseWriter, r *http.Request) {
	mu.RLock()
	defer mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", "attachment; filename=alpha_strike_export.json")

	json.NewEncoder(w).Encode(gameState)
}

func importData(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	var newState GameState
	if err := json.NewDecoder(r.Body).Decode(&newState); err != nil {
		http.Error(w, "Неверный формат данных", http.StatusBadRequest)
		return
	}

	mu.Lock()
	gameState = &newState
	gameState.LastSaved = time.Now()
	mu.Unlock()

	saveGameState()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Данные успешно импортированы",
	})
}

// Вспомогательные функции
func createDirs() {
	os.MkdirAll("data", 0755)
	os.MkdirAll("static", 0755)
}

func getCurrentDir() string {
	dir, _ := os.Getwd()
	return dir
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func loadGameState() {
	if _, err := os.Stat(stateFile); os.IsNotExist(err) {
		fmt.Println("📂 Создаем начальное состояние игры...")
		initializeGameState()
		saveGameState()
		return
	}

	data, err := os.ReadFile(stateFile)
	if err != nil {
		log.Printf("❌ Ошибка загрузки данных: %v", err)
		initializeGameState()
		return
	}

	if err := json.Unmarshal(data, &gameState); err != nil {
		log.Printf("❌ Ошибка парсинга данных: %v", err)
		initializeGameState()
		return
	}

	fmt.Printf("✅ Загружено: %d планет, %d записей, %d игроков\n",
		len(gameState.Planets), len(gameState.WarRecords), len(gameState.Players))
}

func saveGameState() error {
	mu.RLock()
	defer mu.RUnlock()

	gameState.LastSaved = time.Now()

	data, err := json.MarshalIndent(gameState, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(stateFile, data, 0644)
}

func autoSave() {
	for {
		time.Sleep(5 * time.Minute)
		if err := saveGameState(); err != nil {
			log.Printf("❌ Ошибка автосохранения: %v", err)
		} else {
			fmt.Printf("💾 Данные сохранены (%s)\n", time.Now().Format("15:04:05"))
		}
	}
}

func initializeGameState() {
	// Инициализация планет
	gameState.Planets = []Planet{
		// St. Ives планеты
		{
			Name:               "St. Ives",
			X:                  949,
			Y:                  427,
			Faction:            "stives",
			FactionColor:       "#00ffff",
			FactionName:        "Сент-Ивское Объединение",
			Balance:            0,
			IsBorderPlanet:     true,
			Missions:           generateMissions(3),
			IsNeutral:          false,
			OriginalFaction:    "stives",
			CurrentFactionName: "Сент-Ивское Объединение",
		},
		{
			Name:               "Brighton",
			X:                  810,
			Y:                  347,
			Faction:            "stives",
			FactionColor:       "#00ffff",
			FactionName:        "Сент-Ивское Объединение",
			Balance:            0,
			IsBorderPlanet:     true,
			Missions:           generateMissions(3),
			IsNeutral:          false,
			OriginalFaction:    "stives",
			CurrentFactionName: "Сент-Ивское Объединение",
		},

		// Capellan планеты
		{
			Name:               "Capella",
			X:                  573,
			Y:                  183,
			Faction:            "capellan",
			FactionColor:       "#00ff00",
			FactionName:        "Капелланская Конфедерация",
			Balance:            0,
			IsBorderPlanet:     true,
			Missions:           generateMissions(3),
			IsNeutral:          false,
			OriginalFaction:    "capellan",
			CurrentFactionName: "Капелланская Конфедерация",
		},
		{
			Name:               "Sian",
			X:                  392,
			Y:                  509,
			Faction:            "capellan",
			FactionColor:       "#00ff00",
			FactionName:        "Капелланская Конфедерация",
			Balance:            0,
			IsBorderPlanet:     true,
			Missions:           generateMissions(3),
			IsNeutral:          false,
			OriginalFaction:    "capellan",
			CurrentFactionName: "Капелланская Конфедерация",
		},
	}

	// Игроки
	gameState.Players = []Player{
		{ID: 1, Name: "Мишкин Артём", Rank: "Командир Нова", Faction: "stives"},
		{ID: 2, Name: "Андрей Павлов", Rank: "Сао-Вей", Faction: "capellan"},
		{ID: 3, Name: "Жеребцов Михаил (Микка)", Rank: "Рядовой", Faction: "capellan"},
		{ID: 4, Name: "Макушкин Александр", Rank: "Шиа-Бей-Бинг", Faction: "capellan"},
		{ID: 5, Name: "Boris Leonov", Rank: "Командир Нова", Faction: "stives"},
		{ID: 6, Name: "Олег Пачев", Rank: "Звёздный Командир", Faction: "stives"},
		{ID: 7, Name: "Архан", Rank: "Адепт", Faction: "stives"},
		{ID: 8, Name: "Сергей Протасов", Rank: "Сао-Вей", Faction: "capellan"},
		{ID: 9, Name: "Леонид Черкасов", Rank: "Мехвоин", Faction: "stives"},
		{ID: 10, Name: "Amardil", Rank: "Рядовой", Faction: "stives"},
		{ID: 11, Name: "Tihiron Rrr (Данила)", Rank: "Рядовой", Faction: "capellan"},
		{ID: 12, Name: "Шестериков Александр", Rank: "Мехвоин", Faction: "stives"},
		{ID: 13, Name: "Шестерикова Таисия", Rank: "Шиа-Бей-Бинг", Faction: "capellan"},
		{ID: 14, Name: "Андрей Шумов", Rank: "Сержант", Faction: "stives"},
	}

	// Инициализация статистики
	gameState.PlayerStats = make(map[int]PlayerStats)
	for _, player := range gameState.Players {
		gameState.PlayerStats[player.ID] = PlayerStats{
			Victories:    0,
			Defeats:      0,
			Draws:        0,
			TotalGames:   0,
			LastActivity: time.Now(),
			LastGame:     LastGame{},
		}
	}

	// Начальная запись
	gameState.WarRecords = []WarRecord{{
		ID:          "init",
		Timestamp:   time.Now(),
		Type:        "SYSTEM",
		Planet:      "Вселенная",
		UserID:      0,
		UserName:    "Система",
		UserRank:    "Администратор",
		UserFaction: "system",
		Details:     "Система Alpha Strike инициализирована",
	}}

	gameState.LastSaved = time.Now()
}

func generateMissions(count int) []Mission {
	missions := []string{
		"Эвакуация груза",
		"Контроль поля битвы",
		"Уничтожение противника",
		"Удержание позиции",
		"Прорыв",
		"Поиск и уничтожение",
		"Эскорт",
		"Захват сброшенного груза",
		"Удержание теплотрассы",
	}

	var result []Mission
	for i := 0; i < count && i < len(missions); i++ {
		result = append(result, Mission{
			Name:   missions[i],
			Status: "active",
		})
	}
	return result
}

func getRandomMission() string {
	missions := []string{
		"Эвакуация груза",
		"Контроль поля битвы",
		"Уничтожение противника",
		"Удержание позиции",
		"Прорыв",
		"Поиск и уничтожение",
		"Эскорт",
		"Захват сброшенного груза",
		"Удержание теплотрассы",
	}
	return missions[time.Now().Nanosecond()%len(missions)]
}

func getFactionColor(faction string) string {
	switch faction {
	case "stives":
		return "#00ffff"
	case "capellan":
		return "#00ff00"
	case "davion":
		return "#cd7f32"
	case "freeWorlds":
		return "#800080"
	default:
		return "#888888"
	}
}

func getFactionName(faction string) string {
	switch faction {
	case "stives":
		return "Сент-Ивское Объединение"
	case "capellan":
		return "Капелланская Конфедерация"
	case "davion":
		return "Дом Дэвион"
	case "freeWorlds":
		return "Содружество Свободных Миров"
	default:
		return "Нейтральная фракция"
	}
}

func getAttackerFaction(defenderFaction string) string {
	if defenderFaction == "stives" {
		return "capellan"
	} else if defenderFaction == "capellan" {
		return "stives"
	}
	return "neutral"
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

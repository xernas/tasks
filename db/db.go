package db

import (
	"encoding/json"
	"fmt"
	"os"
	"tasks/models"
	"time"
)

func SaveUserLog(userLogText string) {

	newUserLog := models.Log{
		LogName: "Пользовательский ввод",
		LogText: userLogText,
		LogTime: time.Now(),
	}
	SaveLog(&newUserLog)
}

func SaveErrLog(err error) {
	newErrLog := models.Log{
		LogName: "Ошибка",
		LogText: err.Error(),
		LogTime: time.Now(),
	}
	SaveLog(&newErrLog)
}

func Save(changes *models.Mapa) error {
	data, err := json.Marshal(changes)
	if err != nil {
		return fmt.Errorf("failed to marshal changes: %w", err)
	}

	err = os.WriteFile("db.json", data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	fmt.Println("Запись данных...")
	return nil
}

func Open() (*models.Mapa, error) {
	data, err := os.ReadFile("db.json")
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var changes map[string]models.ToDo
	if err := json.Unmarshal(data, &changes); err != nil {
		return nil, fmt.Errorf("failed to unmarshal data: %w", err)
	}
	mapa := models.Mapa(changes)
	return &mapa, nil
}

func SaveLog(newLog *models.Log) error {

	existingLogs, err := OpenLog()
	if err != nil {

		fmt.Println("Создаем новый лог-файл...")
		existingLogs = &models.LogMapa{}
	}

	key := fmt.Sprintf("%v", time.Now().Format("2006-01-02 15:04:05.000000000"))
	(*existingLogs)[key] = *newLog

	data, err := json.MarshalIndent(existingLogs, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal changes: %w", err)
	}

	err = os.WriteFile("log.json", data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	fmt.Println("Запись лога...")
	return nil
}

func OpenLog() (*models.LogMapa, error) {
	data, err := os.ReadFile("log.json")
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var changes map[string]models.Log
	if err := json.Unmarshal(data, &changes); err != nil {
		return nil, fmt.Errorf("failed to unmarshal data: %w", err)
	}
	mapa := models.LogMapa(changes)
	return &mapa, nil
}

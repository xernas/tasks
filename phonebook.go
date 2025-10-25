package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"tasks/db"
	"tasks/models"
	"time"
)

func main() {
	dataFile, err := db.Open()
	if err != nil {
		fmt.Println("Создаем файл сохранения...")
		dataFile = &models.Mapa{}
	}
	ToDoMap := dataFile
	dataLog, err := db.OpenLog()
	if err != nil {
		fmt.Println("Создаем файл сохранения...")
		dataLog = &models.LogMapa{}
	}

	for {
		getMenu()
		variant, err := inputUser[string]("Выберите пункт меню")
		if err != nil {
			fmt.Printf("Ошибка ввода: %v", err)
			db.SaveErrLog(err)
		}
		db.SaveUserLog(variant)

		switch variant {
		case "1":
			addTask(ToDoMap)
		case "2":
			getList(ToDoMap)
		case "3":
			doneTask(ToDoMap)
		case "4":
			deleteTask(ToDoMap)
		case "5":
			eventLog(dataLog)
		case "6":
			return
		}

	}
}

func addTask(TaskMap *models.Mapa) {
	for {
		UserTitle, err := inputUser[string]("Введите заголовок для задачи (одно слово)")
		if err != nil {
			fmt.Printf("Ошибка ввода: %v", err)
			db.SaveErrLog(err)
		}
		db.SaveUserLog(UserTitle)
		fmt.Printf("Введите текст для %v", UserTitle)
		UserText, err := inputUser[string]("")
		if err != nil {
			fmt.Printf("Ошибка ввода: %v", err)
			db.SaveErrLog(err)
		}
		db.SaveUserLog(UserText)
		userSign := models.ToDo{
			Title:     UserTitle,
			Text:      UserText,
			CreatedAt: time.Now(),
			Done:      false,
		}
		(*TaskMap)[UserTitle] = userSign
		err = db.Save(TaskMap)
		if err != nil {
			fmt.Printf("Ошибка записи %v", err)
			db.SaveErrLog(err)
		} else {
			fmt.Println("Задача успешно добавлена!")
		}
		userWant := userWish()
		if !userWant {
			break
		}
	}
}

func getList(TaskMap *models.Mapa) {
	for title, sign := range *TaskMap {
		if sign.Done {
			fmt.Println("")
			fmt.Printf("Задача: %v\nТекст задачи: %v\nСоздано: %v\nВыполнено: %v\n",
				title,
				sign.Text,
				sign.CreatedAt,
				sign.UpdatedAt)
			fmt.Println("")
		} else if !sign.Done {
			fmt.Println("")
			fmt.Printf("Задача: %v\nТекст задачи: %v\nСоздано: %v\nСостояние: не выполнено!",
				title,
				sign.Text,
				sign.CreatedAt,
			)
			fmt.Println("")
		}
	}
}

func doneTask(TaskMap *models.Mapa) {
	for title, sign := range *TaskMap {
		if sign.Done {
			fmt.Printf("Задача: %v\nСоздано: %v\nВыполнено: %v\n",
				title,
				sign.CreatedAt,
				sign.UpdatedAt)
			fmt.Println("")
		} else if !sign.Done {
			fmt.Printf("Задача: %v\n%v\nСоздано: %v\nСостояние: не выполнено!",
				title,
				sign.Text,
				sign.CreatedAt,
			)
			fmt.Println("")
		}
	}
	fmt.Println("")
	fmt.Println("1. Поставить отметку о выполнении.")
	fmt.Println("2. Убрать отметку о выполнении.")

	userChoice, err := inputUser[string]("Выберите действие")
	if err != nil {
		fmt.Printf("Ошибка ввода: %v", err)
		db.SaveErrLog(err)
		return
	}
	db.SaveUserLog(userChoice)
	switch userChoice {
	case "1":
		chooseTask, err := inputUser[string]("Выберите задачу чтобы выполнить")
		if err != nil {
			fmt.Printf("Ошибка ввода: %v", err)
			db.SaveErrLog(err)
			return
		}
		db.SaveUserLog(chooseTask)
		if task, exists := (*TaskMap)[chooseTask]; exists {
			task.Done = true
			task.UpdatedAt = time.Now()
			(*TaskMap)[chooseTask] = task
			db.Save(TaskMap)
			fmt.Println("Задача выполнена!")
		} else {
			fmt.Println("Такой задачи нет!")
		}

	case "2":
		chooseTask, err := inputUser[string]("Выберите задачу чтобы убрать отметку о выполнении")
		if err != nil {
			fmt.Printf("Ошибка ввода: %v", err)
			db.SaveErrLog(err)
			return
		}
		db.SaveUserLog(chooseTask)
		if task, exists := (*TaskMap)[chooseTask]; exists {
			task.Done = true
			task.UpdatedAt = time.Now()
			(*TaskMap)[chooseTask] = task
			db.Save(TaskMap)
			fmt.Println("Отметка о выполнении снята!")
		} else {
			fmt.Println("Такой задачи нет!")
		}
	}
}

func deleteTask(TaskMap *models.Mapa) {
	chooseTask, err := inputUser[string]("Выберите задачу чтобы удалить")
	if err != nil {
		fmt.Printf("Ошибка ввода: %v", err)
		db.SaveErrLog(err)
		return
	}
	delete(*TaskMap, chooseTask)
	db.Save(TaskMap)
	fmt.Println("Задача удалена!")
	fmt.Println("")
}

func eventLog(dataLog *models.LogMapa) {
	for _, event := range *dataLog {
		if event.LogName == "Ошибка" {
			fmt.Printf("Тип ошибки: %v\nТекст ошибки: %v\n",
				event.LogName, event.LogText)
			fmt.Println("")
		} else {
			fmt.Printf("Тип события: пользовательский ввод.\nТекст: %v\n",
				event.LogText)
			fmt.Println("")
		}
	}
}

func userWish() bool {
	choice := ""
	fmt.Println("Еще раз?\n1- Да\n2 - Нет")
	fmt.Scanln(&choice)
	db.SaveUserLog(choice)
	if choice == "" {
		fmt.Println("Не вводите пустую строку!")
		return false
	}
	switch choice {
	case "1":
		return true
	case "2":
		return false
	}
	return false
}

func getMenu() {
	fmt.Println("")
	fmt.Println("___Список дел___")
	fmt.Println("1. Добавить задачу.")
	fmt.Println("2. Показать все задачи.")
	fmt.Println("3. Отметить задачу.")
	fmt.Println("4. Удалить задачу.")
	fmt.Println("5. Показать список всех событий.")
	fmt.Println("6. Выход.")
}

func inputUser[T any](prompt string) (T, error) {
	fmt.Print(prompt + ": ")
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return *new(T), err
	}
	input = strings.TrimSpace(input)

	var result T
	switch ptr := any(&result).(type) {
	case *int:
		v, err := strconv.Atoi(input)
		if err != nil {
			return result, err
		}
		*ptr = v
	case *float64:
		v, err := strconv.ParseFloat(input, 64)
		if err != nil {
			return result, err
		}
		*ptr = v
	case *bool:
		v, err := strconv.ParseBool(input)
		if err != nil {
			return result, err
		}
		*ptr = v
	case *string:
		*ptr = input
	default:
		return result, fmt.Errorf("unsupported type: %T", result)
	}

	return result, nil
}

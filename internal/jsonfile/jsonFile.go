package jsonfile

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/Drolllted/cli-go/internal/task"
)

const fileName = "task.json"

func SaveFile() {
	task := task.Task{ID: 1, Description: "First Task", Completed: false, CreatedAt: time.Now().Format("2006-01-02 15:04:05"), Project: "For My", Deadline: time.Now().Format("2006-01-02 15:04:05")}

	file, err := os.Create(fileName)
	if err != nil {
		fmt.Println("Найдена ошибка в создании файла: ", err)
		return
	}

	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", " ")

	if err := encoder.Encode(task); err != nil {
		fmt.Println("Ошибка кодирования файла: ", err)
		return
	}

	fmt.Println("Данные сохранены в файл")

}

func ReadFile() {
	fileRead, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Такого файла не существует, ", err)
		return
	}

	defer fileRead.Close()

	var loadTask task.Task
	decoder := json.NewDecoder(fileRead)
	if err := decoder.Decode(&loadTask); err != nil {
		fmt.Println("Ошибка декодирования JSON: ", err)
		return
	}
}

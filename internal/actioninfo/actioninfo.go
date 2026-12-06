package actioninfo

import (
	"fmt"
	"log"
)

// DataParser объединяет разбор данных и формирование отчёта.
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info обрабатывает все записи, продолжая работу после ошибок.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Printf("ошибка разбора строки %q: %v", data, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("ошибка формирования отчёта для строки %q: %v", data, err)
			continue
		}
		fmt.Print(info)
	}
}

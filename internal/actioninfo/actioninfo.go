package actioninfo

import (
	"fmt"
	"log"
)

// DataParser описывает общий интерфейс для типов, которые умеют
// разбирать строку с данными и формировать информацию об активности.
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info разбирает каждую строку из dataset и выводит информацию об активности.
func Info(dataset []string, dp DataParser) {
	for _, datastring := range dataset {
		if err := dp.Parse(datastring); err != nil {
			log.Printf("ошибка парсинга данных %q: %v", datastring, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("ошибка формирования информации об активности: %v", err)
			continue
		}

		fmt.Println(info)
	}
}

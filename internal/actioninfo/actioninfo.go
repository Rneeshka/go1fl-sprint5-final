package actioninfo

import (
	"fmt"
	"log"
)

// DataParser описывает интерфейс для парсинга данных активности и получения отчёта.
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info обрабатывает срез строк активности, логирует ошибки и выводит отчёты.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			log.Println(err)
			continue
		}
		info, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			continue
		}
		fmt.Println(info)
	}
}

package errors

import (
	"github.com/fatih/color"
)

func PrintError(value any){
	val, ok := value.(int)
	if ok {
		color.Red("Код ошибки: %d", val)
	}
	switch t := value.(type){
	case string:
		color.Red(t)
	case int:
		color.Red("Код ошибки: %d", t)
	default:
		color.Red("Неизвестный код ошибки")
	}
}


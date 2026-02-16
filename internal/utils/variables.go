package utils

import (
	"strconv"
)

// Создает указатель на локальную копию строки
func PtrString(s string) *string { return &s }

// Конвертирует строку в число
func Atoi(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return i
}

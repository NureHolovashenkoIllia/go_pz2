package utils

import (
	"errors"
	"fmt"
	"go_pz2/pkg/models"
	"strings"
)

// ---- Функція з параметрами, що замовчуються ----
// Завдання: Друк прізвища, курсу та групи.
// Оскільки в Go немає параметрів за замовчуванням, використовуємо патерн "Функціональні опції".

// PrintOptions містить налаштування для функції друку.
type PrintOptions struct {
	Separator string
	Uppercase bool
}

// Option - це тип функції, яка змінює конфігурацію PrintOptions.
type Option func(*PrintOptions)

type FloatSlice []float64

// WithSeparator встановлює кастомний розділювач.
func WithSeparator(sep string) Option {
	return func(opts *PrintOptions) {
		opts.Separator = sep
	}
}

// WithUppercase вмикає перетворення тексту у верхній регістр.
func WithUppercase() Option {
	return func(opts *PrintOptions) {
		opts.Uppercase = true
	}
}

// PrintStudentInfo друкує інформацію про студента з можливістю налаштування.
func PrintStudentInfo(s models.Student, options ...Option) string {
	// 1. Створюємо конфігурацію за замовчуванням.
	opts := PrintOptions{
		Separator: " | ",
		Uppercase: false,
	}

	// 2. Застосовуємо передані опції, змінюючи дефолтні значення.
	for _, opt := range options {
		opt(&opts)
	}

	// 3. Формуємо вивід.
	info := fmt.Sprintf("Прізвище: %s%sКурс: %d%sГрупа: %s",
		s.Surname, opts.Separator, s.Course, opts.Separator, s.Group)

	if opts.Uppercase {
		return strings.ToUpper(info)
	}
	return info
}

// ---- Функція зі змінним числом параметрів ----
// Завдання: Середнє арифметичне елементів.

// Average - це варіативна функція, що обчислює середнє арифметичне.
func Average(numbers ...float64) (float64, error) {
	if len(numbers) == 0 {
		return 0, errors.New("не можна обчислити середнє для порожнього списку")
	}

	var sum float64 = 0
	for _, num := range numbers {
		sum += num
	}
	return sum / float64(len(numbers)), nil
}

func (fs FloatSlice) MaxIndex() int {
	if len(fs) == 0 {
		return -1
	}
	maxIdx := 0
	for i, val := range fs {
		if val > fs[maxIdx] {
			maxIdx = i
		}
	}
	return maxIdx
}

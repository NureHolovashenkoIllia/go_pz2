package models

import "time"

// Person - базова структура з полями: ПІБ, адреса, дата народження.
type Person struct {
	FullName  string
	Address   string
	BirthDate time.Time
}

// Student "наслідує" структуру Person через вбудовування.
// Додаткові поля: прізвище, курс, група (визначені студентом).
type Student struct {
	Person         // Вбудовуємо Person, отримуючи її поля.
	Surname string // Прізвище може бути окремим полем для зручності.
	Course  int
	Group   string
}

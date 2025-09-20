package arrays

import (
	"fmt"
	"strings"
)

// ArrayProcessor - це інтерфейс, який вимагає наявності методу Process.
// Його будуть реалізовувати всі наші структури для обробки масивів.
type ArrayProcessor interface {
	Process()
}

// ---- ОДНОВИМІРНИЙ МАСИВ ----
// Завдання: Видалити всі парні елементи.

// IntVector - базовий тип для одновимірного масиву.
type IntVector struct {
	Data []int
}

// Process для IntVector видаляє всі парні елементи.
// Метод з вказівниковим приймачем, щоб змінювати дані в структурі.
func (v *IntVector) Process() {
	// Створюємо новий слайс для зберігання тільки непарних елементів.
	odds := make([]int, 0)
	for _, val := range v.Data {
		if val%2 != 0 {
			odds = append(odds, val)
		}
	}
	// Замінюємо старі дані новими.
	v.Data = odds
}

// String для зручного виводу вектора.
func (v *IntVector) String() string {
	return fmt.Sprintf("%v", v.Data)
}

// RemoveEvenAndReverseVector "наслідує" IntVector через вбудовування.
// Цей тип демонструє "перевизначення" методу Process.
type RemoveEvenAndReverseVector struct {
	IntVector // Вбудовуємо базовий тип
}

// Process для "похідного" типу. Спочатку виконує базову логіку (видалення парних),
// а потім додає нову (перевертання масиву).
func (v *RemoveEvenAndReverseVector) Process() {
	// 1. Викликаємо "базовий" метод для видалення парних чисел.
	v.IntVector.Process()

	// 2. Додаємо нову функціональність: перевертаємо результат.
	n := len(v.Data)
	for i := 0; i < n/2; i++ {
		v.Data[i], v.Data[n-1-i] = v.Data[n-1-i], v.Data[i]
	}
}

// ---- ДВОВИМІРНИЙ МАСИВ ----
// Завдання: Перевернути всі непарні стовпці матриці.

// IntMatrix - базовий тип для двовимірного масиву.
type IntMatrix struct {
	Data [][]int
}

// Process для IntMatrix перевертає кожен непарний стовпець (1-й, 3-й і т.д.).
func (m *IntMatrix) Process() {
	if len(m.Data) == 0 {
		return
	}
	numRows := len(m.Data)
	numCols := len(m.Data[0])

	// Ітеруємо по непарних стовпцях (індекси 1, 3, 5...)
	for j := 1; j < numCols; j += 2 {
		// Перевертаємо стовпець j "на місці"
		for i := 0; i < numRows/2; i++ {
			// Міняємо місцями верхній та нижній елементи
			m.Data[i][j], m.Data[numRows-1-i][j] = m.Data[numRows-1-i][j], m.Data[i][j]
		}
	}
}

// String для красивого виводу матриці.
func (m *IntMatrix) String() string {
	var b strings.Builder
	b.WriteString("[\n")
	for _, row := range m.Data {
		b.WriteString(fmt.Sprintf("  %v\n", row))
	}
	b.WriteString("]")
	return b.String()
}

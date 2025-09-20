package main

import (
	"fmt"
	"go_pz2/pkg/arrays"
)

func main() {
	fmt.Println("--- Завдання 1.а: Демонстрація перевизначених методів ---")
	fmt.Println("======================================================")

	// --- Одновимірний масив: прямий виклик методів ---
	fmt.Println("\n** Одновимірний масив (базовий тип) **")
	vecBase := &arrays.IntVector{Data: []int{1, 2, 3, 4, 5, 6, 7, 8, 9}}
	fmt.Printf("Початковий вектор: %v\n", vecBase)
	vecBase.Process() // Видаляємо парні
	fmt.Printf("Після обробки (лише непарні): %v\n", vecBase)

	fmt.Println("\n** Одновимірний масив ('похідний' тип) **")
	vecDerived := &arrays.RemoveEvenAndReverseVector{
		IntVector: arrays.IntVector{Data: []int{1, 2, 3, 4, 5, 6, 7, 8, 9}},
	}
	fmt.Printf("Початковий вектор: %v\n", vecDerived)
	vecDerived.Process() // Видаляємо парні та перевертаємо
	fmt.Printf("Після обробки (непарні, перевернуті): %v\n", vecDerived)

	// --- Двовимірний масив ---
	fmt.Println("\n** Двовимірний масив **")
	matrix := &arrays.IntMatrix{Data: [][]int{
		{10, 12, 12, 13, 14},
		{20, 21, 22, 23, 24},
		{30, 31, 32, 33, 34},
		{40, 41, 42, 43, 44},
	}}
	fmt.Printf("Початкова матриця:\n%v\n", matrix)
	matrix.Process() // Перевертаємо непарні стовпці
	fmt.Printf("Матриця після перевертання непарних стовпців:\n%v\n", matrix)

	fmt.Println("\n--- Завдання 1.б: Демонстрація виклику через інтерфейс ---")
	fmt.Println("==========================================================")

	// Створюємо масиви для обробки через інтерфейс
	data1 := []int{10, 11, 12, 13, 14, 15}
	data2 := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}

	// Створюємо слайс типу ArrayProcessor, що може зберігати будь-який тип,
	// який реалізує цей інтерфейс.
	processors := []arrays.ArrayProcessor{
		&arrays.IntVector{Data: data1},
		&arrays.IntMatrix{Data: data2},
		&arrays.RemoveEvenAndReverseVector{
			IntVector: arrays.IntVector{Data: []int{1, 2, 3, 4, 5}},
		},
	}

	// Обробляємо кожен елемент поліморфно
	for i, p := range processors {
		fmt.Printf("\nОб'єкт #%d (тип %T)\n", i+1, p)
		fmt.Printf("До обробки:\n%v\n", p)
		p.Process() // Викликаємо метод Process через інтерфейс
		fmt.Printf("Після обробки:\n%v\n", p)
	}
}

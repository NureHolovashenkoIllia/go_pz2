package main

import (
	"fmt"
	"go_pz2/pkg/models"
	"go_pz2/pkg/newton"
	"go_pz2/pkg/utils"
	"math"
	"time"
)

func main() {
	// --- Масив студентів ---
	students := []models.Student{
		{
			Person: models.Person{
				FullName:  "Петренко Петро Петрович",
				Address:   "м. Харків, вул. Сумська, 40",
				BirthDate: time.Date(2005, 10, 20, 0, 0, 0, 0, time.UTC),
			},
			Surname: "Петренко",
			Course:  2,
			Group:   "КН-221",
		},
		{
			Person: models.Person{
				FullName:  "Іваненко Іван Іванович",
				Address:   "м. Київ, вул. Хрещатик, 12",
				BirthDate: time.Date(2004, 5, 15, 0, 0, 0, 0, time.UTC),
			},
			Surname: "Іваненко",
			Course:  3,
			Group:   "КН-321",
		},
		{
			Person: models.Person{
				FullName:  "Сидоренко Сергій Сергійович",
				Address:   "м. Львів, вул. Городоцька, 100",
				BirthDate: time.Date(2003, 3, 10, 0, 0, 0, 0, time.UTC),
			},
			Surname: "Сидоренко",
			Course:  1,
			Group:   "КН-121",
		},
	}

	fmt.Println("--- 1. Демонстрація функції з різними параметрами ---")
	for _, student := range students {
		// а) Виклик з неявними параметрами (використовуються дефолтні)
		fmt.Println("Неявні параметри:", utils.PrintStudentInfo(student))

		// б) Виклик з усіма явними параметрами
		fmt.Println("Явні параметри:", utils.PrintStudentInfo(student, utils.WithSeparator(" --- "), utils.WithUppercase()))

		// в) Виклик з частково явними параметрами
		fmt.Println("Частково явні:", utils.PrintStudentInfo(student, utils.WithUppercase()))
		fmt.Println()
	}

	fmt.Println("\n--- 2. Демонстрація функції зі змінним числом параметрів ---")
	avg, err := utils.Average(10.5, 20.0, 5.5, 14.0)
	if err != nil {
		fmt.Println("Помилка:", err)
	} else {
		fmt.Printf("Середнє арифметичне: %.2f\n", avg)
	}

	_, errEmpty := utils.Average()
	if errEmpty != nil {
		fmt.Println("Спроба викликати з пустим списком:", errEmpty)
	}

	fmt.Println("\n--- 3. Перевизначення методу: індекс максимального елемента ---")
	arr := utils.FloatSlice{10.5, 22.0, 5.5, 30.0, 18.7}
	maxIdx := arr.MaxIndex()
	fmt.Printf("Масив: %v\n", arr)
	fmt.Printf("Номер максимального елемента: %d (значення: %.2f)\n", maxIdx, arr[maxIdx])

	fmt.Println("\n--- 4. Демонстрація передачі функції як параметра (метод Ньютона) ---")
	// Створюємо екземпляр рівняння.
	equation := &newton.LogEquation{}

	// Передаємо вказівник на `equation` у функцію.
	var functionSolver newton.SolvableFunction = equation

	// Початкове наближення беремо з середини відрізка [2; 4]
	initialGuess := 3.0
	epsilon := 1e-9

	root, iterations, err := newton.NewtonMethod(functionSolver, initialGuess, epsilon, 100)
	if err != nil {
		fmt.Println("Помилка при пошуку кореня:", err)
	} else {
		exact := 3.2300
		fmt.Printf("Рівняння: 3x - 4ln(x) - 5 = 0\n")
		fmt.Printf("Знайдений корінь: ~%.10f (Точне значення: %.4f)\n", root, exact)
		fmt.Printf("Кількість ітерацій: %d\n", iterations)
		fmt.Printf("Похибка: %.10e\n", math.Abs(root-exact))
	}
}

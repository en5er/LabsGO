package main

import "fmt"

// задание 1 и 2
type Person struct {
	imya   string
	vozrast int
}

// метод вывода инфы о человеке
func (chel Person) Info() {
	fmt.Printf("%s, %d лет\n", chel.imya, chel.vozrast)
}

// метод день рождения  увеличивает возраст на 1
func (chel *Person) Birthday() {
	chel.vozrast++
}

// задание 3
type Circle struct {
	radius float64
}

// площадь круга
func (k Circle) Area() float64 {
	return 3.14159 * k.radius * k.radius
}

// задание 4
type Shape interface {
	Area() float64
}

// прямоугольник для интерфейса Shape
type Rectangle struct {
	shirina float64
	vysota  float64
}

func (p Rectangle) Area() float64 {
	return p.shirina * p.vysota
}

// задание 5
func ploshadi(shapes []Shape) {
	for _, forma := range shapes {
		fmt.Printf("Площадь: %.2f\n", forma.Area())
	}
}

// задание 6
type Book struct {
	nazvanie string
	avtor    string
	god      int
}

// Stringer для Book
func (kniga Book) String() string {
	return fmt.Sprintf("«%s» — %s, %d г.", kniga.nazvanie, kniga.avtor, kniga.god)
}

func main() {
	// Задание 1
	fmt.Println("Задание 1.")
	chelovek := Person{imya: "Андрей", vozrast: 20}
	chelovek.Info()

	// Задание 2
	fmt.Println("\n Задание 2.")
	fmt.Println("До дня рождения:", chelovek.vozrast)
	chelovek.Birthday()
	fmt.Println("После дня рождения:", chelovek.vozrast)

	// Задание 3
	fmt.Println("\n Задание 3.")
	krug := Circle{radius: 5}
	fmt.Printf("Радиус = %.1f, площадь = %.2f\n", krug.radius, krug.Area())

	// Задание 4
	fmt.Println("\n Задание 4.")
	pryamougolnik := Rectangle{shirina: 4, vysota: 6}
	fmt.Printf("Прямоугольник: %.2f\n", pryamougolnik.Area())
	fmt.Printf("Круг: %.2f\n", krug.Area())

	// Задание 5
	fmt.Println("\n Задание 5.")
	formy := []Shape{
		Rectangle{shirina: 4, vysota: 6},
		Circle{radius: 5},
		Rectangle{shirina: 2, vysota: 3},
	}
	ploshadi(formy)

	// Задание 6
	fmt.Println("\n Задание 6.")
	kniga := Book{nazvanie: "Мастер и Маргарита", avtor: "Булгаков", god: 1967}
	fmt.Println(kniga)
}
package main

import (
    "fmt"
    "math"
)

// 1. Объявление интерфейса
// Geometry описывает требования к геометрическим фигурам
type Geometry interface {
    Area() float64
    Perimeter() float64
}

// 2. Реализация интерфейса для прямоугольника
type Rectangle struct {
    Width, Height float64
}

// Реализуем методы интерфейса Geometry для Rectangle
func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
    return 2 * (r.Width + r.Height)
}

// 3. Реализация интерфейса для круга
type Circle struct {
    Radius float64
}

func (c Circle) Area() float64 {
    return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
    return 2 * math.Pi * c.Radius
}

// 4. Функция, принимающая интерфейс
// PrintGeometryInfo работает с ЛЮБОЙ фигурой, реализующей Geometry
func PrintGeometryInfo(g Geometry) {
    fmt.Printf("Фигура: %T\n", g)
    fmt.Printf("Площадь: %.2f\n", g.Area())
    fmt.Printf("Периметр: %.2f\n", g.Perimeter())
    fmt.Println("---")
}

// 5. Демонстрация полиморфизма
func CalculateTotalArea(shapes ...Geometry) float64 {
    total := 0.0
    for _, shape := range shapes {
        total += shape.Area()
    }
    return total
}

func main() {
    // Создаем фигуры
    rect := Rectangle{Width: 5, Height: 3}
    circle := Circle{Radius: 2}

    // 6. Использование через интерфейс
    PrintGeometryInfo(rect)
    PrintGeometryInfo(circle)

    // 7. Полиморфизм в действии
    totalArea := CalculateTotalArea(rect, circle)
    fmt.Printf("Общая площадь всех фигур: %.2f\n", totalArea)

    // 8. Пустой интерфейс (может содержать любой тип)
    var emptyInterface interface{}
    emptyInterface = 42
    fmt.Printf("Пустой интерфейс с int: %v\n", emptyInterface)

    emptyInterface = "теперь строка"
    fmt.Printf("Пустой интерфейс с string: %v\n", emptyInterface)

    // 9. Проверка типа (type assertion)
    if value, ok := emptyInterface.(string); ok {
        fmt.Printf("Успешное приведение: %s\n", value)
    }

    // 10. Type switch
    switch value := emptyInterface.(type) {
    case int:
        fmt.Printf("Это int: %d\n", value)
    case string:
        fmt.Printf("Это string: %s\n", value)
    default:
        fmt.Printf("Неизвестный тип: %T\n", value)
    }
}
package main
import "fmt"

type shape interface {
	Area() float64
	Perimeter() float64
} 

type Rectange struct {
	height, width float64
}
type Circle struct {
	radius float64
}
func (r Rectange) Area() float64{
	return r.height * r.width
}
func (r Rectange) Perimeter() float64{
	return 2*(r.height + r.width)
}
func (c Circle) Area() float64 {
	return 3.14 * c.radius* c.radius
}
func (c Circle) Perimeter() float64 {
	return 3.14 * c.radius *2
}
func main(){
	// interface can be declared only once and be used for different purposes
	var s shape
	s=Rectange{4,6}
	fmt.Print(s.Area(), " ", s.Perimeter() , " ")
	s=Circle{7}
	fmt.Print(s.Area(), " ", s.Perimeter())
	// 24 20 153.86 43.96
}
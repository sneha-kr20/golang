package main
import "fmt"

type Person struct {
	name string
	hands int
}

type Rectange struct {
	b, h int
}
// declaration of return type function
func factorial (n int) int {
	if n==1 {
		return 1
	}
	return n * factorial(n-1)
}
// output 20

// declaration of not return type function

func printMyName (name string) {
	fmt.Print(name)
}
func main() {
	// for return type
	fmt.Print(factorial(5) , "\n")
	myname := "sneha"
	// for non-return type
	printMyName(myname)

	// pointers and dereferencing(*)
	x:=10
	p:=&x
	fmt.Print(x, " ")
	fmt.Print(p, " ")
	fmt.Print(*p, " ")
	*p=25
	fmt.Print(x, "\n")
	// 10 0x3210d0e680e0 10 25 -> output


	// struct
	p1 := Person{"sneha",2}
	p2 := &p1
	fmt.Print(p1.name, " ")
	p2.name = "sneha1"
	fmt.Print(p1.name,"\n")
	//sneha sneha1

	r:=Rectange{10,20}
	fmt.Print(r.area(), " ")
	r.scale(5)
	fmt.Print(r.area())
}

// value receiver of struct
func (r Rectange) area () int {
	return r.b*r.h;
}

// pointer reciever 
func (r *Rectange) scale(num int){
	r.b *= num
	r.h *= num;
}
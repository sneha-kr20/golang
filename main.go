package main
import "fmt"
func main() {
	// var name string
	// var name
	// name (short variable declaration)
	name:="sneha"
	fmt.Printf("my name is %v & datatype is %T \n",name,name)

	// if-else, switch

	age := 30
	if age >= 18 {
		fmt.Printf("eligible for vote")
	} else if age < 0 {
		fmt.Printf("wrong number")
	} else {
		fmt.Printf("Eligible")
	}
	fmt.Printf("\n")
	// switcj statement
	day := 0
	switch day {
	case 0 :
		fmt.Printf("Sunday")
	case 1:
		fmt.Printf("Monday")
	default:
		fmt.Printf("Saturday")
	}
	fmt.Printf("\n")

	// loop 
	n:=5
	for i:=1; i<=n;i++ {
		fmt.Print(i, " ") // or Printf("%d ", i)
	}
	fmt.Printf("\n")

	for n > 0 {
		digit := n%2
		fmt.Print(digit, " ")
		n = n/2
	}
	fmt.Printf("\n")

	// range and array
	// _ allows to skip index value to be written with value

	nums := [] int {10,20,30}
	for i, val := range nums {
		fmt.Print(i, val, " ") // if only val, it gives compilation error
	}
	for _, val := range nums {
		fmt.Print(val, " ")
	}
	// Print only index
	for i := range nums {
		fmt.Print(i, " ")
	}

	// map[key]value (order is random)
	mp := map[string] int {"sneha": 22, "kri": 23}
	for k,v := range mp {
		fmt.Print(k, " : ", v, " ")
	}
	fmt.Printf("\n")
	myname :="sneha"
	for _, ch:= range myname {
		fmt.Print(string(ch) , " ")
	}

	// print 1...5 without var declaration
	for i:= range 6 {
		fmt.Print(i , " ")
	}
}
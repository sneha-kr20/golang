package  main
import (
	"fmt"
	"errors"
)

func main (){
	val, err := divide(10,5)
	if(err != nil) {
		fmt.Println(".Error") // fmt.Errorf()
	}
	fmt.Println(val)
}

func divide (a , b int) (int, error) {
	if b==0 {
		return 0, errors.New("Cant divide by 0")
	}
	return a/b, nil
}
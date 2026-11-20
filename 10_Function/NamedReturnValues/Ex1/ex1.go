package main 
import "fmt"

func superFunc (x int , y int) (result int){
	result = x + y
	return
}
func main(){
	fmt.Println(superFunc(1, 2))
}
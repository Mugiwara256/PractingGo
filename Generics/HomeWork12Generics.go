// // Task1
// package main

// import "fmt"

// func Last[T any](items []T)(T, bool){
// 	if len(items)==0{
// 		var ttt T
// 		return ttt, false
// 	}
// 	return items[len(items)-1], true
// }

// func main(){
// 	nums:=[]int{1, 2, 3}
// 	lastNum, ok:=Last(nums)
// 	fmt.Println(nums,lastNum, ok)

// 	strings:=[]string{"hello", "world", "go", "golang"}
// 	lastStr, ok:=Last(strings)
// 	fmt.Println(strings, lastStr, ok)

// 	slice:=[]float64{}
// 	lastSlice, ok:=Last(slice)
// 	fmt.Println(slice, lastSlice, ok)
// }

// // Task2
// package main

// import "fmt"

// func Reverse[T any](items []T)[]T{
// 	n:=len(items)
// 	rev:=make([]T, n)
// 	for i, value:=range items{
// 		rev[n-1-i]=value
// 	}
// 	return rev
// }

// func main(){
// 	sliceNum:=[]int{1, 2, 3, 4, 5, 6}
// 	sliceStr:=[]string{"go1", "go2", "go3", "go4"}
// 	fmt.Println(sliceNum)
// 	fmt.Println(Reverse(sliceNum))
// 	fmt.Println(sliceStr)
// 	fmt.Println(Reverse(sliceStr))
// }

// // Task3
// package main

// import "fmt"

// func Unique[T comparable](items []T) []T {
//     mappp := make(map[T]struct{})
//     res := make([]T, 0)
//     for _, value := range items {
//         _, ok := mappp[value]
//         if ok==false {
//             mappp[value] = struct{}{}
//             res = append(res, value)
//         }
//     }
//     return res
// }

// func main(){
// 	nums:=[]int{1, 2, 2, 3, 1}
// 	fmt.Println(nums, Unique(nums))

// 	words := []string{"go", "arch", "go", "hyprland", "arch"}
// 	fmt.Println(words, Unique(words))
// }

// // Task4
// package main

// import "fmt"

// func CountValues[T comparable](items []T)map[T]int{
// 	counts:=make(map[T]int)
// 	for _, value:=range items{
// 		counts[value]=counts[value]+1
// 	}
// 	return counts
// }
// func main(){
// 	words:=[]string{"go", "java", "go"}
// 	fmt.Println(words, CountValues(words))
// }

// // Task5
// package main

// import "fmt"

// func Merge[T any](a, b []T)[]T{
// 	res:=make([]T,len(a)+len(b))
// 	for i:=0 ; i<len(a);i++{
// 		res[i]=a[i]
// 	}
// 	for i:=0 ; i<len(b); i++{
// 		res[len(a)+i]=b[i]
// 	}
// 	return res
// }

// func main(){
// 	a1:=[]int{1, 2, 3, 4}
// 	a2:=[]int{5, 6, 7, 8}
// 	fmt.Println(Merge(a1, a2))

// 	s1:=[]string{"g", "o", "l" }
// 	s2:=[]string{"a", "n", "g"}
// 	fmt.Println(Merge(s1, s2))
// }

// // Task6

// package main

// import "fmt"

// func Map[T any, R any](items []T, fn func(T) R)[]R{
// 	result:=make([]R, len(items))
// 	for i, item:=range items{
// 		result[i]=fn(item)
// 	}
// 	return result
// }

// func main(){
// 	nums:=[]int{1, 2, 3}
// 	res := Map(nums, func(n int) string {
// 		return fmt.Sprintf("number: %d", n)
// 	})
// 	fmt.Println(res)
// }

// // Task7
// package main 

// import "fmt"

// type Stack[T any] struct{
// 	items []T
// }

// func(s *Stack[T])Push(value T){
// 	s.items=append(s.items, value)
// }

// func (s *Stack[T])IsEmpty()bool{
// 	if len(s.items)==0{
// 		return true
// 	}
// 	return false
// }

// func(s *Stack[T])Pop() (T, bool){
// 	if s.IsEmpty()==true{
// 		var abc T
// 		return abc, false
// 	}
// 	last:=len(s.items)-1
// 	element:=s.items[last]
// 	s.items=s.items[:last]
// 	return element, true
// }

// func main(){
// 	intStack := Stack[int]{}
// 	intStack.Push(10)
// 	intStack.Push(20)
// 	fmt.Println("Стек пустой?", intStack.IsEmpty())

// 	val, ok := intStack.Pop()
// 	fmt.Printf("Извлекли: %v, Успех: %t\n", val, ok)

// 	val, ok = intStack.Pop()
// 	fmt.Printf("Извлекли: %v, Успех: %t\n", val, ok)

// 	val, ok = intStack.Pop()
// 	fmt.Printf("Извлекли: %v, Успех: %t\n", val, ok)
// }


// package main
// import "fmt"
// func increment(a *int) {
// 	*a = *a + 1
// }

// func main() {
// 	x := 5
// 	increment(&x)
// 	fmt.Println(x)
// }

// package main
// import "fmt"
// func setZero(a *int) {
// 	*a = 0
// }

// func main() {
// 	x := 10
// 	setZero(&x)
// 	fmt.Println(x)
// }

// package main
// import "fmt"
// func max(a int, b int) int {
// 	if a > b {
// 		return a
// 	}
// 	return b
// }

// func main() {
// 	x, y := 3, 7
// 	result := max(x, y)
// 	fmt.Println(result)
// }

// package main
// import "fmt"
// func replaceIfGreater(a *int, b int) {
// 	if b > *a {
// 		*a = b
// 	}
// }
// func main() {
// 	x := 5
// 	replaceIfGreater(&x, 10)
// 	fmt.Println(x)
// 	y := 8
// 	replaceIfGreater(&y, 3)
// 	fmt.Println(y)
// }

// package main
// import "fmt"
// func main() {
// 	nums := []int{2, 4, 6, 8}

// 	for i := 0; i < len(nums); i++ {
// 		if nums[i]%2 == 0 {
// 			ptr := &nums[i]
// 			*ptr += 5
// 		}
// 	}
// 	fmt.Println(nums)
// }

// package main
// import "fmt"
// func swapFirstLast(nums []int) {
// 	if len(nums) < 2 {
// 		return
// 	}
// 	first := &nums[0]
// 	last := &nums[len(nums)-1]

// 	temp := *first
// 	*first = *last
// 	*last = temp
// }

// func main() {
// 	s := []int{1, 2, 3, 4}
// 	swapFirstLast(s)
// 	fmt.Println(s)
// }

// package main
// import "fmt"
// func sum(a int, b int, result *int) {
// 	*result = a + b
// }
// func main() {
// 	var res int
// 	sum(3, 4, &res)
// 	fmt.Println(res)
// }

// package main
// import "fmt"
// func fill(ptr **int) {
// 	val := new(int)
// 	*val = 100
// 	*ptr = val
// }
// func main() {
// 	var p *int
// 	fill(&p)
// 	fmt.Println(*p)
// }

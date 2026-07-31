package learn_make

import "fmt"

func TestMake() {
	println("make 用法:")
	TestMakeSlice()
	TestMakeMap()
	TestMakeChan()
}

func TestMakeSlice() {
	// make 用来初始化 slice、map、chan。
	// make([]int, 3, 5)：创建长度为 3、容量为 5 的切片。
	nums := make([]int, 3, 5)
	nums[0] = 10
	nums[1] = 20
	nums[2] = 30

	fmt.Println("slice:", nums, "len:", len(nums), "cap:", cap(nums))

	nums = append(nums, 40)
	fmt.Println("append 后:", nums, "len:", len(nums), "cap:", cap(nums))
}

func TestMakeMap() {
	// make(map[string]int) 会创建一个可写入的 map。
	// var m map[string]int 只是 nil map，直接写入会 panic。
	scores := make(map[string]int)
	scores["Alice"] = 90
	scores["Bob"] = 85

	fmt.Println("map:", scores)
	fmt.Println("Alice:", scores["Alice"])
}

func TestMakeChan() {
	// make(chan string, 2)：创建容量为 2 的有缓冲 channel。
	ch := make(chan string, 2)
	ch <- "hello"
	ch <- "go"
	close(ch)

	for msg := range ch {
		fmt.Println("channel:", msg)
	}
}

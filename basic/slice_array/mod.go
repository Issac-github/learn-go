package slice_array

import "fmt"

func TestSliceArray() {
	println("数组和切片的区别:")
	TestArray()
	TestSlice()
	TestSliceAppend()
}

func TestArray() {
	// 数组长度是类型的一部分：[3]int 和 [4]int 是不同类型。
	arr := [3]int{1, 2, 3}

	// 数组赋值会拷贝一份新数据，修改 copied 不会影响 arr。
	copied := arr
	copied[0] = 100

	fmt.Println("原数组:", arr)
	fmt.Println("拷贝后的数组:", copied)
	fmt.Println("数组长度:", len(arr))
}

func TestSlice() {
	// 切片不写固定长度，它描述的是一段底层数组。
	slice := []int{1, 2, 3}

	// 切片赋值拷贝的是切片头，两个切片仍然指向同一块底层数组。
	copied := slice
	copied[0] = 100

	fmt.Println("原切片:", slice)
	fmt.Println("拷贝后的切片:", copied)
	fmt.Println("切片长度:", len(slice), "切片容量:", cap(slice))
}

func TestSliceAppend() {
	// make([]int, len, cap)：长度是当前可用元素数，容量是底层数组最多能放多少个。
	s := make([]int, 2, 4)
	s[0] = 1
	s[1] = 2

	fmt.Println("append 前:", s, "len:", len(s), "cap:", cap(s))

	s = append(s, 3, 4)
	fmt.Println("append 后:", s, "len:", len(s), "cap:", cap(s))

	// 超过容量后，Go 会分配新的底层数组。
	s = append(s, 5)
	fmt.Println("超过容量后:", s, "len:", len(s), "cap:", cap(s))
}

package learn_print

import (
	"fmt"
)

func Print() {
	a := 10
	b := 20

	fmt.Print(a)
	fmt.Print(b) // 按原样打印，不添加空格或换行

	fmt.Println(a)
	fmt.Println(b) // 打印并在末尾添加换行符

	fmt.Printf("a: %d, b: %d\n", a, b) // 使用格式化字符串打印变量的值

	s := fmt.Sprint(a, b) // 返回格式化字符串（无换行）
	fmt.Println(s)

	s1 := fmt.Sprintln(a)
	s2 := fmt.Sprintln(b) // 返回格式化字符串（有换行）
	fmt.Print(s1)
	fmt.Print(s2)

	s3 := fmt.Sprintf("a: %d, b: %d\n", a, b) // 返回格式化字符串
	fmt.Print(s3)

	fmt.Printf("%d\n", 32)   // decimal
	fmt.Printf("%s\n", "hi") // string
	fmt.Printf("%v\n", 42)   // value
	fmt.Printf("%T\n", 42)   // type
	fmt.Printf("%f\n", 3.14) // float
}

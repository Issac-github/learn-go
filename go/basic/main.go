package main

import (
	"learn-go/learn_chan"
	"learn-go/learn_make"
	"learn-go/learn_marshal"
	"learn-go/learn_print"
	"learn-go/learn_sync"
	"learn-go/slice_array"
	"learn-go/wait_group"
)

func main() {
	learn_marshal.MarshalPerson()
	learn_print.Print()
	learn_chan.TestChan()
	wait_group.TestWaitGroup()
	learn_sync.TestSync()
	slice_array.TestSliceArray()
	learn_make.TestMake()
}

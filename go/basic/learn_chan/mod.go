package learn_chan

func TestChan() {
	println("无缓冲 channel:")
	TestUnbufferedChan()

	println("有缓冲 channel:")
	TestBufferedChan()

	println("有缓冲 channel 满了：先接收再发送:")
	TestBufferedChanReceiveBeforeSend()

	println("有缓冲 channel 满了：发送方放到 goroutine:")
	TestBufferedChanWithSenderGoroutine()

	println("有缓冲 channel 满了：select 非阻塞发送:")
	TestBufferedChanNonBlockingSend()
}

func TestUnbufferedChan() {
	// 创建一个无缓冲 channel：发送和接收必须同时准备好，否则会阻塞。
	ch := make(chan int)

	// 单独启动一个 goroutine 负责发送数据。
	go func() {
		for i := 0; i < 5; i++ {
			// 无缓冲 channel 不能提前存值；这里会等到外面的 range 接收到 i 才继续下一轮。
			ch <- i
		}
		// 关闭 channel，告诉接收方后面没有新数据了，range 才能正常结束。
		close(ch)
	}()

	// range ch 会不断接收数据；只有 channel 已关闭，并且里面剩余的数据都读完后，循环才结束。
	for num := range ch {
		println(num)
	}
	// for {
	// 	num, ok := <-ch
	// 	if !ok {
	// 		break
	// 	}
	// 	println(num)
	// }
}

func TestBufferedChan() {
	// 创建一个容量为 3 的有缓冲 channel：最多可以先存 3 个值。
	ch := make(chan int, 3)

	// 缓冲区还没满，所以这 3 次发送不会等待接收方。
	ch <- 1
	ch <- 2
	ch <- 3

	// 如果继续发送第 4 个值，因为缓冲区已满，就会阻塞，必须等有人先接收。
	// ch <- 4

	close(ch)

	// range 会把缓冲区里已经存好的值依次接收出来。
	for num := range ch {
		println(num)
	}
}

func TestBufferedChanReceiveBeforeSend() {
	// 容量是 3，先放满缓冲区。
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	ch <- 3

	// 如果现在直接 ch <- 4，会因为缓冲区已满而阻塞。
	// 先接收一个值，缓冲区空出一个位置。
	println("先接收:", <-ch)

	// 现在缓冲区有空位了，第 4 个值可以发送进去。
	ch <- 4
	close(ch)

	for num := range ch {
		println(num)
	}
}

func TestBufferedChanWithSenderGoroutine() {
	ch := make(chan int, 3)

	// 发送方放到 goroutine 里。缓冲区满了时，发送方会暂时阻塞。
	go func() {
		for i := 1; i <= 4; i++ {
			ch <- i
			println("已发送:", i)
		}
		close(ch)
	}()

	// 主 goroutine 持续接收。只要这里不断消费，发送方就能继续发送。
	for num := range ch {
		println("接收到:", num)
	}
}

func TestBufferedChanNonBlockingSend() {
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	ch <- 3

	// select + default 可以避免发送时一直阻塞。
	select {
	case ch <- 4:
		println("发送 4 成功")
	default:
		println("缓冲区满了，4 没有发送进去")
	}

	close(ch)

	for num := range ch {
		println(num)
	}
}

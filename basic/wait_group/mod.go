package wait_group

import (
	"sync"
	"time"
)

func TestWaitGroup() {
	println("WaitGroup 基础用法:")
	TestWaitGroupBasic()

	println("WaitGroup 配合 channel 收集结果:")
	TestWaitGroupWithChannel()

	println("WaitGroup 配合 Mutex 修改共享变量:")
	TestWaitGroupWithMutex()

	println("WaitGroup 等子 goroutine 后续逻辑完成:")
	TestWaitGroupWaitReceiver()
}

func TestWaitGroupBasic() {
	// 创建一个 WaitGroup，用于等待一组 goroutine 完成。
	var wg sync.WaitGroup

	// 启动 5 个 goroutine，每个 goroutine 执行一个简单的任务。
	for i := 0; i < 5; i++ {
		wg.Add(1) // 增加 WaitGroup 的计数器
		go func(id int) {
			defer wg.Done() // 在 goroutine 完成时调用 Done()，减少计数器
			println("Goroutine", id, "is working")
			time.Sleep(time.Second) // 模拟工作
			println("Goroutine", id, "is done")
		}(i)
	}

	// 等待所有 goroutine 完成
	wg.Wait()
	println("All goroutines are done")
}

func TestWaitGroupWithChannel() {
	var wg sync.WaitGroup
	resultCh := make(chan int)

	for i := 1; i <= 5; i++ {
		// Add 要放在启动 goroutine 之前，表示马上要多等一个任务。
		wg.Add(1)
		go func(num int) {
			defer wg.Done()
			resultCh <- num * 2
		}(i)
	}

	// 单独用一个 goroutine 等所有任务结束，然后关闭 channel。
	// 这样下面的 range 才知道什么时候结束。
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	for result := range resultCh {
		println("result:", result)
	}
}

func TestWaitGroupWithMutex() {
	var wg sync.WaitGroup
	var mu sync.Mutex
	count := 0

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			// WaitGroup 只负责等待；共享变量的并发安全要靠 Mutex。
			mu.Lock()
			count++
			mu.Unlock()
		}()
	}

	wg.Wait()
	println("count:", count)
}

func TestWaitGroupWaitReceiver() {
	var wg sync.WaitGroup
	ch := make(chan int)

	wg.Add(1)
	go func() {
		defer wg.Done()
		num := <-ch
		println("收到:", num)
		println("接收后的后续处理")
	}()

	ch <- 1

	// 等接收方 goroutine 的后续逻辑执行完，main 再继续。
	wg.Wait()
}

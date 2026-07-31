package learn_sync

import (
	"fmt"
	"sync"
)

func TestSync() {
	println("Mutex 保护共享变量:")
	TestMutex()

	println("RWMutex 读写锁:")
	TestRWMutex()

	println("Once 只执行一次:")
	TestOnce()

	println("sync.Map 并发安全 map:")
	TestSyncMap()
}

func TestMutex() {
	var wg sync.WaitGroup
	var mu sync.Mutex
	count := 0

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			// 多个 goroutine 同时修改 count 时，用 Mutex 保证同一时间只有一个在改。
			mu.Lock()
			count++
			mu.Unlock()
		}()
	}

	wg.Wait()
	println("count:", count)
}

func TestRWMutex() {
	var rw sync.RWMutex
	data := map[string]string{}

	// 写数据要用写锁；写锁会阻塞其他读和写。
	rw.Lock()
	data["name"] = "Alice"
	rw.Unlock()

	// 读数据用读锁；多个读锁可以同时存在。
	rw.RLock()
	name := data["name"]
	rw.RUnlock()

	println("name:", name)
}

func TestOnce() {
	var once sync.Once

	for i := 0; i < 3; i++ {
		once.Do(func() {
			println("初始化逻辑只执行一次")
		})
	}
}

func TestSyncMap() {
	var m sync.Map

	m.Store("name", "Alice")
	m.Store("age", 30)

	if value, ok := m.Load("name"); ok {
		println("name:", value.(string))
	}

	m.Range(func(key, value any) bool {
		fmt.Println("key:", key, "value:", value)
		return true
	})

	m.Delete("age")
}

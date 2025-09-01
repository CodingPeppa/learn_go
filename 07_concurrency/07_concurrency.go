// 07_concurrency.go - Go语言并发编程详解
// 这个文件介绍Go语言的goroutine、channel等并发特性

package main

import (
	"context"
	"fmt"
	"math/rand"
	"runtime"
	"sync"
	"time"
)

// Goroutine基础
func goroutineBasics() {
	fmt.Println("=== Goroutine基础 ===")

	// Goroutine是Go的轻量级线程
	// 与Java对比：
	// Java: Thread thread = new Thread(() -> { ... }); thread.start();
	// Go: go func() { ... }()

	// 1. 基本goroutine创建
	fmt.Println("主线程开始")

	// 创建普通函数的goroutine
	go func() {
		for i := 0; i < 3; i++ {
			fmt.Printf("Goroutine 1: %d\n", i)
			time.Sleep(100 * time.Millisecond)
		}
	}()

	// 创建另一个goroutine
	go func() {
		for i := 0; i < 3; i++ {
			fmt.Printf("Goroutine 2: %d\n", i)
			time.Sleep(150 * time.Millisecond)
		}
	}()

	// 主线程等待（否则程序会立即结束）
	time.Sleep(500 * time.Millisecond)
	fmt.Println("主线程结束")

	// 2. 传递参数给goroutine
	fmt.Println("\n--- 传递参数给goroutine ---")

	message := "Hello"
	number := 42

	// 值传递
	go func(msg string, num int) {
		fmt.Printf("Goroutine收到: %s, %d\n", msg, num)
	}(message, number)

	// 闭包捕获变量（注意变量作用域）
	for i := 0; i < 3; i++ {
		// 错误的做法（常见陷阱）
		go func() {
			fmt.Printf("错误示例 - i的值: %d\n", i) // 可能打印3, 3, 3
		}()

		// 正确的做法1：参数传递
		go func(index int) {
			fmt.Printf("正确示例1 - 索引: %d\n", index)
		}(i)

		// 正确的做法2：局部变量
		j := i
		go func() {
			fmt.Printf("正确示例2 - 索引: %d\n", j)
		}()
	}

	time.Sleep(200 * time.Millisecond)

	// 3. 检查goroutine数量
	fmt.Printf("当前goroutine数量: %d\n", runtime.NumGoroutine())
}

// Channel基础
func channelBasics() {
	fmt.Println("\n=== Channel基础 ===")

	// Channel是goroutine之间通信的管道
	// 与Java对比：
	// Java: BlockingQueue, ExecutorService等
	// Go: channel提供了更直观的通信方式

	// 1. 无缓冲channel（同步通信）
	fmt.Println("--- 无缓冲channel ---")

	unbufferedCh := make(chan string)

	// 发送者goroutine
	go func() {
		fmt.Println("发送者：准备发送数据")
		unbufferedCh <- "Hello from goroutine" // 阻塞直到有接收者
		fmt.Println("发送者：数据已发送")
	}()

	// 接收者（主线程）
	time.Sleep(100 * time.Millisecond) // 模拟一些处理时间
	fmt.Println("接收者：准备接收数据")
	message := <-unbufferedCh // 阻塞直到有数据
	fmt.Printf("接收者：收到数据 - %s\n", message)

	// 2. 有缓冲channel（异步通信）
	fmt.Println("\n--- 有缓冲channel ---")

	bufferedCh := make(chan int, 3) // 缓冲区大小为3

	// 发送数据（不会阻塞，直到缓冲区满）
	bufferedCh <- 1
	bufferedCh <- 2
	bufferedCh <- 3
	fmt.Printf("已发送3个数据，channel长度: %d, 容量: %d\n", len(bufferedCh), cap(bufferedCh))

	// 接收数据
	for i := 0; i < 3; i++ {
		value := <-bufferedCh
		fmt.Printf("接收到: %d\n", value)
	}

	// 3. Channel方向（只读/只写）
	fmt.Println("\n--- Channel方向 ---")

	// 只写channel
	sendOnly := func(ch chan<- string) {
		ch <- "只能发送"
	}

	// 只读channel
	receiveOnly := func(ch <-chan string) string {
		return <-ch
	}

	// 双向channel
	ch := make(chan string, 1)
	sendOnly(ch)
	result := receiveOnly(ch)
	fmt.Printf("通过方向性channel传递: %s\n", result)

	// 4. 关闭channel
	fmt.Println("\n--- 关闭channel ---")

	dataCh := make(chan int, 5)

	// 发送数据并关闭channel
	go func() {
		for i := 1; i <= 5; i++ {
			dataCh <- i
		}
		close(dataCh) // 关闭channel
		fmt.Println("Channel已关闭")
	}()

	// 接收数据直到channel关闭
	for {
		value, ok := <-dataCh
		if !ok {
			fmt.Println("Channel已关闭，退出接收")
			break
		}
		fmt.Printf("接收到: %d\n", value)
	}

	// 使用range接收数据（更简洁）
	dataCh2 := make(chan string, 3)
	go func() {
		dataCh2 <- "Apple"
		dataCh2 <- "Banana"
		dataCh2 <- "Cherry"
		close(dataCh2)
	}()

	fmt.Println("使用range接收:")
	for item := range dataCh2 {
		fmt.Printf("  %s\n", item)
	}
}

// Select语句 - 多路复用
func selectStatement() {
	fmt.Println("\n=== Select语句 ===")

	// Select类似switch，但用于channel操作
	// 与Java对比：
	// Java: 没有直接对应的语法，需要使用NIO的Selector或其他机制
	// Go: select提供了直观的多channel选择

	// 1. 基本select
	fmt.Println("--- 基本select ---")

	ch1 := make(chan string)
	ch2 := make(chan string)

	// 第一个goroutine
	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "来自channel 1"
	}()

	// 第二个goroutine
	go func() {
		time.Sleep(200 * time.Millisecond)
		ch2 <- "来自channel 2"
	}()

	// 使用select等待任意一个channel
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Printf("收到ch1: %s\n", msg1)
		case msg2 := <-ch2:
			fmt.Printf("收到ch2: %s\n", msg2)
		}
	}

	// 2. Select with default
	fmt.Println("\n--- Select with default ---")

	quickCh := make(chan string)

	// 非阻塞发送
	select {
	case quickCh <- "快速消息":
		fmt.Println("消息发送成功")
	default:
		fmt.Println("Channel忙碌，使用默认行为")
	}

	// 非阻塞接收
	select {
	case msg := <-quickCh:
		fmt.Printf("快速接收: %s\n", msg)
	default:
		fmt.Println("没有数据可接收")
	}

	// 3. Select with timeout
	fmt.Println("\n--- Select with timeout ---")

	slowCh := make(chan string)

	go func() {
		time.Sleep(300 * time.Millisecond) // 模拟慢操作
		slowCh <- "慢操作完成"
	}()

	select {
	case result := <-slowCh:
		fmt.Printf("收到结果: %s\n", result)
	case <-time.After(200 * time.Millisecond): // 超时
		fmt.Println("操作超时")
	}

	// 4. 复杂的select示例
	fmt.Println("\n--- 复杂select示例 ---")

	workCh := make(chan int, 5)
	resultCh := make(chan string, 5)
	done := make(chan bool)

	// 生产者
	go func() {
		for i := 1; i <= 5; i++ {
			workCh <- i
			time.Sleep(50 * time.Millisecond)
		}
		close(workCh)
	}()

	// 消费者
	go func() {
		for {
			select {
			case work, ok := <-workCh:
				if !ok {
					done <- true
					return
				}
				time.Sleep(100 * time.Millisecond) // 模拟处理时间
				resultCh <- fmt.Sprintf("处理完成: %d", work)
			case <-time.After(500 * time.Millisecond):
				fmt.Println("工作超时")
				done <- true
				return
			}
		}
	}()

	// 结果收集器
	go func() {
		for {
			select {
			case result := <-resultCh:
				fmt.Printf("  结果: %s\n", result)
			case <-done:
				fmt.Println("所有工作完成")
				return
			}
		}
	}()

	time.Sleep(800 * time.Millisecond)
}

// 同步原语 - WaitGroup, Mutex等
func synchronizationPrimitives() {
	fmt.Println("\n=== 同步原语 ===")

	// 1. WaitGroup - 等待多个goroutine完成
	fmt.Println("--- WaitGroup ---")

	var wg sync.WaitGroup

	// 启动多个goroutine
	for i := 1; i <= 3; i++ {
		wg.Add(1) // 增加等待计数
		go func(id int) {
			defer wg.Done() // 完成时减少计数

			fmt.Printf("Worker %d 开始工作\n", id)
			time.Sleep(time.Duration(id*100) * time.Millisecond)
			fmt.Printf("Worker %d 完成工作\n", id)
		}(i)
	}

	fmt.Println("等待所有worker完成...")
	wg.Wait() // 等待所有goroutine完成
	fmt.Println("所有worker已完成")

	// 2. Mutex - 互斥锁
	fmt.Println("\n--- Mutex ---")

	var mutex sync.Mutex
	var counter int
	var wg2 sync.WaitGroup

	// 不安全的计数器（会产生竞态条件）
	unsafeIncrement := func() {
		for i := 0; i < 1000; i++ {
			counter++ // 不安全的操作
		}
	}

	// 先演示不安全的计数器问题
	fmt.Println("演示竞态条件问题:")
	counter = 0
	var wg0 sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg0.Add(1)
		go func() {
			defer wg0.Done()
			unsafeIncrement()
		}()
	}
	wg0.Wait()
	fmt.Printf("不安全计数器结果: %d (期望: 5000，但通常会小于5000)\n", counter)

	// 安全的计数器（使用mutex）
	safeIncrement := func() {
		defer wg2.Done()
		for i := 0; i < 1000; i++ {
			mutex.Lock()
			counter++ // 安全的操作
			mutex.Unlock()
		}
	}

	// 测试安全计数器
	counter = 0
	for i := 0; i < 5; i++ {
		wg2.Add(1)
		go safeIncrement()
	}
	wg2.Wait()
	fmt.Printf("安全计数器结果: %d (期望: 5000)\n", counter)

	// 3. RWMutex - 读写锁
	fmt.Println("\n--- RWMutex ---")

	var rwMutex sync.RWMutex
	var data = map[string]int{"counter": 0}
	var wg3 sync.WaitGroup

	// 读操作
	reader := func(id int) {
		defer wg3.Done()
		for i := 0; i < 3; i++ {
			rwMutex.RLock() // 读锁
			value := data["counter"]
			fmt.Printf("Reader %d: counter = %d\n", id, value)
			rwMutex.RUnlock()
			time.Sleep(50 * time.Millisecond)
		}
	}

	// 写操作
	writer := func(id int) {
		defer wg3.Done()
		for i := 0; i < 2; i++ {
			rwMutex.Lock() // 写锁
			data["counter"]++
			fmt.Printf("Writer %d: 增加counter到 %d\n", id, data["counter"])
			rwMutex.Unlock()
			time.Sleep(100 * time.Millisecond)
		}
	}

	// 启动多个读者和写者
	for i := 1; i <= 2; i++ {
		wg3.Add(1)
		go reader(i)
	}
	for i := 1; i <= 2; i++ {
		wg3.Add(1)
		go writer(i)
	}

	wg3.Wait()

	// 4. Once - 确保只执行一次
	fmt.Println("\n--- sync.Once ---")

	var once sync.Once
	var initData string

	initialize := func() {
		fmt.Println("执行初始化...")
		time.Sleep(100 * time.Millisecond)
		initData = "已初始化"
	}

	var wg4 sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg4.Add(1)
		go func(id int) {
			defer wg4.Done()
			fmt.Printf("Goroutine %d 尝试初始化\n", id)
			once.Do(initialize) // 只会执行一次
			fmt.Printf("Goroutine %d 看到数据: %s\n", id, initData)
		}(i)
	}
	wg4.Wait()
}

// 工作池模式
func workerPoolPattern() {
	fmt.Println("\n=== 工作池模式 ===")

	// 工作池是Go中常见的并发模式
	// 与Java对比：
	// Java: ThreadPoolExecutor, ExecutorService
	// Go: 使用goroutine和channel实现

	type Job struct {
		ID   int
		Data string
	}

	type Result struct {
		Job    Job
		Output string
		Error  error
	}

	// Worker函数
	worker := func(id int, jobs <-chan Job, results chan<- Result) {
		for job := range jobs {
			fmt.Printf("Worker %d 开始处理Job %d\n", id, job.ID)

			// 模拟工作
			time.Sleep(time.Duration(rand.Intn(200)) * time.Millisecond)

			// 模拟偶尔的错误
			var err error
			output := fmt.Sprintf("处理结果: %s", job.Data)
			if rand.Float32() < 0.2 { // 20%的错误率
				err = fmt.Errorf("Job %d 处理失败", job.ID)
				output = ""
			}

			results <- Result{
				Job:    job,
				Output: output,
				Error:  err,
			}

			fmt.Printf("Worker %d 完成Job %d\n", id, job.ID)
		}
	}

	// 创建channel
	jobs := make(chan Job, 100)
	results := make(chan Result, 100)

	// 启动worker池
	numWorkers := 3
	for w := 1; w <= numWorkers; w++ {
		go worker(w, jobs, results)
	}

	// 发送任务
	numJobs := 9
	go func() {
		for j := 1; j <= numJobs; j++ {
			jobs <- Job{
				ID:   j,
				Data: fmt.Sprintf("数据-%d", j),
			}
		}
		close(jobs)
	}()

	// 收集结果
	successCount := 0
	errorCount := 0
	for r := 1; r <= numJobs; r++ {
		result := <-results
		if result.Error != nil {
			fmt.Printf("错误: %v\n", result.Error)
			errorCount++
		} else {
			fmt.Printf("成功: %s\n", result.Output)
			successCount++
		}
	}

	fmt.Printf("工作池完成: 成功 %d, 失败 %d\n", successCount, errorCount)
}

// Context的使用
func contextUsage() {
	fmt.Println("\n=== Context使用 ===")

	// Context用于控制goroutine的生命周期
	// 与Java对比：
	// Java: CompletableFuture.cancel(), Thread.interrupt()
	// Go: context.Context提供统一的取消和超时机制

	// 1. 带超时的Context
	fmt.Println("--- 超时Context ---")

	timeoutWork := func(ctx context.Context, name string) {
		select {
		case <-time.After(200 * time.Millisecond):
			fmt.Printf("%s: 工作完成\n", name)
		case <-ctx.Done():
			fmt.Printf("%s: 被取消 - %v\n", name, ctx.Err())
		}
	}

	// 100ms超时
	ctx1, cancel1 := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel1()

	go timeoutWork(ctx1, "快速任务")
	time.Sleep(150 * time.Millisecond)

	// 300ms超时
	ctx2, cancel2 := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel2()

	go timeoutWork(ctx2, "慢速任务")
	time.Sleep(350 * time.Millisecond)

	// 2. 手动取消Context
	fmt.Println("\n--- 手动取消Context ---")

	cancelWork := func(ctx context.Context, name string) {
		for i := 0; i < 10; i++ {
			select {
			case <-ctx.Done():
				fmt.Printf("%s: 在步骤%d被取消\n", name, i)
				return
			default:
				fmt.Printf("%s: 执行步骤%d\n", name, i)
				time.Sleep(50 * time.Millisecond)
			}
		}
		fmt.Printf("%s: 全部完成\n", name)
	}

	ctx3, cancel3 := context.WithCancel(context.Background())

	go cancelWork(ctx3, "可取消任务")

	// 200ms后取消
	time.Sleep(200 * time.Millisecond)
	fmt.Println("发送取消信号...")
	cancel3()
	time.Sleep(100 * time.Millisecond)

	// 3. 带值的Context
	fmt.Println("\n--- 带值的Context ---")

	type requestIDKey string

	processRequest := func(ctx context.Context) {
		if requestID := ctx.Value(requestIDKey("requestID")); requestID != nil {
			fmt.Printf("处理请求: %v\n", requestID)
		} else {
			fmt.Println("没有请求ID")
		}

		if userID := ctx.Value("userID"); userID != nil {
			fmt.Printf("用户ID: %v\n", userID)
		}
	}

	// 创建带值的context
	ctx4 := context.WithValue(context.Background(), requestIDKey("requestID"), "req-123")
	ctx5 := context.WithValue(ctx4, "userID", "user-456")

	processRequest(ctx5)

	// 4. Context链
	fmt.Println("\n--- Context链 ---")

	// 创建带值和超时的context链
	rootCtx := context.Background()
	valueCtx := context.WithValue(rootCtx, "service", "user-service")
	timeoutCtx, cancel := context.WithTimeout(valueCtx, 100*time.Millisecond)
	defer cancel()

	chainWork := func(ctx context.Context) {
		service := ctx.Value("service")
		fmt.Printf("服务: %v\n", service)

		select {
		case <-time.After(150 * time.Millisecond):
			fmt.Println("链式工作完成")
		case <-ctx.Done():
			fmt.Printf("链式工作被取消: %v\n", ctx.Err())
		}
	}

	chainWork(timeoutCtx)
}

// 管道模式
func pipelinePattern() {
	fmt.Println("\n=== 管道模式 ===")

	// 管道模式将数据处理分解为多个阶段
	// 与Java对比：
	// Java: Stream API的管道操作
	// Go: 使用channel连接不同处理阶段

	// 阶段1：数据生成
	generator := func() <-chan int {
		out := make(chan int)
		go func() {
			defer close(out)
			for i := 1; i <= 10; i++ {
				out <- i
				time.Sleep(50 * time.Millisecond)
			}
		}()
		return out
	}

	// 阶段2：数据转换（平方）
	square := func(in <-chan int) <-chan int {
		out := make(chan int)
		go func() {
			defer close(out)
			for n := range in {
				out <- n * n
			}
		}()
		return out
	}

	// 阶段3：数据过滤（只要偶数）
	evenFilter := func(in <-chan int) <-chan int {
		out := make(chan int)
		go func() {
			defer close(out)
			for n := range in {
				if n%2 == 0 {
					out <- n
				}
			}
		}()
		return out
	}

	// 阶段4：数据收集
	collector := func(in <-chan int) []int {
		var results []int
		for n := range in {
			results = append(results, n)
		}
		return results
	}

	// 构建管道
	fmt.Println("构建数据处理管道...")
	numbers := generator()
	squared := square(numbers)
	filtered := evenFilter(squared)
	results := collector(filtered)

	fmt.Printf("管道处理结果: %v\n", results)

	// 扇入扇出模式
	fmt.Println("\n--- 扇入扇出模式 ---")

	// 扇出：一个输入分发到多个worker
	fanOut := func(in <-chan int, workers int) []<-chan int {
		channels := make([]<-chan int, workers)
		for i := 0; i < workers; i++ {
			out := make(chan int)
			channels[i] = out

			go func() {
				defer close(out)
				for n := range in {
					// 模拟处理时间
					time.Sleep(100 * time.Millisecond)
					out <- n * 2 // 处理数据
				}
			}()
		}
		return channels
	}

	// 扇入：多个输出合并到一个channel
	fanIn := func(channels ...<-chan int) <-chan int {
		out := make(chan int)
		var wg sync.WaitGroup

		output := func(c <-chan int) {
			defer wg.Done()
			for n := range c {
				out <- n
			}
		}

		wg.Add(len(channels))
		for _, c := range channels {
			go output(c)
		}

		go func() {
			wg.Wait()
			close(out)
		}()

		return out
	}

	// 使用扇入扇出
	input := make(chan int, 5)
	go func() {
		defer close(input)
		for i := 1; i <= 5; i++ {
			input <- i
		}
	}()

	// 扇出到3个worker
	workers := fanOut(input, 3)

	// 扇入合并结果
	output := fanIn(workers...)

	fmt.Println("扇入扇出结果:")
	for result := range output {
		fmt.Printf("  处理结果: %d\n", result)
	}
}

func main() {
	fmt.Println("=== Go语言并发编程详解 ===")
	fmt.Println("本文件演示Go语言的并发特性和模式")

	// 设置随机种子
	rand.Seed(time.Now().UnixNano())

	goroutineBasics()
	channelBasics()
	selectStatement()
	synchronizationPrimitives()
	workerPoolPattern()
	contextUsage()
	pipelinePattern()

	fmt.Println("\n=== 并发编程总结 ===")
	fmt.Println("1. Goroutine：轻量级线程，go关键字启动")
	fmt.Println("2. Channel：goroutine间通信的管道")
	fmt.Println("3. Select：多channel的多路复用")
	fmt.Println("4. 同步原语：WaitGroup, Mutex, RWMutex, Once")
	fmt.Println("5. Context：控制goroutine生命周期")
	fmt.Println("6. 常见模式：工作池、管道、扇入扇出")
	fmt.Println("7. CSP模型：通过通信来共享内存")
}

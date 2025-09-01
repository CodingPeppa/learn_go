// 03_functions.go - Go语言函数详解
// 这个文件介绍Go语言的函数定义、参数传递、返回值等概念

package main

import (
	"fmt"
	"strings"
)

// 基本函数定义
// 与Java对比：
// Java: public static int add(int a, int b) { return a + b; }
// Go: func add(a, b int) int { return a + b }
func add(a, b int) int {
	return a + b
}

// 多个参数的简化写法（相同类型的参数可以只写一次类型）
func multiply(a, b, c int) int {
	return a * b * c
}

// 多返回值函数（Go特有，Java需要使用对象包装）
// Java需要创建一个类来返回多个值，或者使用数组/集合
// Go可以直接返回多个值
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("除数不能为零")
	}
	return a / b, nil
}

// 命名返回值（Go特有）
// 返回值可以像变量一样命名，函数结束时自动返回
func rectangle(length, width float64) (area, perimeter float64) {
	area = length * width
	perimeter = 2 * (length + width)
	return // 等价于 return area, perimeter
}

// 可变参数函数（类似Java的varargs）
// Java: public static int sum(int... numbers)
// Go: func sum(numbers ...int) int
func sum(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

// 可变参数和普通参数混合
func greetAll(greeting string, names ...string) string {
	if len(names) == 0 {
		return greeting + " 没有人"
	}
	return greeting + " " + strings.Join(names, ", ")
}

// 函数作为参数（高阶函数）
// Java: 可以使用Function接口或lambda表达式
// Go: 直接使用函数类型
func calculate(a, b int, operation func(int, int) int) int {
	return operation(a, b)
}

// 函数作为返回值
func getOperation(op string) func(int, int) int {
	switch op {
	case "+":
		return add
	case "*":
		return func(a, b int) int { return a * b } // 匿名函数
	default:
		return func(a, b int) int { return 0 }
	}
}

// 闭包（Closure）
// Java: 可以使用lambda表达式实现类似功能
// Go: 函数可以访问外部作用域的变量
func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// 递归函数
func factorial(n int) int {
	if n <= 1 {
		return 1
	}
	return n * factorial(n-1)
}

// 斐波那契数列（递归实现）
func fibonacci(n int) int {
	if n <= 1 {
		return n
	}
	return fibonacci(n-1) + fibonacci(n-2)
}

// 斐波那契数列（迭代实现，更高效）
func fibonacciIterative(n int) int {
	if n <= 1 {
		return n
	}
	a, b := 0, 1
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}
	return b
}

// defer和函数的结合使用
func deferExample() {
	fmt.Println("\n=== defer和函数 ===")

	// defer延迟执行，常用于资源清理
	fmt.Println("开始执行")
	defer fmt.Println("函数即将结束") // 最后执行

	// defer可以修改命名返回值
	defer func() {
		fmt.Println("defer中的匿名函数")
	}()

	fmt.Println("正在执行业务逻辑")
}

// 方法值和方法表达式
type Calculator struct {
	name string
}

// 方法（method）- 带接收者的函数
// Java: 类的方法，通过对象调用
// Go: 可以为任何类型定义方法
func (c Calculator) Add(a, b int) int {
	fmt.Printf("%s 正在计算 %d + %d\n", c.name, a, b)
	return a + b
}

// 指针接收者方法
func (c *Calculator) SetName(name string) {
	c.name = name
}

// 演示各种函数用法
func demonstrateFunctions() {
	fmt.Println("=== 基本函数 ===")

	// 基本函数调用
	result := add(3, 5)
	fmt.Printf("add(3, 5) = %d\n", result)

	// 多返回值
	quotient, err := divide(10, 3)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		fmt.Printf("divide(10, 3) = %.2f\n", quotient)
	}

	// 命名返回值
	area, perimeter := rectangle(5, 3)
	fmt.Printf("rectangle(5, 3): area=%.1f, perimeter=%.1f\n", area, perimeter)

	// 可变参数
	fmt.Printf("sum(1, 2, 3, 4, 5) = %d\n", sum(1, 2, 3, 4, 5))

	// 传递切片给可变参数函数
	numbers := []int{10, 20, 30}
	fmt.Printf("sum(numbers...) = %d\n", sum(numbers...))

	// 混合参数
	greeting := greetAll("你好", "张三", "李四", "王五")
	fmt.Println(greeting)

	fmt.Println("\n=== 高阶函数 ===")

	// 函数作为参数
	fmt.Printf("calculate(8, 3, add) = %d\n", calculate(8, 3, add))
	fmt.Printf("calculate(8, 3, multiply) = %d\n", calculate(8, 3, func(a, b int) int { return a * b }))

	// 函数作为返回值
	addOp := getOperation("+")
	mulOp := getOperation("*")
	fmt.Printf("addOp(4, 5) = %d\n", addOp(4, 5))
	fmt.Printf("mulOp(4, 5) = %d\n", mulOp(4, 5))

	fmt.Println("\n=== 闭包 ===")

	// 闭包示例
	counter1 := counter()
	counter2 := counter()

	fmt.Printf("counter1: %d\n", counter1()) // 1
	fmt.Printf("counter1: %d\n", counter1()) // 2
	fmt.Printf("counter2: %d\n", counter2()) // 1 (独立的计数器)
	fmt.Printf("counter1: %d\n", counter1()) // 3

	fmt.Println("\n=== 递归函数 ===")

	// 阶乘
	fmt.Printf("factorial(5) = %d\n", factorial(5))
	fmt.Printf("factorial(0) = %d\n", factorial(0))

	// 斐波那契数列
	fmt.Print("斐波那契数列前10项: ")
	for i := 0; i < 10; i++ {
		fmt.Printf("%d ", fibonacciIterative(i))
	}
	fmt.Println()

	fmt.Println("\n=== 方法 ===")

	// 方法调用
	calc := Calculator{name: "我的计算器"}
	result = calc.Add(10, 20)
	fmt.Printf("计算结果: %d\n", result)

	// 修改接收者
	calc.SetName("高级计算器")
	calc.Add(15, 25)
}

// 匿名函数和立即执行函数
func anonymousFunctions() {
	fmt.Println("\n=== 匿名函数 ===")

	// 匿名函数赋值给变量
	// Java: Function<Integer, Integer> square = x -> x * x;
	// Go: square := func(x int) int { return x * x }
	square := func(x int) int {
		return x * x
	}
	fmt.Printf("square(5) = %d\n", square(5))

	// 立即执行函数表达式（IIFE）
	// Java: 没有直接对应的语法
	result := func(a, b int) int {
		return a + b
	}(10, 20)
	fmt.Printf("IIFE result = %d\n", result)

	// 在goroutine中使用匿名函数（后续章节会详细介绍）
	func() {
		fmt.Println("匿名函数执行")
	}()
}

// 错误处理模式
func errorHandlingPatterns() {
	fmt.Println("\n=== 错误处理模式 ===")

	// Go的错误处理模式：返回error类型
	// Java: 使用异常（try-catch）
	// Go: 显式检查错误返回值

	// 1. 基本错误检查
	if result, err := divide(10, 0); err != nil {
		fmt.Printf("除法错误: %v\n", err)
	} else {
		fmt.Printf("除法结果: %.2f\n", result)
	}

	// 2. 简化错误检查
	checkAndPrint := func(value float64, err error, operation string) {
		if err != nil {
			fmt.Printf("%s 错误: %v\n", operation, err)
		} else {
			fmt.Printf("%s 结果: %.2f\n", operation, value)
		}
	}

	// 正确的调用方式：先获取返回值，再传递给checkAndPrint
	value1, err1 := divide(20, 4)
	checkAndPrint(value1, err1, "20除以4")

	value2, err2 := divide(15, 0)
	checkAndPrint(value2, err2, "15除以0")
}

// 函数类型和接口
func functionTypesAndInterfaces() {
	fmt.Println("\n=== 函数类型和接口 ===")

	// 定义函数类型
	type BinaryOperation func(int, int) int

	// 函数类型变量
	var op BinaryOperation
	op = add
	fmt.Printf("使用函数类型: %d\n", op(5, 3))

	// 函数切片
	operations := []BinaryOperation{
		add,
		func(a, b int) int { return a - b },
		func(a, b int) int { return a * b },
	}

	fmt.Print("函数切片执行结果: ")
	for i, operation := range operations {
		result := operation(8, 2)
		fmt.Printf("[%d]=%d ", i, result)
	}
	fmt.Println()
}

// 性能相关的函数技巧
func performanceTips() {
	fmt.Println("\n=== 性能优化技巧 ===")

	// 1. 避免不必要的函数调用
	// 缓存计算结果
	memoizedFib := func() func(int) int {
		cache := make(map[int]int)
		var fib func(int) int
		fib = func(n int) int {
			if n <= 1 {
				return n
			}
			if val, exists := cache[n]; exists {
				return val
			}
			cache[n] = fib(n-1) + fib(n-2)
			return cache[n]
		}
		return fib
	}()

	// 测试性能差异
	n := 40
	fmt.Printf("fibonacci(%d) = %d (迭代版本)\n", n, fibonacciIterative(n))
	fmt.Printf("fibonacci(%d) = %d (缓存版本)\n", n, memoizedFib(n))

	// 2. 合理使用指针参数（避免大结构体的值拷贝）
	type LargeStruct struct {
		data [1000]int
	}

	// 值传递（会拷贝整个结构体）
	processValue := func(ls LargeStruct) {
		// 处理逻辑
	}

	// 指针传递（只传递指针，不拷贝数据）
	processPointer := func(ls *LargeStruct) {
		// 处理逻辑
	}

	ls := LargeStruct{}
	processValue(ls)    // 低效：拷贝1000个int
	processPointer(&ls) // 高效：只传递指针

	fmt.Println("性能优化：使用指针传递大结构体")
}

func main() {
	fmt.Println("=== Go语言函数详解 ===")
	fmt.Println("本文件演示Go语言函数的各种特性和用法")

	demonstrateFunctions()
	deferExample()
	anonymousFunctions()
	errorHandlingPatterns()
	functionTypesAndInterfaces()
	performanceTips()

	fmt.Println("\n=== 函数特性总结 ===")
	fmt.Println("1. 多返回值：Go可以返回多个值，常用于错误处理")
	fmt.Println("2. 命名返回值：返回值可以命名，提高代码可读性")
	fmt.Println("3. 可变参数：使用...语法支持可变数量参数")
	fmt.Println("4. 高阶函数：函数可以作为参数和返回值")
	fmt.Println("5. 闭包：函数可以访问外部作用域变量")
	fmt.Println("6. 方法：为类型定义方法，支持值和指针接收者")
	fmt.Println("7. defer：延迟执行，确保资源清理")
	fmt.Println("8. 错误处理：使用多返回值进行错误处理")
}

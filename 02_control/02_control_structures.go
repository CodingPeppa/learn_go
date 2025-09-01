// 02_control_structures.go - Go语言控制结构
// 这个文件介绍Go语言的条件语句、循环语句等控制结构

package main

import (
	"fmt"
	"math/rand"
	"time"
)

// if语句 - 条件判断
func ifStatements() {
	fmt.Println("=== if语句 ===")

	age := 20
	score := 85

	// 基本if语句
	// 与Java对比：
	// Java: if (age >= 18) { ... }
	// Go: if age >= 18 { ... } （不需要圆括号）
	if age >= 18 {
		fmt.Println("已成年")
	}

	// if-else语句
	if score >= 90 {
		fmt.Println("优秀")
	} else if score >= 80 {
		fmt.Println("良好")
	} else if score >= 60 {
		fmt.Println("及格")
	} else {
		fmt.Println("不及格")
	}

	// Go特有：if语句可以包含初始化语句
	// Java没有这种语法，需要在if之前单独声明变量
	if num := 42; num%2 == 0 {
		fmt.Printf("%d 是偶数\n", num)
	} else {
		fmt.Printf("%d 是奇数\n", num)
	}
	// 注意：num变量的作用域仅在if语句块内

	// 检查错误的常见模式（Go特有）
	// Java通常使用异常处理，Go使用错误值
	if value, err := divide(10, 2); err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		fmt.Printf("结果: %.2f\n", value)
	}
}

// switch语句 - 多路分支
func switchStatements() {
	fmt.Println("\n=== switch语句 ===")

	// 基本switch语句
	// 与Java对比：
	// Java: switch需要break语句防止fall-through
	// Go: 默认break，如果需要fall-through需要使用fallthrough关键字
	day := 3
	switch day {
	case 1:
		fmt.Println("星期一")
	case 2:
		fmt.Println("星期二")
	case 3:
		fmt.Println("星期三")
	case 4:
		fmt.Println("星期四")
	case 5:
		fmt.Println("星期五")
	case 6, 7: // Go支持多个case值（Java 14+也支持）
		fmt.Println("周末")
	default:
		fmt.Println("无效的日期")
	}

	// switch with expression（带表达式的switch）
	score := 85
	switch { // 没有表达式，相当于 switch true
	case score >= 90:
		fmt.Println("等级: A")
	case score >= 80:
		fmt.Println("等级: B")
	case score >= 70:
		fmt.Println("等级: C")
	case score >= 60:
		fmt.Println("等级: D")
	default:
		fmt.Println("等级: F")
	}

	// switch with initialization（带初始化的switch）
	switch hour := time.Now().Hour(); {
	case hour < 6:
		fmt.Println("凌晨")
	case hour < 12:
		fmt.Println("上午")
	case hour < 18:
		fmt.Println("下午")
	default:
		fmt.Println("晚上")
	}

	// type switch（类型切换，Go特有）
	// Java没有直接对应的语法，需要使用instanceof
	var x interface{} = "hello"
	switch v := x.(type) {
	case string:
		fmt.Printf("字符串: %s, 长度: %d\n", v, len(v))
	case int:
		fmt.Printf("整数: %d\n", v)
	case bool:
		fmt.Printf("布尔值: %t\n", v)
	default:
		fmt.Printf("未知类型: %T\n", v)
	}

	// fallthrough示例（不推荐使用）
	n := 1
	switch n {
	case 1:
		fmt.Print("一")
		fallthrough // 会继续执行下一个case
	case 2:
		fmt.Print("二")
		fallthrough
	case 3:
		fmt.Println("三")
	}
}

// for循环 - Go只有一种循环语句
func forLoops() {
	fmt.Println("\n=== for循环 ===")

	// 1. 传统的三部分for循环
	// 与Java相同：for (int i = 0; i < 5; i++)
	fmt.Print("传统for循环: ")
	for i := 0; i < 5; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// 2. while风格的for循环
	// Java: while (condition) { ... }
	// Go: for condition { ... }
	fmt.Print("while风格: ")
	j := 0
	for j < 3 {
		fmt.Printf("%d ", j)
		j++
	}
	fmt.Println()

	// 3. 无限循环
	// Java: while (true) { ... } 或 for (;;) { ... }
	// Go: for { ... }
	fmt.Print("无限循环（带break）: ")
	k := 0
	for {
		if k >= 3 {
			break
		}
		fmt.Printf("%d ", k)
		k++
	}
	fmt.Println()

	// 4. range循环（Go特有，类似Java的增强for循环）
	// Java: for (String item : items) { ... }
	// Go: for index, value := range items { ... }

	// 遍历数组/切片
	numbers := []int{10, 20, 30, 40, 50}
	fmt.Print("range遍历切片: ")
	for index, value := range numbers {
		fmt.Printf("index:%d value:%d ", index, value)
	}
	fmt.Println()

	// 只要索引
	fmt.Print("只要索引: ")
	for index := range numbers {
		fmt.Printf("%d ", index)
	}
	fmt.Println()

	// 只要值（使用空白标识符_忽略索引）
	fmt.Print("只要值: ")
	for _, value := range numbers {
		fmt.Printf("%d ", value)
	}
	fmt.Println()

	// 遍历字符串（按rune遍历）
	fmt.Print("遍历字符串: ")
	for index, char := range "Hello世界" {
		fmt.Printf("[%d:%c] ", index, char)
	}
	fmt.Println()

	// 遍历map
	person := map[string]int{"张三": 25, "李四": 30, "王五": 28}
	fmt.Println("遍历map:")
	for name, age := range person {
		fmt.Printf("  %s: %d岁\n", name, age)
	}

	// continue和break的使用
	fmt.Print("continue和break示例: ")
	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			continue // 跳过偶数
		}
		if i > 7 {
			break // i大于7时退出循环
		}
		fmt.Printf("%d ", i)
	}
	fmt.Println()
}

// 嵌套循环和标签
func nestedLoopsAndLabels() {
	fmt.Println("\n=== 嵌套循环和标签 ===")

	// Go支持标签，可以用于多层循环的控制
	// Java也支持标签，语法类似
	fmt.Println("查找第一个乘积大于20的组合:")

OuterLoop: // 标签名
	for i := 1; i <= 5; i++ {
		for j := 1; j <= 5; j++ {
			product := i * j
			if product > 20 {
				fmt.Printf("找到: %d * %d = %d\n", i, j, product)
				break OuterLoop // 跳出外层循环
			}
		}
	}

	// 使用标签的continue
	fmt.Println("跳过乘积为偶数的外层循环:")
OuterLoop2:
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			if (i*j)%2 == 0 {
				fmt.Printf("跳过 i=%d 的外层循环\n", i)
				continue OuterLoop2
			}
			fmt.Printf("%d*%d=%d ", i, j, i*j)
		}
		fmt.Println()
	}
}

// defer语句 - Go特有的延迟执行
func deferStatement() {
	fmt.Println("\n=== defer语句 ===")

	// defer类似Java的finally，但更灵活
	// Java: try { ... } finally { cleanup(); }
	// Go: defer cleanup()

	fmt.Println("defer执行顺序演示（后进先出）:")
	defer fmt.Println("第一个defer")
	defer fmt.Println("第二个defer")
	defer fmt.Println("第三个defer")

	// defer常用于资源清理
	fmt.Println("模拟文件操作:")

	// 模拟打开文件
	fmt.Println("打开文件")
	defer fmt.Println("关闭文件") // 函数返回时自动执行

	// 模拟数据库连接
	fmt.Println("连接数据库")
	defer fmt.Println("关闭数据库连接")

	fmt.Println("执行业务逻辑")

	// defer with 03_function call
	defer func() {
		fmt.Println("匿名函数defer")
	}()

	fmt.Println("函数即将结束")
	// defer语句会在这里按照后进先出的顺序执行
}

// panic和recover - Go的异常处理机制
func panicAndRecover() {
	fmt.Println("\n=== panic和recover ===")

	// Go不使用try-catch，而是使用panic和recover
	// Java: try { ... } catch (Exception e) { ... }
	// Go: defer func() { if r := recover(); r != nil { ... } }()

	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("捕获到panic: %v\n", r)
		}
	}()

	fmt.Println("正常执行")

	// 模拟可能发生panic的情况
	arr := []int{1, 2, 3}
	fmt.Printf("访问arr[1]: %d\n", arr[1])

	// 这会引发panic，但会被recover捕获
	// fmt.Printf("访问arr[5]: %d\n", arr[5])  // 取消注释会引发panic

	fmt.Println("函数正常结束")
}

// 实际应用示例：猜数字游戏
func guessingGame() {
	fmt.Println("\n=== 猜数字游戏示例 ===")

	// 生成1-100的随机数
	rand.Seed(time.Now().UnixNano())
	target := rand.Intn(100) + 1

	fmt.Println("我想了一个1到100之间的数字")
	fmt.Println("你有5次机会猜中它！")

	for attempts := 1; attempts <= 5; attempts++ {
		// 模拟用户输入（实际应用中可以使用fmt.Scanf）
		guess := rand.Intn(100) + 1 // 模拟随机猜测
		fmt.Printf("第%d次猜测: %d\n", attempts, guess)

		switch {
		case guess == target:
			fmt.Printf("🎉 恭喜！你猜对了！答案就是 %d\n", target)
			return
		case guess < target:
			fmt.Println("太小了！")
		case guess > target:
			fmt.Println("太大了！")
		}

		if attempts == 5 {
			fmt.Printf("😞 游戏结束！正确答案是 %d\n", target)
		}
	}
}

// goto语句（不推荐使用）
func gotoStatement() {
	fmt.Println("\n=== goto语句（不推荐）===")

	// Go支持goto，但不推荐使用
	// Java没有goto（goto是保留字但未实现）

	i := 0
Loop:
	fmt.Printf("i = %d\n", i)
	i++
	if i < 3 {
		goto Loop
	}

	fmt.Println("goto循环结束")
}

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("除数不能为零")
	}
	return a / b, nil
}

func main() {
	fmt.Println("=== Go语言控制结构详解 ===")
	fmt.Println("本文件演示各种控制结构的使用方法")

	ifStatements()
	switchStatements()
	forLoops()
	nestedLoopsAndLabels()
	deferStatement()
	panicAndRecover()
	guessingGame()
	gotoStatement()

	fmt.Println("\n=== 控制结构总结 ===")
	fmt.Println("1. if语句：不需要圆括号，支持初始化语句")
	fmt.Println("2. switch语句：默认break，支持类型切换")
	fmt.Println("3. for循环：Go唯一的循环语句，支持range遍历")
	fmt.Println("4. defer：延迟执行，常用于资源清理")
	fmt.Println("5. panic/recover：Go的异常处理机制")
}

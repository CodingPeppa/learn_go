// 这个文件介绍Go语言的基本语法结构

package main

import (
	"fmt"
	"math"
	"strings"
)

// Go的包声明：每个Go文件都必须以package声明开始
// 与Java不同：Java的package是用来组织类的，而Go的package是组织函数的
// Java: package com.example; (通常基于目录结构)
// Go: package main (main包表示这是一个可执行程序)

// 导入包的方式
// 与Java对比：
// Java: import java.util.List; import java.util.ArrayList;
// Go: import "fmt" 或者使用圆括号导入多个包

// 变量声明 - Go有多种变量声明方式
func variableDeclaration() {
	fmt.Println("=== 变量声明 ===")

	// 方式1: var 关键字声明（类似Java但类型在后面）
	// Java: int age = 25;
	// Go: var age int = 25
	var age int = 25
	var name string = "张三"

	// 方式2: var声明并让Go推断类型
	// Java没有类型推断（Java 10之前），Java 10+: var name = "张三";
	var height = 175.5   // Go自动推断为float64
	var isStudent = true // Go自动推断为bool

	// 方式3: 短变量声明（只能在函数内使用）
	// 这是Go特有的语法，Java没有类似的
	weight := 65.5
	city := "北京"

	// 方式4: 多变量声明
	// Java需要分别声明：int x = 1; int y = 2;
	// Go可以同时声明多个
	var x, y int = 1, 2
	a, b := 3, 4

	fmt.Printf("age: %d, name: %s\n", age, name)
	fmt.Printf("height: %.1f, isStudent: %t\n", height, isStudent)
	fmt.Printf("weight: %.1f, city: %s\n", weight, city)
	fmt.Printf("x: %d, y: %d, a: %d, b: %d\n", x, y, a, b)
}

// 常量声明
func constantDeclaration() {
	fmt.Println("\n=== 常量声明 ===")

	// 单个常量声明
	// Java: final int MAX_SIZE = 100; 或 static final int MAX_SIZE = 100;
	// Go: const MAX_SIZE = 100
	const MAX_SIZE = 100
	const PI = 3.14159

	// 多个常量声明
	const (
		USERNAME = "admin"
		PASSWORD = "123456"
		VERSION  = "1.0.0"
	)

	// iota：Go特有的常量生成器（Java没有类似功能）
	// 在Java中需要手动设置枚举值
	const (
		MONDAY    = iota // 0
		TUESDAY          // 1
		WEDNESDAY        // 2
		THURSDAY         // 3
		FRIDAY           // 4
	)

	// iota高级用法1：跳过某些值
	const (
		_  = iota             // 跳过 0
		KB = 1 << (10 * iota) // 1024 (1 << 10)
		MB = 1 << (10 * iota) // 1048576 (1 << 20)
		GB = 1 << (10 * iota) // 1073741824 (1 << 30)
	)

	// iota高级用法2：位操作权限
	const (
		PermissionRead    = 1 << iota // 1 (二进制: 001)
		PermissionWrite               // 2 (二进制: 010)
		PermissionExecute             // 4 (二进制: 100)
		PermissionDelete              // 8 (二进制: 1000)
	)

	// iota高级用法3：状态常量
	const (
		StatusPending = iota
		StatusRunning
		StatusCompleted
		StatusFailed
	)

	// 每个新的const块，iota都重新从0开始
	const (
		ProtocolHTTP  = iota // 0 (重新开始)
		ProtocolHTTPS        // 1
		ProtocolFTP          // 2
		ProtocolSSH          // 3
	)

	fmt.Printf("MAX_SIZE: %d, PI: %.5f\n", MAX_SIZE, PI)
	fmt.Printf("USERNAME: %s, VERSION: %s\n", USERNAME, VERSION)
	fmt.Printf("MONDAY: %d, FRIDAY: %d\n", MONDAY, FRIDAY)

	// 演示高级iota用法
	fmt.Printf("存储单位: KB=%d, MB=%d, GB=%d\n", KB, MB, GB)
	fmt.Printf("权限位: 读=%d, 写=%d, 执行=%d, 删除=%d\n",
		PermissionRead, PermissionWrite, PermissionExecute, PermissionDelete)
	fmt.Printf("状态: 等待=%d, 运行=%d, 完成=%d, 失败=%d\n",
		StatusPending, StatusRunning, StatusCompleted, StatusFailed)
	fmt.Printf("协议: HTTP=%d, HTTPS=%d, FTP=%d, SSH=%d\n",
		ProtocolHTTP, ProtocolHTTPS, ProtocolFTP, ProtocolSSH)

	// 位运算权限组合示例
	readWrite := PermissionRead | PermissionWrite
	fmt.Printf("读写权限组合: %d (二进制: %b)\n", readWrite, readWrite)

	// 检查权限
	if readWrite&PermissionRead != 0 {
		fmt.Println("具有读权限")
	}
	if readWrite&PermissionExecute == 0 {
		fmt.Println("没有执行权限")
	}
}

// 基本数据类型
func basicDataTypes() {
	fmt.Println("\n=== 基本数据类型 ===")

	// 整数类型（比Java更详细的分类）
	// Java只有：byte(8位), short(16位), int(32位), long(64位)
	// Go有：int8, int16, int32, int64, uint8, uint16, uint32, uint64
	var i8 int8 = 127     // -128 到 127
	var ui8 uint8 = 255   // 0 到 255
	var i16 int16 = 32767 // -32768 到 32767
	var i32 int32 = 2147483647
	var i64 int64 = 9223372036854775807

	// int和uint的大小取决于平台（32位或64位）
	var i int = 100
	var ui uint = 200

	// 浮点数类型
	// Java: float(32位), double(64位)
	// Go: float32, float64
	var f32 float32 = 3.14
	var f64 float64 = 3.14159265359

	// 布尔类型
	// Java: boolean
	// Go: bool
	var isActive bool = true

	// 字符串类型
	// Java: String（引用类型）
	// Go: string（值类型，UTF-8编码）
	var message string = "Hello, 世界!"

	// 字符类型
	// Java: char（16位Unicode）
	// Go: rune（int32的别名，表示Unicode代码点）
	var ch rune = '中'

	fmt.Printf("整数: i8=%d, ui8=%d, i16=%d\n", i8, ui8, i16)
	fmt.Printf("整数: i32=%d, i64=%d\n", i32, i64)
	fmt.Printf("整数: i=%d, ui=%d\n", i, ui)
	fmt.Printf("浮点: f32=%.2f, f64=%.10f\n", f32, f64)
	fmt.Printf("布尔: isActive=%t\n", isActive)
	fmt.Printf("字符串: message=%s\n", message)
	fmt.Printf("字符: ch=%c (Unicode: %d)\n", ch, ch)
}

// 运算符
func operators() {
	fmt.Println("\n=== 运算符 ===")

	a, b := 10, 3

	// 算术运算符（与Java基本相同）
	fmt.Printf("算术运算: a=%d, b=%d\n", a, b)
	fmt.Printf("a + b = %d\n", a+b)  // 加法
	fmt.Printf("a - b = %d\n", a-b)  // 减法
	fmt.Printf("a * b = %d\n", a*b)  // 乘法
	fmt.Printf("a / b = %d\n", a/b)  // 除法（整数除法）
	fmt.Printf("a %% b = %d\n", a%b) // 取模

	// 自增自减运算符
	// Java: 支持前缀和后缀（++i, i++）
	// Go: 只支持后缀，且是语句不是表达式
	x := 5
	x++ // 等价于 x = x + 1
	fmt.Printf("x++ 后 x = %d\n", x)
	x-- // 等价于 x = x - 1
	fmt.Printf("x-- 后 x = %d\n", x)

	// 比较运算符（与Java相同）
	fmt.Printf("比较运算:\n")
	fmt.Printf("a == b: %t\n", a == b)
	fmt.Printf("a != b: %t\n", a != b)
	fmt.Printf("a > b: %t\n", a > b)
	fmt.Printf("a < b: %t\n", a < b)
	fmt.Printf("a >= b: %t\n", a >= b)
	fmt.Printf("a <= b: %t\n", a <= b)

	// 逻辑运算符（与Java相同）
	fmt.Printf("逻辑运算:\n")
	p, q := true, false
	fmt.Printf("p && q: %t\n", p && q) // 逻辑与
	fmt.Printf("p || q: %t\n", p || q) // 逻辑或
	fmt.Printf("!p: %t\n", !p)         // 逻辑非

	// 位运算符（与Java相同）
	fmt.Printf("位运算:\n")
	fmt.Printf("a & b: %d\n", a&b)   // 按位与
	fmt.Printf("a | b: %d\n", a|b)   // 按位或
	fmt.Printf("a ^ b: %d\n", a^b)   // 按位异或
	fmt.Printf("a << 1: %d\n", a<<1) // 左移
	fmt.Printf("a >> 1: %d\n", a>>1) // 右移
}

// 类型转换
func typeConversion() {
	fmt.Println("\n=== 类型转换 ===")

	// Go要求显式类型转换（比Java更严格）
	// Java允许某些隐式转换：int i = 10; long l = i;
	// Go不允许隐式转换，必须显式转换

	var i int = 42
	var f float64 = float64(i) // int转float64
	var u uint = uint(f)       // float64转uint

	fmt.Printf("int: %d -> float64: %.1f -> uint: %d\n", i, f, u)

	// 字符串转换
	var str string = string(65) // ASCII码转字符串
	fmt.Printf("ASCII 65 -> string: %s\n", str)

	// 数值和字符串之间的转换需要使用strconv包（后面章节会详细介绍）

	// 类型断言（Go特有，Java没有直接对应的概念）
	// 这在接口类型转换时很有用
	var interface_var interface{} = "hello"
	str_val, ok := interface_var.(string)
	if ok {
		fmt.Printf("类型断言成功: %s\n", str_val)
	}
}

// 字符串操作
func stringOperations() {
	fmt.Println("\n=== 字符串操作 ===")

	str1 := "Hello"
	str2 := "World"

	// 字符串拼接
	// Java: String result = str1 + " " + str2; 或使用StringBuilder
	// Go: 可以使用+操作符或fmt.Sprintf
	result := str1 + " " + str2
	fmt.Printf("字符串拼接: %s\n", result)

	// 使用fmt.Sprintf格式化字符串
	formatted := fmt.Sprintf("%s, %s!", str1, str2)
	fmt.Printf("格式化字符串: %s\n", formatted)

	// 字符串长度
	// Java: str.length()
	// Go: len(str)
	fmt.Printf("字符串长度: %d\n", len(result))

	// 字符串包含
	// Java: str.contains("Hello")
	// Go: strings.Contains(str, "Hello")
	fmt.Printf("包含检查: %t\n", strings.Contains(result, "Hello"))

	// 字符串替换
	// Java: str.replace("Hello", "Hi")
	// Go: strings.Replace(str, "Hello", "Hi", -1)
	replaced := strings.Replace(result, "Hello", "Hi", -1)
	fmt.Printf("字符串替换: %s\n", replaced)

	// 字符串分割
	// Java: str.split(" ")
	// Go: strings.Split(str, " ")
	parts := strings.Split(result, " ")
	fmt.Printf("字符串分割: %v\n", parts)

	// 多行字符串（Go支持原始字符串字面量）
	// Java: 需要使用 + 连接或者使用文本块（Java 15+）
	multiline := `这是一个
多行字符串
支持换行`
	fmt.Printf("多行字符串:\n%s\n", multiline)
}

// 数学运算
func mathOperations() {
	fmt.Println("\n=== 数学运算 ===")

	// Go的math包提供了丰富的数学函数
	// Java: Math.abs(), Math.max(), Math.min() 等
	// Go: math.Abs(), math.Max(), math.Min() 等

	x := -3.14
	y := 2.5

	fmt.Printf("绝对值: math.Abs(%.2f) = %.2f\n", x, math.Abs(x))
	fmt.Printf("最大值: math.Max(%.2f, %.2f) = %.2f\n", x, y, math.Max(x, y))
	fmt.Printf("最小值: math.Min(%.2f, %.2f) = %.2f\n", x, y, math.Min(x, y))
	fmt.Printf("平方根: math.Sqrt(%.2f) = %.2f\n", y, math.Sqrt(y))
	fmt.Printf("幂运算: math.Pow(%.2f, 2) = %.2f\n", y, math.Pow(y, 2))
	fmt.Printf("向上取整: math.Ceil(%.2f) = %.0f\n", y, math.Ceil(y))
	fmt.Printf("向下取整: math.Floor(%.2f) = %.0f\n", y, math.Floor(y))
}

// main函数 - 程序入口点
// 与Java对比：
// Java: public static void main(String[] args)
// Go: func main()
func main() {
	fmt.Println("欢迎学习Go语言！")
	fmt.Println("这个文件演示了Go语言的基础语法")
	fmt.Println("与Java的主要区别在注释中详细说明")

	variableDeclaration()
	constantDeclaration()
	basicDataTypes()
	operators()
	typeConversion()
	stringOperations()
	mathOperations()

	fmt.Println("\n=== 总结 ===")
	fmt.Println("Go语言的主要特点：")
	fmt.Println("1. 静态类型，但有类型推断")
	fmt.Println("2. 内置垃圾回收")
	fmt.Println("3. 快速编译")
	fmt.Println("4. 简洁的语法")
	fmt.Println("5. 内置并发支持")
}

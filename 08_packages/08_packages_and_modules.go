// 08_packages_and_modules.go - Go语言包和模块管理详解
// 这个文件介绍Go语言的包系统、模块管理和依赖管理

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// 包的基本概念
func packageBasics() {
	fmt.Println("=== 包的基本概念 ===")

	// Go的包系统组织代码
	// 与Java对比：
	// Java: package com.example.project; import java.util.List;
	// Go: package main; import "fmt"

	// 1. 包名和导入
	fmt.Println("--- 包名和导入 ---")
	fmt.Println("当前包名: main")
	fmt.Println("已导入的包:")
	fmt.Println("  - fmt: 格式化I/O")
	fmt.Println("  - math: 数学函数")
	fmt.Println("  - strings: 字符串操作")
	fmt.Println("  - time: 时间处理")

	// 2. 使用标准库包
	fmt.Println("\n--- 使用标准库包 ---")

	// math包
	fmt.Printf("math.Pi = %.6f\n", math.Pi)
	fmt.Printf("math.Sqrt(16) = %.2f\n", math.Sqrt(16))
	fmt.Printf("math.Max(10, 20) = %.0f\n", math.Max(10, 20))

	// strings包
	text := "Hello, World!"
	fmt.Printf("strings.ToUpper('%s') = '%s'\n", text, strings.ToUpper(text))
	fmt.Printf("strings.Contains('%s', 'World') = %t\n", text, strings.Contains(text, "World"))
	fmt.Printf("strings.Split('%s', ', ') = %v\n", text, strings.Split(text, ", "))

	// time包
	now := time.Now()
	fmt.Printf("当前时间: %s\n", now.Format("2006-01-02 15:04:05"))

	// strconv包
	numStr := "123"
	if num, err := strconv.Atoi(numStr); err == nil {
		fmt.Printf("strconv.Atoi('%s') = %d\n", numStr, num)
	}

	// 3. 包的可见性规则
	fmt.Println("\n--- 包的可见性规则 ---")
	fmt.Println("Go使用首字母大小写控制可见性:")
	fmt.Println("  - 大写字母开头: 公开的（可导出）")
	fmt.Println("  - 小写字母开头: 私有的（包内可见）")
	fmt.Println("  - 类似Java的public和private修饰符")

	// 示例：公开和私有标识符
	type PublicStruct struct {
		PublicField  string // 可导出
		privateField int    // 不可导出
	}

	// 公开函数
	PublicFunction := func() {
		fmt.Println("这是公开函数")
	}

	// 私有函数
	privateFunction := func() {
		fmt.Println("这是私有函数")
	}

	PublicFunction()
	privateFunction()

	ps := PublicStruct{
		PublicField:  "可访问",
		privateField: 42,
	}
	fmt.Printf("PublicStruct: %+v\n", ps)
}

// 包的别名和选择性导入
func packageAliases() {
	fmt.Println("\n=== 包的别名和选择性导入 ===")

	// Go支持包别名，避免命名冲突
	// 与Java对比：
	// Java: import com.company1.Utils as Utils1; (不直接支持，需要使用全限定名)
	// Go: import alias "package/name"

	// 1. 包别名示例（在文件顶部已演示）
	fmt.Println("--- 包别名 ---")
	fmt.Println("可以使用别名避免包名冲突:")
	fmt.Println(`import (
		j "encoding/json"
		"encoding/xml"
	)`)

	// 2. 点导入（不推荐）
	fmt.Println("\n--- 点导入（不推荐）---")
	fmt.Println("点导入将包的标识符直接导入当前包:")
	fmt.Println(`import . "fmt"`)
	fmt.Println("然后可以直接使用 Println() 而不是 fmt.Println()")
	fmt.Println("但这可能导致命名冲突，不推荐使用")

	// 3. 空导入（副作用导入）
	fmt.Println("\n--- 空导入 ---")
	fmt.Println("有时只需要包的初始化副作用:")
	fmt.Println(`import _ "database/sql/driver"`)
	fmt.Println("这会执行包的init函数，但不导入任何标识符")

	// 4. 条件编译标签
	fmt.Println("\n--- 构建标签 ---")
	fmt.Println("Go支持条件编译:")
	fmt.Println("// +build linux")
	fmt.Println("// +build !windows")
	fmt.Println("可以控制代码在特定平台上编译")
}

// init函数
func initFunctions() {
	fmt.Println("\n=== init函数 ===")

	// init函数在包加载时自动执行
	// 与Java对比：
	// Java: static { ... } 静态初始化块
	// Go: func init() { ... }

	fmt.Println("--- init函数特点 ---")
	fmt.Println("1. 每个包可以有多个init函数")
	fmt.Println("2. init函数没有参数和返回值")
	fmt.Println("3. 按声明顺序执行")
	fmt.Println("4. 在main函数之前执行")

	// 模拟init函数的行为
	initCounter := 0

	simulateInit1 := func() {
		initCounter++
		fmt.Printf("模拟init函数1执行，计数器: %d\n", initCounter)
	}

	simulateInit2 := func() {
		initCounter++
		fmt.Printf("模拟init函数2执行，计数器: %d\n", initCounter)
	}

	// 模拟包初始化顺序
	fmt.Println("\n--- 包初始化顺序 ---")
	fmt.Println("1. 首先初始化依赖的包")
	fmt.Println("2. 然后初始化包级变量")
	fmt.Println("3. 最后执行init函数")

	simulateInit1()
	simulateInit2()

	// init函数的实际应用场景
	fmt.Println("\n--- init函数应用场景 ---")
	fmt.Println("1. 注册数据库驱动")
	fmt.Println("2. 初始化配置")
	fmt.Println("3. 设置日志格式")
	fmt.Println("4. 注册HTTP处理器")

	// 模拟配置初始化
	var config map[string]string

	initConfig := func() {
		fmt.Println("初始化配置...")
		config = map[string]string{
			"host": "localhost",
			"port": "8080",
			"env":  "development",
		}
	}

	initConfig()
	fmt.Printf("配置加载完成: %v\n", config)
}

// 定义包级别的接口和结构体
type Calculator interface {
	Add(a, b float64) float64
	Subtract(a, b float64) float64
	Multiply(a, b float64) float64
	Divide(a, b float64) (float64, error)
}

// 基础计算器实现
type BasicCalculator struct{}

func (bc BasicCalculator) Add(a, b float64) float64 {
	return a + b
}

func (bc BasicCalculator) Subtract(a, b float64) float64 {
	return a - b
}

func (bc BasicCalculator) Multiply(a, b float64) float64 {
	return a * b
}

func (bc BasicCalculator) Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("除数不能为零")
	}
	return a / b, nil
}

// User结构体定义
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age,omitempty"`
}

// 自定义包示例
func customPackageExample() {
	fmt.Println("\n=== 自定义包示例 ===")

	// 演示如何创建和组织自定义包
	// 在实际项目中，这些会是单独的文件

	// 1. 模拟math/calculator包
	fmt.Println("--- 计算器包 ---")

	// 使用计算器
	calc := BasicCalculator{}
	fmt.Printf("计算器测试:\n")
	fmt.Printf("  10 + 5 = %.2f\n", calc.Add(10, 5))
	fmt.Printf("  10 - 5 = %.2f\n", calc.Subtract(10, 5))
	fmt.Printf("  10 * 5 = %.2f\n", calc.Multiply(10, 5))

	if result, err := calc.Divide(10, 5); err != nil {
		fmt.Printf("  除法错误: %v\n", err)
	} else {
		fmt.Printf("  10 / 5 = %.2f\n", result)
	}

	// 2. 模拟utils/helper包
	fmt.Println("\n--- 工具包 ---")

	// 字符串工具
	StringUtils := struct {
		Reverse      func(s string) string
		IsPalindrome func(s string) bool
		WordCount    func(s string) int
	}{
		Reverse: func(s string) string {
			runes := []rune(s)
			for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
				runes[i], runes[j] = runes[j], runes[i]
			}
			return string(runes)
		},
		IsPalindrome: func(s string) bool {
			s = strings.ToLower(strings.ReplaceAll(s, " ", ""))
			runes := []rune(s)
			for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
				if runes[i] != runes[j] {
					return false
				}
			}
			return true
		},
		WordCount: func(s string) int {
			return len(strings.Fields(s))
		},
	}

	// 测试字符串工具
	testStr := "hello world"
	fmt.Printf("字符串工具测试:\n")
	fmt.Printf("  原字符串: '%s'\n", testStr)
	fmt.Printf("  反转: '%s'\n", StringUtils.Reverse(testStr))
	fmt.Printf("  单词数: %d\n", StringUtils.WordCount(testStr))
	fmt.Printf("  'A man a plan a canal Panama' 是回文: %t\n",
		StringUtils.IsPalindrome("A man a plan a canal Panama"))

	// 切片工具
	SliceUtils := struct {
		Contains func(slice []int, item int) bool
		Remove   func(slice []int, index int) []int
		Unique   func(slice []int) []int
	}{
		Contains: func(slice []int, item int) bool {
			for _, v := range slice {
				if v == item {
					return true
				}
			}
			return false
		},
		Remove: func(slice []int, index int) []int {
			if index < 0 || index >= len(slice) {
				return slice
			}
			return append(slice[:index], slice[index+1:]...)
		},
		Unique: func(slice []int) []int {
			seen := make(map[int]bool)
			var result []int
			for _, v := range slice {
				if !seen[v] {
					seen[v] = true
					result = append(result, v)
				}
			}
			return result
		},
	}

	// 测试切片工具
	testSlice := []int{1, 2, 3, 2, 4, 3, 5}
	fmt.Printf("\n切片工具测试:\n")
	fmt.Printf("  原切片: %v\n", testSlice)
	fmt.Printf("  包含3: %t\n", SliceUtils.Contains(testSlice, 3))
	fmt.Printf("  移除索引2: %v\n", SliceUtils.Remove(testSlice, 2))
	fmt.Printf("  去重: %v\n", SliceUtils.Unique(testSlice))
}

// 标准库常用包介绍
func standardLibraryPackages() {
	fmt.Println("\n=== 标准库常用包 ===")

	// 1. encoding/json - JSON处理
	fmt.Println("--- encoding/json ---")

	user := User{
		ID:    1,
		Name:  "张三",
		Email: "zhangsan@example.com",
		Age:   25,
	}

	// 序列化到JSON
	if jsonData, err := json.Marshal(user); err == nil {
		fmt.Printf("JSON序列化: %s\n", jsonData)

		// 反序列化
		var newUser User
		if err := json.Unmarshal(jsonData, &newUser); err == nil {
			fmt.Printf("JSON反序列化: %+v\n", newUser)
		}
	}

	// 2. sort包 - 排序
	fmt.Println("\n--- sort包 ---")

	// 基本类型排序
	numbers := []int{64, 34, 25, 12, 22, 11, 90}
	fmt.Printf("排序前: %v\n", numbers)
	sort.Ints(numbers)
	fmt.Printf("排序后: %v\n", numbers)

	words := []string{"banana", "apple", "cherry", "date"}
	fmt.Printf("字符串排序前: %v\n", words)
	sort.Strings(words)
	fmt.Printf("字符串排序后: %v\n", words)

	// 自定义排序
	users := []User{
		{ID: 3, Name: "王五", Age: 30},
		{ID: 1, Name: "张三", Age: 25},
		{ID: 2, Name: "李四", Age: 28},
	}

	// 按年龄排序
	sort.Slice(users, func(i, j int) bool {
		return users[i].Age < users[j].Age
	})
	fmt.Printf("按年龄排序: %+v\n", users)

	// 3. os包 - 操作系统接口
	fmt.Println("\n--- os包 ---")

	// 环境变量
	if gopath := os.Getenv("GOPATH"); gopath != "" {
		fmt.Printf("GOPATH: %s\n", gopath)
	} else {
		fmt.Println("GOPATH未设置")
	}

	// 命令行参数
	fmt.Printf("命令行参数: %v\n", os.Args)

	// 当前工作目录
	if wd, err := os.Getwd(); err == nil {
		fmt.Printf("当前目录: %s\n", filepath.Base(wd))
	}

	// 4. filepath包 - 路径操作
	fmt.Println("\n--- filepath包 ---")

	path := "/home/user/documents/file.txt"
	fmt.Printf("路径: %s\n", path)
	fmt.Printf("目录: %s\n", filepath.Dir(path))
	fmt.Printf("文件名: %s\n", filepath.Base(path))
	fmt.Printf("扩展名: %s\n", filepath.Ext(path))

	// 路径拼接
	newPath := filepath.Join("home", "user", "documents", "newfile.txt")
	fmt.Printf("拼接路径: %s\n", newPath)

	// 5. io包 - I/O原语
	fmt.Println("\n--- io包 ---")

	// 字符串读取器
	reader := strings.NewReader("Hello, World!")
	buffer := make([]byte, 5)

	for {
		n, err := reader.Read(buffer)
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Printf("读取错误: %v\n", err)
			break
		}
		fmt.Printf("读取了 %d 字节: %s\n", n, string(buffer[:n]))
	}
}

// 第三方包管理
func thirdPartyPackages() {
	fmt.Println("\n=== 第三方包管理 ===")

	// Go Modules是Go的依赖管理系统
	// 与Java对比：
	// Java: Maven (pom.xml), Gradle (build.gradle)
	// Go: go.mod文件

	fmt.Println("--- Go Modules ---")
	fmt.Println("Go Modules特点:")
	fmt.Println("1. 语义化版本控制")
	fmt.Println("2. 最小版本选择算法")
	fmt.Println("3. 模块代理支持")
	fmt.Println("4. 校验和数据库")

	fmt.Println("\n--- 常用命令 ---")
	fmt.Println("go mod init <module-name>  # 初始化模块")
	fmt.Println("go mod tidy               # 整理依赖")
	fmt.Println("go get <package>          # 获取包")
	fmt.Println("go get -u <package>       # 更新包")
	fmt.Println("go mod download           # 下载依赖")
	fmt.Println("go mod verify             # 验证依赖")

	fmt.Println("\n--- go.mod文件示例 ---")
	fmt.Println(`module github.com/example/project

go 1.19

require (
    github.com/gin-gonic/gin v1.9.1
    github.com/gorilla/mux v1.8.0
)

require (
    github.com/bytedance/sonic v1.9.1 // indirect
    github.com/chenzhuoyu/base64x v0.0.0-20221115062448-fe3a3abad311 // indirect
)`)

	fmt.Println("\n--- 版本管理 ---")
	fmt.Println("语义化版本: v1.2.3")
	fmt.Println("  - 主版本号: 不兼容的API修改")
	fmt.Println("  - 次版本号: 向后兼容的功能性新增")
	fmt.Println("  - 修订号: 向后兼容的问题修正")

	fmt.Println("\n特殊版本:")
	fmt.Println("  - v0.0.0: 开发版本")
	fmt.Println("  - v2+: 主版本升级需要改变导入路径")
	fmt.Println("  - +incompatible: 非模块包的v2+版本")
}

// 包的设计最佳实践
func packageDesignBestPractices() {
	fmt.Println("\n=== 包设计最佳实践 ===")

	fmt.Println("--- 包命名 ---")
	fmt.Println("1. 使用简短、清晰的名称")
	fmt.Println("2. 避免与标准库冲突")
	fmt.Println("3. 使用单数形式 (user, not users)")
	fmt.Println("4. 避免通用名称 (util, common, base)")

	fmt.Println("\n--- 包结构 ---")
	fmt.Println("推荐的项目结构:")
	fmt.Println(`project/
├── cmd/                 # 应用程序入口
│   └── myapp/
│       └── main.go
├── internal/            # 私有应用代码
│   ├── auth/
│   ├── database/
│   └── handler/
├── pkg/                 # 公共库代码
│   ├── config/
│   └── logger/
├── api/                 # API定义
├── web/                 # Web资源
├── docs/               # 文档
├── go.mod
└── go.sum`)

	fmt.Println("\n--- 接口设计 ---")
	fmt.Println("Go接口设计原则:")
	fmt.Println("1. 接口应该小而专一")
	fmt.Println("2. 在消费者端定义接口")
	fmt.Println("3. 使用标准库接口 (io.Reader, io.Writer)")

	// 示例：好的接口设计
	type FileProcessor interface {
		Process(filename string) error
	}

	type Validator interface {
		Validate() error
	}

	// 组合小接口
	type FileValidator interface {
		FileProcessor
		Validator
	}

	fmt.Println("\n--- 错误处理 ---")
	fmt.Println("包级错误处理:")
	fmt.Println("1. 定义包级错误变量")
	fmt.Println("2. 使用fmt.Errorf包装错误")
	fmt.Println("3. 提供错误检查函数")

	// 示例：包级错误
	var (
		ErrInvalidConfig = fmt.Errorf("配置无效")
		ErrNotFound      = fmt.Errorf("资源未找到")
	)

	// 错误检查函数
	IsNotFound := func(err error) bool {
		return err == ErrNotFound
	}

	fmt.Printf("错误示例: %v\n", ErrInvalidConfig)
	fmt.Printf("是否为NotFound错误: %t\n", IsNotFound(ErrNotFound))

	fmt.Println("\n--- 文档和注释 ---")
	fmt.Println("Go文档规范:")
	fmt.Println("1. 包注释以'Package packagename'开头")
	fmt.Println("2. 公开函数必须有注释")
	fmt.Println("3. 注释以函数名开头")
	fmt.Println("4. 使用go doc生成文档")

	// 示例：良好的文档注释
	/*
		// Package calculator 提供基本的数学计算功能。
		//
		// 这个包实现了常见的数学运算，包括加、减、乘、除等。
		// 所有函数都会处理边界情况，如除零错误。
		package calculator

		// Add 返回两个数的和。
		//
		// 这个函数接受两个float64参数并返回它们的和。
		// 它可以处理正数、负数和零。
		func Add(a, b float64) float64 {
			return a + b
		}
	*/
}

// 模拟HTTP客户端包使用
func httpClientExample() {
	fmt.Println("\n=== HTTP客户端示例 ===")

	// 演示使用net/http包
	// 与Java对比：
	// Java: HttpClient, RestTemplate, OkHttp
	// Go: net/http包提供客户端和服务器功能

	// 创建HTTP客户端
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// 模拟API响应
	fmt.Println("模拟HTTP请求...")

	// 在实际环境中，这会是真实的HTTP请求
	// resp, err := client.Get("https://api.example.com/users")

	// 模拟响应数据
	mockResponse := `{
		"users": [
			{"id": 1, "name": "张三", "email": "zhangsan@example.com"},
			{"id": 2, "name": "李四", "email": "lisi@example.com"}
		]
	}`

	// 解析JSON响应
	type APIResponse struct {
		Users []User `json:"users"`
	}

	var response APIResponse
	if err := json.Unmarshal([]byte(mockResponse), &response); err == nil {
		fmt.Printf("API响应解析成功，用户数: %d\n", len(response.Users))
		for _, user := range response.Users {
			fmt.Printf("  用户: %s (%s)\n", user.Name, user.Email)
		}
	}

	fmt.Printf("HTTP客户端创建成功，超时设置: %v\n", client.Timeout)
}

func main() {
	fmt.Println("=== Go语言包和模块管理详解 ===")
	fmt.Println("本文件演示Go语言的包系统和模块管理")

	// 设置随机种子
	rand.Seed(time.Now().UnixNano())

	packageBasics()
	packageAliases()
	initFunctions()
	customPackageExample()
	standardLibraryPackages()
	thirdPartyPackages()
	packageDesignBestPractices()
	httpClientExample()

	fmt.Println("\n=== 包和模块总结 ===")
	fmt.Println("1. 包系统：组织代码的基本单位")
	fmt.Println("2. 可见性：首字母大小写控制导出")
	fmt.Println("3. 导入：支持别名、选择性导入")
	fmt.Println("4. init函数：包初始化时自动执行")
	fmt.Println("5. Go Modules：现代依赖管理系统")
	fmt.Println("6. 标准库：丰富的内置包")
	fmt.Println("7. 最佳实践：清晰的命名和结构")
}

// 10_testing_and_benchmarking.go - Go语言测试和基准测试详解
// 这个文件介绍Go语言的测试框架、单元测试、基准测试和性能分析

package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// 被测试的函数示例

// 数学计算函数
func Add(a, b int) int {
	return a + b
}

func Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("除数不能为零")
	}
	return a / b, nil
}

// 字符串处理函数
func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func IsPalindrome(s string) bool {
	s = strings.ToLower(strings.ReplaceAll(s, " ", ""))
	return s == Reverse(s)
}

func WordCount(s string) int {
	if strings.TrimSpace(s) == "" {
		return 0
	}
	return len(strings.Fields(s))
}

// 用户管理系统示例
type User struct {
	ID    int
	Name  string
	Email string
	Age   int
}

type UserManager struct {
	users  map[int]*User
	nextID int
}

func NewUserManager() *UserManager {
	return &UserManager{
		users:  make(map[int]*User),
		nextID: 1,
	}
}

func (um *UserManager) AddUser(name, email string, age int) (*User, error) {
	if name == "" {
		return nil, fmt.Errorf("姓名不能为空")
	}
	if email == "" || !strings.Contains(email, "@") {
		return nil, fmt.Errorf("邮箱格式无效")
	}
	if age < 0 || age > 150 {
		return nil, fmt.Errorf("年龄必须在0-150之间")
	}

	user := &User{
		ID:    um.nextID,
		Name:  name,
		Email: email,
		Age:   age,
	}

	um.users[um.nextID] = user
	um.nextID++

	return user, nil
}

func (um *UserManager) GetUser(id int) (*User, error) {
	user, exists := um.users[id]
	if !exists {
		return nil, fmt.Errorf("用户不存在")
	}
	return user, nil
}

func (um *UserManager) GetUserCount() int {
	return len(um.users)
}

// 测试框架介绍
func testingFrameworkIntroduction() {
	fmt.Println("=== Go测试框架介绍 ===")

	// Go内置测试框架特点
	// 与Java对比：
	// Java: JUnit, TestNG, Mockito
	// Go: 内置testing包，简单而强大

	fmt.Println("--- Go测试特点 ---")
	fmt.Println("1. 内置测试框架，无需外部依赖")
	fmt.Println("2. 测试文件以_test.go结尾")
	fmt.Println("3. 测试函数以Test开头")
	fmt.Println("4. 基准测试函数以Benchmark开头")
	fmt.Println("5. 使用go test命令运行测试")

	fmt.Println("\n--- 测试命令 ---")
	fmt.Println("go test                    # 运行当前目录测试")
	fmt.Println("go test -v                 # 详细输出")
	fmt.Println("go test -run TestAdd       # 运行特定测试")
	fmt.Println("go test -bench .           # 运行基准测试")
	fmt.Println("go test -cover             # 代码覆盖率")
	fmt.Println("go test -race              # 竞态条件检测")

	fmt.Println("\n--- 测试函数示例 ---")
	fmt.Println(`func TestAdd(t *testing.T) {
    result := Add(2, 3)
    expected := 5
    if result != expected {
        t.Errorf("Add(2, 3) = %d; want %d", result, expected)
    }
}`)
}

// 单元测试示例演示
func unitTestingExamples() {
	fmt.Println("\n=== 单元测试示例演示 ===")

	fmt.Println("--- 数学函数测试 ---")

	// 模拟测试Add函数
	testCases := []struct {
		name string
		a, b int
		want int
	}{
		{"正数相加", 2, 3, 5},
		{"负数相加", -2, -3, -5},
		{"正负数相加", 5, -3, 2},
		{"零的加法", 0, 5, 5},
	}

	passCount := 0
	for _, tc := range testCases {
		result := Add(tc.a, tc.b)
		if result == tc.want {
			fmt.Printf("✅ %s: PASS\n", tc.name)
			passCount++
		} else {
			fmt.Printf("❌ %s: FAIL - got %d, want %d\n", tc.name, result, tc.want)
		}
	}
	fmt.Printf("数学函数测试结果: %d/%d 通过\n", passCount, len(testCases))

	// 模拟测试Divide函数（包含错误处理）
	fmt.Println("\n--- 除法函数测试 ---")

	divideTestCases := []struct {
		name       string
		a, b       float64
		wantResult float64
		wantError  bool
	}{
		{"正常除法", 10, 2, 5, false},
		{"除零错误", 10, 0, 0, true},
		{"小数除法", 7, 2, 3.5, false},
	}

	passCount = 0
	for _, tc := range divideTestCases {
		result, err := Divide(tc.a, tc.b)

		if tc.wantError {
			if err != nil {
				fmt.Printf("✅ %s: PASS - 正确返回错误\n", tc.name)
				passCount++
			} else {
				fmt.Printf("❌ %s: FAIL - 期望错误但没有返回错误\n", tc.name)
			}
		} else {
			if err == nil && result == tc.wantResult {
				fmt.Printf("✅ %s: PASS\n", tc.name)
				passCount++
			} else {
				fmt.Printf("❌ %s: FAIL - got %f (err: %v), want %f\n", tc.name, result, err, tc.wantResult)
			}
		}
	}
	fmt.Printf("除法函数测试结果: %d/%d 通过\n", passCount, len(divideTestCases))
}

// 表驱动测试
func tableDrivenTesting() {
	fmt.Println("\n=== 表驱动测试 ===")

	// 表驱动测试是Go中常见的测试模式
	// 与Java对比：
	// Java: @ParameterizedTest, @ValueSource等
	// Go: 使用切片定义测试数据

	fmt.Println("--- 回文检测测试 ---")

	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{"单词回文", "level", true},
		{"句子回文", "A man a plan a canal Panama", true},
		{"非回文", "hello", false},
		{"空字符串", "", true},
		{"单字符", "a", true},
		{"中文回文", "上海海上", true},
	}

	passCount := 0
	for _, tt := range tests {
		result := IsPalindrome(tt.input)
		if result == tt.expected {
			fmt.Printf("✅ %s: PASS\n", tt.name)
			passCount++
		} else {
			fmt.Printf("❌ %s: FAIL - input: '%s', got %t, want %t\n",
				tt.name, tt.input, result, tt.expected)
		}
	}
	fmt.Printf("回文检测测试结果: %d/%d 通过\n", passCount, len(tests))
}

// 基准测试示例
func benchmarkingExamples() {
	fmt.Println("\n=== 基准测试示例 ===")

	// Go的基准测试用于性能测试
	// 与Java对比：
	// Java: JMH (Java Microbenchmark Harness)
	// Go: 内置基准测试框架

	fmt.Println("--- 字符串操作性能测试 ---")

	// 字符串拼接性能比较
	stringCount := 1000
	testString := "Hello"

	// 使用+操作符
	start := time.Now()
	result1 := ""
	for i := 0; i < stringCount; i++ {
		result1 += testString
	}
	plusDuration := time.Since(start)

	// 使用strings.Builder
	start = time.Now()
	var builder strings.Builder
	for i := 0; i < stringCount; i++ {
		builder.WriteString(testString)
	}
	result2 := builder.String()
	builderDuration := time.Since(start)

	fmt.Printf("拼接 %d 个字符串:\n", stringCount)
	fmt.Printf("  + 操作符: %v\n", plusDuration)
	fmt.Printf("  strings.Builder: %v\n", builderDuration)

	if len(result1) == len(result2) {
		fmt.Println("  结果验证: ✅ 一致")
	}

	if plusDuration > builderDuration {
		ratio := float64(plusDuration) / float64(builderDuration)
		fmt.Printf("  strings.Builder 比 + 操作符快 %.2fx\n", ratio)
	}

	fmt.Println("\n--- 基准测试函数示例 ---")
	fmt.Println(`func BenchmarkStringConcat(b *testing.B) {
    for i := 0; i < b.N; i++ {
        result := "hello" + "world"
        _ = result
    }
}

func BenchmarkStringBuilder(b *testing.B) {
    for i := 0; i < b.N; i++ {
        var builder strings.Builder
        builder.WriteString("hello")
        builder.WriteString("world")
        _ = builder.String()
    }
}`)
}

// 集成测试示例
func integrationTestingExample() {
	fmt.Println("\n=== 集成测试示例 ===")

	// 集成测试验证多个组件的协作
	fmt.Println("--- 用户管理系统集成测试 ---")

	// 创建用户管理器
	userManager := NewUserManager()

	// 测试用例：完整的用户生命周期
	fmt.Println("测试用户完整生命周期:")

	// 1. 添加用户
	user1, err := userManager.AddUser("张三", "zhangsan@example.com", 25)
	if err != nil {
		fmt.Printf("❌ 添加用户失败: %v\n", err)
		return
	}
	fmt.Printf("✅ 成功添加用户: %s (ID: %d)\n", user1.Name, user1.ID)

	// 2. 获取用户
	retrievedUser, err := userManager.GetUser(user1.ID)
	if err != nil {
		fmt.Printf("❌ 获取用户失败: %v\n", err)
		return
	}
	if retrievedUser.Name == user1.Name && retrievedUser.Email == user1.Email {
		fmt.Printf("✅ 成功获取用户: %s\n", retrievedUser.Name)
	}

	// 3. 添加更多用户
	_, _ = userManager.AddUser("李四", "lisi@example.com", 28)
	_, _ = userManager.AddUser("王五", "wangwu@example.com", 32)

	fmt.Printf("✅ 当前用户总数: %d\n", userManager.GetUserCount())

	// 4. 测试边界条件
	fmt.Println("\n测试边界条件和错误处理:")

	// 重复邮箱
	_, err = userManager.AddUser("重复用户", "zhangsan@example.com", 25)
	if err != nil {
		fmt.Printf("✅ 正确检测到重复邮箱: %v\n", err)
	}

	// 无效邮箱
	_, err = userManager.AddUser("无效邮箱用户", "invalid-email", 25)
	if err != nil {
		fmt.Printf("✅ 正确检测到无效邮箱: %v\n", err)
	}

	// 无效年龄
	_, err = userManager.AddUser("无效年龄用户", "invalid@example.com", -5)
	if err != nil {
		fmt.Printf("✅ 正确检测到无效年龄: %v\n", err)
	}
}

// 测试最佳实践
func testingBestPractices() {
	fmt.Println("\n=== 测试最佳实践 ===")

	fmt.Println("--- 代码覆盖率 ---")
	fmt.Println("Go提供内置的代码覆盖率工具:")
	fmt.Println("  go test -cover                    # 显示覆盖率")
	fmt.Println("  go test -coverprofile=cover.out   # 生成覆盖率文件")
	fmt.Println("  go tool cover -html=cover.out     # 生成HTML报告")

	fmt.Println("\n--- 测试质量指标 ---")
	fmt.Println("1. 覆盖率目标: 通常80%以上")
	fmt.Println("2. 测试类型分布:")
	fmt.Println("   - 单元测试: 70%")
	fmt.Println("   - 集成测试: 20%")
	fmt.Println("   - 端到端测试: 10%")

	fmt.Println("\n--- 测试最佳实践 ---")
	fmt.Println("1. 测试命名要清晰描述测试内容")
	fmt.Println("2. 使用表驱动测试处理多个测试用例")
	fmt.Println("3. 测试应该快速、可靠、独立")
	fmt.Println("4. 测试边界条件和错误情况")
	fmt.Println("5. 避免测试实现细节，关注行为")

	fmt.Println("\n--- Mock和接口设计 ---")
	fmt.Println("Go中的Mock通常通过接口实现:")

	fmt.Println(`// 定义接口
type EmailService interface {
    SendEmail(to, subject, body string) error
}

// 真实实现
type SMTPEmailService struct{}
func (s *SMTPEmailService) SendEmail(to, subject, body string) error {
    // 真实的SMTP发送逻辑
    return nil
}

// Mock实现
type MockEmailService struct {
    SentEmails []Email
}
func (m *MockEmailService) SendEmail(to, subject, body string) error {
    m.SentEmails = append(m.SentEmails, Email{to, subject, body})
    return nil
}`)

	fmt.Println("\n--- 测试组织结构 ---")
	fmt.Println("推荐的测试文件组织:")
	fmt.Println(`project/
├── user.go
├── user_test.go           # 单元测试
├── integration_test.go    # 集成测试
├── benchmark_test.go      # 基准测试
└── testdata/             # 测试数据
    ├── input.json
    └── expected.json`)

	fmt.Println("\n--- 测试工具推荐 ---")
	fmt.Println("1. testify - 丰富的断言库")
	fmt.Println("2. gomock - Mock生成工具")
	fmt.Println("3. ginkgo - BDD测试框架")
	fmt.Println("4. httptest - HTTP测试工具")
	fmt.Println("5. race detector - 竞态条件检测")
}

// 性能分析和调优
func performanceAnalysis() {
	fmt.Println("\n=== 性能分析和调优 ===")

	fmt.Println("--- Go性能分析工具 ---")
	fmt.Println("1. go test -bench - 基准测试")
	fmt.Println("2. go test -cpuprofile - CPU性能分析")
	fmt.Println("3. go test -memprofile - 内存性能分析")
	fmt.Println("4. go tool pprof - 性能分析工具")
	fmt.Println("5. go test -trace - 执行跟踪")

	fmt.Println("\n--- 性能分析命令 ---")
	fmt.Println("go test -bench=. -cpuprofile=cpu.prof")
	fmt.Println("go test -bench=. -memprofile=mem.prof")
	fmt.Println("go tool pprof cpu.prof")
	fmt.Println("go tool pprof -http=:8080 cpu.prof")

	fmt.Println("\n--- 性能优化技巧 ---")
	fmt.Println("1. 避免不必要的内存分配")
	fmt.Println("2. 使用对象池复用对象")
	fmt.Println("3. 选择合适的数据结构")
	fmt.Println("4. 减少字符串拼接")
	fmt.Println("5. 使用缓冲I/O")
	fmt.Println("6. 并发处理CPU密集型任务")

	// 简单的性能比较示例
	fmt.Println("\n--- 性能比较示例 ---")

	// 比较不同的字符串转换方法
	number := 12345
	iterations := 10000

	// 方法1: fmt.Sprintf
	start := time.Now()
	for i := 0; i < iterations; i++ {
		_ = fmt.Sprintf("%d", number)
	}
	sprintfDuration := time.Since(start)

	// 方法2: strconv.Itoa
	start = time.Now()
	for i := 0; i < iterations; i++ {
		_ = strconv.Itoa(number)
	}
	itoaDuration := time.Since(start)

	fmt.Printf("字符串转换性能比较 (%d 次迭代):\n", iterations)
	fmt.Printf("  fmt.Sprintf: %v\n", sprintfDuration)
	fmt.Printf("  strconv.Itoa: %v\n", itoaDuration)

	if sprintfDuration > itoaDuration {
		ratio := float64(sprintfDuration) / float64(itoaDuration)
		fmt.Printf("  strconv.Itoa 比 fmt.Sprintf 快 %.2fx\n", ratio)
	}
}

func main() {
	fmt.Println("=== Go语言测试和基准测试详解 ===")
	fmt.Println("本文件演示Go语言的测试框架和性能分析")

	testingFrameworkIntroduction()
	unitTestingExamples()
	tableDrivenTesting()
	benchmarkingExamples()
	integrationTestingExample()
	testingBestPractices()
	performanceAnalysis()

	fmt.Println("\n=== 测试总结 ===")
	fmt.Println("1. 内置测试框架：简单而强大的testing包")
	fmt.Println("2. 单元测试：Test*函数验证代码正确性")
	fmt.Println("3. 基准测试：Benchmark*函数测试性能")
	fmt.Println("4. 表驱动测试：Go中常见的测试模式")
	fmt.Println("5. 集成测试：验证组件间的协作")
	fmt.Println("6. 代码覆盖率：衡量测试质量的重要指标")
	fmt.Println("7. 性能分析：pprof等工具帮助优化性能")
	fmt.Println("8. 最佳实践：清晰命名、独立测试、关注行为")
}

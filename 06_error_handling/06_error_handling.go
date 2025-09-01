// 06_error_handling.go - Go语言错误处理详解
// 这个文件介绍Go语言的错误处理机制、最佳实践和模式

package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// 基本错误处理
func basicErrorHandling() {
	fmt.Println("=== 基本错误处理 ===")

	// Go的错误处理哲学：显式错误处理
	// 与Java对比：
	// Java: 使用异常机制 try-catch-finally，检查异常必须处理
	// Go: 使用返回值表示错误，错误是值而不是异常

	// 1. 基本错误返回模式
	divide := func(a, b float64) (float64, error) {
		if b == 0 {
			return 0, errors.New("除数不能为零") // 创建新错误
		}
		return a / b, nil // nil表示无错误
	}

	// 错误检查模式
	result, err := divide(10, 2)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
		return
	}
	fmt.Printf("10 / 2 = %.2f\n", result)

	// 处理错误情况
	result, err = divide(10, 0)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
		// 在Java中，这里可能会抛出异常向上传播
		// 在Go中，我们显式处理错误
	}

	// 2. 使用fmt.Errorf创建格式化错误
	validateAge := func(age int) error {
		if age < 0 {
			return fmt.Errorf("年龄不能为负数，得到: %d", age)
		}
		if age > 150 {
			return fmt.Errorf("年龄不能超过150岁，得到: %d", age)
		}
		return nil
	}

	ages := []int{25, -5, 200}
	for _, age := range ages {
		if err := validateAge(age); err != nil {
			fmt.Printf("验证失败: %v\n", err)
		} else {
			fmt.Printf("年龄%d有效\n", age)
		}
	}
}

// 定义包级别的自定义错误类型
type ValidationError struct {
	Field   string
	Value   interface{}
	Message string
}

// 实现error接口
func (ve ValidationError) Error() string {
	return fmt.Sprintf("验证错误 - 字段:%s, 值:%v, 消息:%s", ve.Field, ve.Value, ve.Message)
}

// 带更多信息的错误类型
type APIError struct {
	Code    int
	Message string
	Details map[string]interface{}
}

func (ae APIError) Error() string {
	return fmt.Sprintf("API错误 [%d]: %s", ae.Code, ae.Message)
}

// 检查是否为特定错误类型
func (ae APIError) IsClientError() bool {
	return ae.Code >= 400 && ae.Code < 500
}

func (ae APIError) IsServerError() bool {
	return ae.Code >= 500
}

// 自定义错误类型
func customErrorTypes() {
	fmt.Println("\n=== 自定义错误类型 ===")

	// Go允许定义实现error接口的自定义错误类型
	// Java: 可以继承Exception类创建自定义异常
	// Go: 实现error接口（只有一个Error() string方法）

	// 使用自定义错误
	validateUser := func(name string, email string) error {
		if name == "" {
			return ValidationError{
				Field:   "name",
				Value:   name,
				Message: "姓名不能为空",
			}
		}
		if !strings.Contains(email, "@") {
			return ValidationError{
				Field:   "email",
				Value:   email,
				Message: "邮箱格式无效",
			}
		}
		return nil
	}

	// 测试自定义错误
	testCases := []struct {
		name  string
		email string
	}{
		{"张三", "zhangsan@example.com"},
		{"", "invalid-email"},
		{"李四", "lisi@example.com"},
	}

	for _, tc := range testCases {
		if err := validateUser(tc.name, tc.email); err != nil {
			fmt.Printf("用户验证失败: %v\n", err)

			// 类型断言检查错误类型
			if ve, ok := err.(ValidationError); ok {
				fmt.Printf("  -> 这是验证错误，字段: %s\n", ve.Field)
			}
		} else {
			fmt.Printf("用户 %s (%s) 验证通过\n", tc.name, tc.email)
		}
	}

	// 3. 使用API错误
	callAPI := func(endpoint string) error {
		// 模拟API调用
		switch endpoint {
		case "/users":
			return nil
		case "/invalid":
			return APIError{
				Code:    400,
				Message: "请求参数无效",
				Details: map[string]interface{}{
					"timestamp": "2023-01-01T12:00:00Z",
					"path":      endpoint,
				},
			}
		case "/error":
			return APIError{
				Code:    500,
				Message: "内部服务器错误",
				Details: map[string]interface{}{
					"trace_id": "abc123",
				},
			}
		default:
			return APIError{Code: 404, Message: "接口不存在"}
		}
	}

	endpoints := []string{"/users", "/invalid", "/error", "/notfound"}
	for _, endpoint := range endpoints {
		if err := callAPI(endpoint); err != nil {
			fmt.Printf("API调用失败 %s: %v\n", endpoint, err)

			if apiErr, ok := err.(APIError); ok {
				if apiErr.IsClientError() {
					fmt.Println("  -> 客户端错误")
				} else if apiErr.IsServerError() {
					fmt.Println("  -> 服务器错误")
				}
			}
		} else {
			fmt.Printf("API调用成功: %s\n", endpoint)
		}
	}
}

// 定义包级别的错误变量
var ErrInvalidInput = errors.New("输入无效")
var ErrDatabaseConnection = errors.New("数据库连接失败")

// 网络错误类型
type NetworkError struct {
	Host string
	Port int
	Err  error
}

func (ne NetworkError) Error() string {
	return fmt.Sprintf("网络错误 %s:%d - %v", ne.Host, ne.Port, ne.Err)
}

// 错误包装和解包（Go 1.13+）
func errorWrapping() {
	fmt.Println("\n=== 错误包装和解包 ===")

	// Go 1.13引入了错误包装功能
	// Java: 可以使用Throwable.getCause()获取原始异常
	// Go: 使用fmt.Errorf的%w动词包装错误，使用errors.Unwrap解包

	// 1. 错误包装
	readFile := func(filename string) error {
		// 模拟文件读取
		if filename == "nonexistent.txt" {
			originalErr := errors.New("文件不存在")
			// 使用%w包装原始错误
			return fmt.Errorf("无法读取配置文件 %s: %w", filename, originalErr)
		}
		return nil
	}

	loadConfig := func() error {
		if err := readFile("nonexistent.txt"); err != nil {
			// 再次包装错误，添加更多上下文
			return fmt.Errorf("加载配置失败: %w", err)
		}
		return nil
	}

	if err := loadConfig(); err != nil {
		fmt.Printf("顶层错误: %v\n", err)

		// 使用errors.Unwrap逐层解包
		fmt.Println("错误链:")
		currentErr := err
		level := 0
		for currentErr != nil {
			fmt.Printf("  层级%d: %v\n", level, currentErr)
			currentErr = errors.Unwrap(currentErr)
			level++
		}
	}

	// 2. 使用errors.Is检查特定错误
	processData := func(data string) error {
		if data == "" {
			return fmt.Errorf("处理数据失败: %w", ErrInvalidInput)
		}
		if data == "db_error" {
			return fmt.Errorf("操作失败: %w", ErrDatabaseConnection)
		}
		return nil
	}

	testData := []string{"", "db_error", "valid_data"}
	for _, data := range testData {
		if err := processData(data); err != nil {
			fmt.Printf("处理数据 '%s' 失败: %v\n", data, err)

			// 使用errors.Is检查是否为特定错误
			if errors.Is(err, ErrInvalidInput) {
				fmt.Println("  -> 这是输入验证错误")
			} else if errors.Is(err, ErrDatabaseConnection) {
				fmt.Println("  -> 这是数据库连接错误")
			}
		} else {
			fmt.Printf("处理数据 '%s' 成功\n", data)
		}
	}

	// 3. 使用errors.As进行类型断言
	connectToServer := func(host string, port int) error {
		// 模拟网络连接
		if port == 0 {
			netErr := NetworkError{
				Host: host,
				Port: port,
				Err:  errors.New("端口无效"),
			}
			return fmt.Errorf("连接失败: %w", netErr)
		}
		return nil
	}

	if err := connectToServer("localhost", 0); err != nil {
		fmt.Printf("连接错误: %v\n", err)

		// 使用errors.As获取特定类型的错误
		var netErr NetworkError
		if errors.As(err, &netErr) {
			fmt.Printf("  -> 网络错误详情: 主机=%s, 端口=%d\n", netErr.Host, netErr.Port)
		}
	}
}

// panic和recover
func panicAndRecover() {
	fmt.Println("\n=== panic和recover ===")

	// panic类似Java的运行时异常，recover类似catch
	// Java: throw new RuntimeException() / try-catch
	// Go: panic() / recover()

	// 1. 基本panic和recover
	safeDivide := func(a, b int) (result int, err error) {
		// 使用defer和recover捕获panic
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("panic捕获: %v", r)
			}
		}()

		if b == 0 {
			panic("除数为零") // 引发panic
		}

		result = a / b
		return
	}

	// 测试panic和recover
	testCases := []struct{ a, b int }{
		{10, 2},
		{10, 0},
		{15, 3},
	}

	for _, tc := range testCases {
		result, err := safeDivide(tc.a, tc.b)
		if err != nil {
			fmt.Printf("%d / %d: 错误 - %v\n", tc.a, tc.b, err)
		} else {
			fmt.Printf("%d / %d = %d\n", tc.a, tc.b, result)
		}
	}

	// 2. 嵌套panic和recover
	nestedPanicExample := func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("外层recover捕获: %v\n", r)
			}
		}()

		innerFunction := func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Printf("内层recover捕获: %v\n", r)
					// 重新panic
					panic(fmt.Sprintf("重新panic: %v", r))
				}
			}()

			panic("内层panic")
		}

		innerFunction()
		fmt.Println("这行不会执行")
	}

	nestedPanicExample()

	// 3. panic的适用场景
	// - 程序无法继续执行的严重错误
	// - 编程错误（如数组越界）
	// - 不应该发生的情况

	checkIndex := func(slice []int, index int) int {
		if index < 0 || index >= len(slice) {
			panic(fmt.Sprintf("索引越界: index=%d, len=%d", index, len(slice)))
		}
		return slice[index]
	}

	// 安全的索引访问
	safeGet := func(slice []int, index int) (value int, err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("访问失败: %v", r)
			}
		}()

		value = checkIndex(slice, index)
		return
	}

	slice := []int{1, 2, 3, 4, 5}
	indices := []int{2, 10, -1}

	for _, index := range indices {
		if value, err := safeGet(slice, index); err != nil {
			fmt.Printf("slice[%d]: %v\n", index, err)
		} else {
			fmt.Printf("slice[%d] = %d\n", index, value)
		}
	}
}

// 验证错误聚合类型
type ValidationErrors []error

func (ve ValidationErrors) Error() string {
	var messages []string
	for _, err := range ve {
		messages = append(messages, err.Error())
	}
	return "验证失败: " + strings.Join(messages, "; ")
}

// 错误处理最佳实践
func errorHandlingBestPractices() {
	fmt.Println("\n=== 错误处理最佳实践 ===")

	// 1. 总是检查错误
	// 不要忽略错误返回值
	goodPractice := func() {
		// 好的做法：总是检查错误
		if file, err := os.Open("example.txt"); err != nil {
			fmt.Printf("无法打开文件: %v\n", err)
		} else {
			defer file.Close()
			// 处理文件...
		}
	}

	badPractice := func() {
		// 不好的做法：忽略错误（在实际代码中避免这样做）
		file, _ := os.Open("example.txt") // 忽略错误
		if file != nil {
			defer file.Close() // 如果文件打开失败，这里会panic
		}
	}

	fmt.Println("演示最佳实践...")
	goodPractice()
	// 也可以调用badPractice来看错误示例，但我们跳过它以避免潜在问题
	_ = badPractice // 标记为已使用

	// 2. 提供有意义的错误信息
	betterError := func(userID int) error {
		// 好的错误信息：包含上下文
		return fmt.Errorf("无法加载用户ID %d 的个人资料：数据库连接超时", userID)
	}

	worseError := func(userID int) error {
		// 不够好的错误信息：缺乏上下文
		return errors.New("加载失败")
	}

	fmt.Printf("好的错误: %v\n", betterError(123))
	fmt.Printf("不够好的错误: %v\n", worseError(123))

	validateUserData := func(name, email string, age int) error {
		var errs ValidationErrors

		if name == "" {
			errs = append(errs, errors.New("姓名不能为空"))
		}
		if !strings.Contains(email, "@") {
			errs = append(errs, errors.New("邮箱格式无效"))
		}
		if age < 0 || age > 150 {
			errs = append(errs, errors.New("年龄必须在0-150之间"))
		}

		if len(errs) > 0 {
			return errs
		}
		return nil
	}

	// 测试错误聚合
	if err := validateUserData("", "invalid-email", -5); err != nil {
		fmt.Printf("验证失败: %v\n", err)
	}

	// 4. 早期返回模式
	processOrder := func(orderID string) error {
		// 早期返回：减少嵌套
		if orderID == "" {
			return errors.New("订单ID不能为空")
		}

		// 验证订单
		if orderID == "invalid" {
			return errors.New("订单ID无效")
		}

		// 检查库存
		if orderID == "out_of_stock" {
			return errors.New("商品库存不足")
		}

		// 处理支付
		if orderID == "payment_failed" {
			return errors.New("支付处理失败")
		}

		fmt.Printf("订单 %s 处理成功\n", orderID)
		return nil
	}

	orders := []string{"ORDER-001", "", "invalid", "out_of_stock", "payment_failed"}
	for _, orderID := range orders {
		if err := processOrder(orderID); err != nil {
			fmt.Printf("处理订单失败: %v\n", err)
		}
	}
}

// 实际应用：文件处理错误示例
func fileProcessingExample() {
	fmt.Println("\n=== 文件处理错误示例 ===")

	// 1. 安全的文件读取
	readFileContent := func(filename string) (string, error) {
		file, err := os.Open(filename)
		if err != nil {
			return "", fmt.Errorf("无法打开文件 %s: %w", filename, err)
		}
		defer file.Close()

		// 读取文件内容
		content, err := io.ReadAll(file)
		if err != nil {
			return "", fmt.Errorf("无法读取文件 %s: %w", filename, err)
		}

		return string(content), nil
	}

	// 2. 处理文件数据
	processConfigFile := func(filename string) error {
		content, err := readFileContent(filename)
		if err != nil {
			return fmt.Errorf("读取配置文件失败: %w", err)
		}

		if content == "" {
			return errors.New("配置文件为空")
		}

		fmt.Printf("成功读取配置文件 %s，内容长度: %d\n", filename, len(content))
		return nil
	}

	// 测试文件处理
	testFiles := []string{
		"go.mod",          // 存在的文件
		"nonexistent.txt", // 不存在的文件
	}

	for _, filename := range testFiles {
		if err := processConfigFile(filename); err != nil {
			fmt.Printf("文件处理失败: %v\n", err)

			// 检查是否为特定类型的错误
			if os.IsNotExist(err) {
				fmt.Println("  -> 文件不存在")
			} else if os.IsPermission(err) {
				fmt.Println("  -> 权限不足")
			}
		}
	}

	// 3. 批量文件处理
	batchProcess := func(filenames []string) []error {
		var errors []error

		for _, filename := range filenames {
			if err := processConfigFile(filename); err != nil {
				errors = append(errors, fmt.Errorf("文件 %s: %w", filename, err))
			}
		}

		return errors
	}

	if errs := batchProcess(testFiles); len(errs) > 0 {
		fmt.Printf("批处理完成，%d个错误:\n", len(errs))
		for i, err := range errs {
			fmt.Printf("  %d. %v\n", i+1, err)
		}
	}
}

// 预定义常见错误
var (
	ErrInvalidFormat = errors.New("格式无效")
	ErrOutOfRange    = errors.New("超出范围")
	ErrNotFound      = errors.New("未找到")
)

// 错误缓存类型
type ErrorCache struct {
	cache map[string]error
}

func (ec *ErrorCache) GetError(key string, creator func() error) error {
	if ec.cache == nil {
		ec.cache = make(map[string]error)
	}

	if err, exists := ec.cache[key]; exists {
		return err
	}

	err := creator()
	ec.cache[key] = err
	return err
}

// 性能相关的错误处理
func performanceConsiderations() {
	fmt.Println("\n=== 性能考虑 ===")

	// 1. 避免频繁的错误创建
	// 高效的错误检查
	fastValidation := func(value string) error {
		if value == "" {
			return ErrInvalidFormat // 重用预定义错误
		}

		if num, err := strconv.Atoi(value); err != nil {
			return ErrInvalidFormat
		} else if num < 0 || num > 100 {
			return ErrOutOfRange
		}

		return nil
	}

	// 测试高效验证
	testValues := []string{"50", "", "abc", "150", "25"}
	for _, value := range testValues {
		if err := fastValidation(value); err != nil {
			fmt.Printf("验证 '%s' 失败: %v\n", value, err)
		} else {
			fmt.Printf("验证 '%s' 成功\n", value)
		}
	}

	// 2. 错误缓存（对于复杂错误创建）
	errorCache := &ErrorCache{}

	expensiveErrorCreation := func(code int) error {
		return errorCache.GetError(fmt.Sprintf("error_%d", code), func() error {
			// 模拟复杂的错误创建
			return fmt.Errorf("复杂错误 [代码:%d] - 包含详细信息", code)
		})
	}

	// 测试错误缓存
	for i := 0; i < 3; i++ {
		err := expensiveErrorCreation(404)
		fmt.Printf("错误实例 %d: %v\n", i+1, err)
	}
}

func main() {
	fmt.Println("=== Go语言错误处理详解 ===")
	fmt.Println("本文件演示Go语言的错误处理机制和最佳实践")

	basicErrorHandling()
	customErrorTypes()
	errorWrapping()
	panicAndRecover()
	errorHandlingBestPractices()
	fileProcessingExample()
	performanceConsiderations()

	fmt.Println("\n=== 错误处理总结 ===")
	fmt.Println("1. 显式错误处理：错误是值，不是异常")
	fmt.Println("2. 多返回值：函数返回结果和错误")
	fmt.Println("3. 自定义错误：实现error接口")
	fmt.Println("4. 错误包装：使用%w创建错误链")
	fmt.Println("5. panic/recover：用于不可恢复的错误")
	fmt.Println("6. 最佳实践：总是检查错误，提供有意义信息")
	fmt.Println("7. 性能优化：重用错误，避免频繁创建")
}

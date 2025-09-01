// 09_file_io.go - Go语言文件和I/O操作详解
// 这个文件介绍Go语言的文件操作、I/O接口和网络编程基础

package main

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// 定义包级别的结构体
type Address struct {
	Street   string `json:"street"`
	City     string `json:"city"`
	PostCode string `json:"post_code"`
}

type Person struct {
	ID       int       `json:"id"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	Age      int       `json:"age,omitempty"`
	Hobbies  []string  `json:"hobbies,omitempty"`
	Address  *Address  `json:"address,omitempty"`
	CreateAt time.Time `json:"created_at"`
}

// 基本文件操作
func basicFileOperations() {
	fmt.Println("=== 基本文件操作 ===")

	// Go的文件操作通过os包实现
	// 与Java对比：
	// Java: File, FileInputStream, FileOutputStream, Files
	// Go: os.File, os.Open, os.Create等

	// 1. 创建文件
	fmt.Println("--- 创建和写入文件 ---")

	filename := "example.txt"

	// 创建文件（如果存在会覆盖）
	file, err := os.Create(filename)
	if err != nil {
		fmt.Printf("创建文件失败: %v\n", err)
		return
	}
	defer file.Close() // 确保文件关闭

	// 写入数据
	content := []string{
		"Hello, World!",
		"这是第二行",
		"Go语言文件操作示例",
		"包含中文字符",
	}

	for i, line := range content {
		if _, err := file.WriteString(fmt.Sprintf("行%d: %s\n", i+1, line)); err != nil {
			fmt.Printf("写入失败: %v\n", err)
			return
		}
	}

	fmt.Printf("成功创建并写入文件: %s\n", filename)

	// 2. 读取文件
	fmt.Println("\n--- 读取文件 ---")

	// 方法1: 一次性读取整个文件
	if data, err := ioutil.ReadFile(filename); err == nil {
		fmt.Printf("文件内容 (ReadFile):\n%s", data)
	} else {
		fmt.Printf("读取文件失败: %v\n", err)
	}

	// 方法2: 打开文件并逐行读取
	fmt.Println("\n逐行读取:")
	file2, err := os.Open(filename)
	if err != nil {
		fmt.Printf("打开文件失败: %v\n", err)
		return
	}
	defer file2.Close()

	scanner := bufio.NewScanner(file2)
	lineNum := 1
	for scanner.Scan() {
		fmt.Printf("第%d行: %s\n", lineNum, scanner.Text())
		lineNum++
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("扫描错误: %v\n", err)
	}

	// 3. 文件信息
	fmt.Println("\n--- 文件信息 ---")

	if fileInfo, err := os.Stat(filename); err == nil {
		fmt.Printf("文件名: %s\n", fileInfo.Name())
		fmt.Printf("文件大小: %d 字节\n", fileInfo.Size())
		fmt.Printf("修改时间: %s\n", fileInfo.ModTime().Format("2006-01-02 15:04:05"))
		fmt.Printf("是否为目录: %t\n", fileInfo.IsDir())
		fmt.Printf("权限: %s\n", fileInfo.Mode())
	}

	// 4. 删除文件
	fmt.Println("\n--- 清理文件 ---")
	if err := os.Remove(filename); err == nil {
		fmt.Printf("成功删除文件: %s\n", filename)
	} else {
		fmt.Printf("删除文件失败: %v\n", err)
	}
}

// 高级文件操作
func advancedFileOperations() {
	fmt.Println("\n=== 高级文件操作 ===")

	// 1. 文件权限和属性
	fmt.Println("--- 文件权限 ---")

	filename := "permission_test.txt"

	// 创建文件并设置权限
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf("创建文件失败: %v\n", err)
		return
	}
	defer file.Close()
	defer os.Remove(filename) // 清理

	file.WriteString("权限测试文件\n")

	// 修改权限
	if err := os.Chmod(filename, 0755); err == nil {
		fmt.Printf("成功修改文件权限为 0755\n")
	}

	// 检查权限
	if info, err := os.Stat(filename); err == nil {
		fmt.Printf("当前权限: %s\n", info.Mode())
	}

	// 2. 文件复制
	fmt.Println("\n--- 文件复制 ---")

	sourceFile := "source.txt"
	destFile := "destination.txt"

	// 创建源文件
	if source, err := os.Create(sourceFile); err == nil {
		source.WriteString("这是要复制的内容\n包含多行文本\n")
		source.Close()

		// 复制文件
		if err := copyFile(sourceFile, destFile); err == nil {
			fmt.Printf("成功复制 %s 到 %s\n", sourceFile, destFile)

			// 验证复制结果
			if data, err := ioutil.ReadFile(destFile); err == nil {
				fmt.Printf("复制的内容:\n%s", data)
			}
		} else {
			fmt.Printf("复制失败: %v\n", err)
		}

		// 清理
		os.Remove(sourceFile)
		os.Remove(destFile)
	}

	// 3. 临时文件
	fmt.Println("\n--- 临时文件 ---")

	// 创建临时文件
	tempFile, err := ioutil.TempFile("", "example_*.txt")
	if err != nil {
		fmt.Printf("创建临时文件失败: %v\n", err)
		return
	}
	defer os.Remove(tempFile.Name()) // 清理临时文件
	defer tempFile.Close()

	fmt.Printf("临时文件路径: %s\n", tempFile.Name())

	// 写入临时文件
	tempFile.WriteString("这是临时文件内容\n")
	tempFile.WriteString("临时文件会自动清理\n")

	// 创建临时目录
	tempDir, err := ioutil.TempDir("", "example_dir_")
	if err != nil {
		fmt.Printf("创建临时目录失败: %v\n", err)
		return
	}
	defer os.RemoveAll(tempDir) // 清理临时目录

	fmt.Printf("临时目录路径: %s\n", tempDir)

	// 4. 文件查找和遍历
	fmt.Println("\n--- 文件遍历 ---")

	// 创建测试目录结构
	testDir := "test_dir"
	os.MkdirAll(filepath.Join(testDir, "subdir1"), 0755)
	os.MkdirAll(filepath.Join(testDir, "subdir2"), 0755)

	// 创建测试文件
	testFiles := []string{
		filepath.Join(testDir, "file1.txt"),
		filepath.Join(testDir, "file2.go"),
		filepath.Join(testDir, "subdir1", "nested1.txt"),
		filepath.Join(testDir, "subdir2", "nested2.go"),
	}

	for _, filename := range testFiles {
		if file, err := os.Create(filename); err == nil {
			file.WriteString(fmt.Sprintf("内容: %s\n", filepath.Base(filename)))
			file.Close()
		}
	}
	defer os.RemoveAll(testDir) // 清理

	// 遍历目录
	fmt.Printf("遍历目录 %s:\n", testDir)
	err = filepath.Walk(testDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		indent := strings.Repeat("  ", strings.Count(path, string(os.PathSeparator))-1)
		if info.IsDir() {
			fmt.Printf("%s📁 %s/\n", indent, info.Name())
		} else {
			fmt.Printf("%s📄 %s (%d bytes)\n", indent, info.Name(), info.Size())
		}
		return nil
	})

	if err != nil {
		fmt.Printf("遍历错误: %v\n", err)
	}
}

// 文件复制函数
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

// I/O接口和缓冲
func ioInterfacesAndBuffering() {
	fmt.Println("\n=== I/O接口和缓冲 ===")

	// Go的I/O接口设计优雅
	// 与Java对比：
	// Java: InputStream, OutputStream, Reader, Writer
	// Go: io.Reader, io.Writer, io.Closer等

	// 1. io.Reader和io.Writer接口
	fmt.Println("--- I/O接口 ---")

	// 字符串实现了io.Reader
	content := "Hello, Go I/O interfaces!\n这是多行内容\n包含中文字符"
	reader := strings.NewReader(content)

	// 使用io.Reader接口
	buffer := make([]byte, 10)
	fmt.Println("按块读取内容:")
	for {
		n, err := reader.Read(buffer)
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Printf("读取错误: %v\n", err)
			break
		}
		fmt.Printf("读取了 %d 字节: %q\n", n, string(buffer[:n]))
	}

	// 2. 缓冲I/O
	fmt.Println("\n--- 缓冲I/O ---")

	filename := "buffered_test.txt"

	// 缓冲写入
	file, err := os.Create(filename)
	if err != nil {
		fmt.Printf("创建文件失败: %v\n", err)
		return
	}
	defer file.Close()
	defer os.Remove(filename)

	// 使用缓冲写入器
	writer := bufio.NewWriter(file)

	lines := []string{
		"缓冲写入测试",
		"第二行内容",
		"第三行内容",
		"最后一行",
	}

	for _, line := range lines {
		writer.WriteString(line + "\n")
	}

	// 刷新缓冲区
	writer.Flush()
	fmt.Printf("使用缓冲写入了 %d 行\n", len(lines))

	// 缓冲读取
	file2, err := os.Open(filename)
	if err != nil {
		fmt.Printf("打开文件失败: %v\n", err)
		return
	}
	defer file2.Close()

	reader2 := bufio.NewReader(file2)
	fmt.Println("缓冲读取结果:")

	lineNum := 1
	for {
		line, err := reader2.ReadString('\n')
		if err == io.EOF {
			if len(line) > 0 {
				fmt.Printf("第%d行: %s", lineNum, line)
			}
			break
		}
		if err != nil {
			fmt.Printf("读取错误: %v\n", err)
			break
		}
		fmt.Printf("第%d行: %s", lineNum, line)
		lineNum++
	}

	// 3. io.MultiWriter - 同时写入多个目标
	fmt.Println("\n--- MultiWriter ---")

	var buffer1, buffer2 strings.Builder

	// 创建多重写入器
	multiWriter := io.MultiWriter(&buffer1, &buffer2, os.Stdout)

	fmt.Print("MultiWriter输出: ")
	multiWriter.Write([]byte("这段文本会同时写入多个目标\n"))

	fmt.Printf("buffer1内容: %s", buffer1.String())
	fmt.Printf("buffer2内容: %s", buffer2.String())

	// 4. io.TeeReader - 读取时同时复制
	fmt.Println("\n--- TeeReader ---")

	source := strings.NewReader("TeeReader测试内容")
	var teeBuffer strings.Builder

	// 创建TeeReader，读取时会同时写入teeBuffer
	teeReader := io.TeeReader(source, &teeBuffer)

	// 读取数据
	data, err := io.ReadAll(teeReader)
	if err == nil {
		fmt.Printf("读取的数据: %s\n", data)
		fmt.Printf("Tee缓冲内容: %s\n", teeBuffer.String())
	}
}

// JSON和XML处理
func jsonAndXMLProcessing() {
	fmt.Println("\n=== JSON和XML处理 ===")

	// 1. JSON处理
	fmt.Println("--- JSON处理 ---")

	// 创建测试数据
	person := Person{
		ID:      1,
		Name:    "张三",
		Email:   "zhangsan@example.com",
		Age:     28,
		Hobbies: []string{"阅读", "游泳", "编程"},
		Address: &Address{
			Street:   "中关村大街1号",
			City:     "北京",
			PostCode: "100000",
		},
		CreateAt: time.Now(),
	}

	// 序列化为JSON
	jsonData, err := json.MarshalIndent(person, "", "  ")
	if err != nil {
		fmt.Printf("JSON序列化失败: %v\n", err)
		return
	}

	fmt.Printf("JSON序列化结果:\n%s\n", jsonData)

	// 写入JSON文件
	jsonFile := "person.json"
	if err := ioutil.WriteFile(jsonFile, jsonData, 0644); err == nil {
		fmt.Printf("JSON数据已保存到 %s\n", jsonFile)
	}
	defer os.Remove(jsonFile)

	// 从JSON文件读取并反序列化
	if fileData, err := ioutil.ReadFile(jsonFile); err == nil {
		var loadedPerson Person
		if err := json.Unmarshal(fileData, &loadedPerson); err == nil {
			fmt.Printf("从JSON文件加载的数据:\n")
			fmt.Printf("  姓名: %s\n", loadedPerson.Name)
			fmt.Printf("  邮箱: %s\n", loadedPerson.Email)
			fmt.Printf("  爱好: %v\n", loadedPerson.Hobbies)
			if loadedPerson.Address != nil {
				fmt.Printf("  地址: %s, %s\n", loadedPerson.Address.Street, loadedPerson.Address.City)
			}
			fmt.Printf("  创建时间: %s\n", loadedPerson.CreateAt.Format("2006-01-02 15:04:05"))
		}
	}

	// 2. 流式JSON处理
	fmt.Println("\n--- 流式JSON处理 ---")

	// 创建包含多个JSON对象的文件
	jsonArrayFile := "persons.json"
	persons := []Person{
		{ID: 1, Name: "张三", Email: "zhangsan@example.com", Age: 28},
		{ID: 2, Name: "李四", Email: "lisi@example.com", Age: 32},
		{ID: 3, Name: "王五", Email: "wangwu@example.com", Age: 25},
	}

	// 写入JSON数组
	if arrayData, err := json.MarshalIndent(persons, "", "  "); err == nil {
		ioutil.WriteFile(jsonArrayFile, arrayData, 0644)
	}
	defer os.Remove(jsonArrayFile)

	// 流式读取JSON数组
	if file, err := os.Open(jsonArrayFile); err == nil {
		defer file.Close()

		decoder := json.NewDecoder(file)

		// 读取开始标记 [
		token, err := decoder.Token()
		if err != nil {
			fmt.Printf("读取数组开始失败: %v\n", err)
			return
		}
		fmt.Printf("开始解析JSON数组: %v\n", token)

		// 逐个读取数组元素
		index := 0
		for decoder.More() {
			var person Person
			if err := decoder.Decode(&person); err == nil {
				fmt.Printf("  [%d] %s (%s)\n", index, person.Name, person.Email)
				index++
			}
		}

		// 读取结束标记 ]
		token, err = decoder.Token()
		if err != nil {
			fmt.Printf("读取数组结束失败: %v\n", err)
		}
	}
}

// 文件压缩和解压
func fileCompressionExample() {
	fmt.Println("\n=== 文件压缩示例 ===")

	// 1. Gzip压缩
	fmt.Println("--- Gzip压缩 ---")

	originalFile := "compress_test.txt"
	compressedFile := "compress_test.txt.gz"

	// 创建测试文件
	testContent := strings.Repeat("这是一行重复的测试内容，用于测试压缩效果。\n", 100)
	if err := ioutil.WriteFile(originalFile, []byte(testContent), 0644); err != nil {
		fmt.Printf("创建测试文件失败: %v\n", err)
		return
	}
	defer os.Remove(originalFile)
	defer os.Remove(compressedFile)

	// 压缩文件
	if err := compressFile(originalFile, compressedFile); err == nil {
		// 检查压缩效果
		if originalInfo, err1 := os.Stat(originalFile); err1 == nil {
			if compressedInfo, err2 := os.Stat(compressedFile); err2 == nil {
				originalSize := originalInfo.Size()
				compressedSize := compressedInfo.Size()
				ratio := float64(compressedSize) / float64(originalSize) * 100

				fmt.Printf("原文件大小: %d 字节\n", originalSize)
				fmt.Printf("压缩后大小: %d 字节\n", compressedSize)
				fmt.Printf("压缩率: %.2f%%\n", ratio)
			}
		}
	} else {
		fmt.Printf("压缩失败: %v\n", err)
		return
	}

	// 解压文件
	decompressedFile := "decompressed_test.txt"
	if err := decompressFile(compressedFile, decompressedFile); err == nil {
		fmt.Printf("解压成功: %s\n", decompressedFile)

		// 验证解压结果
		if decompressedData, err := ioutil.ReadFile(decompressedFile); err == nil {
			if string(decompressedData) == testContent {
				fmt.Println("解压数据验证成功！")
			} else {
				fmt.Println("解压数据验证失败！")
			}
		}
		os.Remove(decompressedFile)
	} else {
		fmt.Printf("解压失败: %v\n", err)
	}
}

// Gzip压缩函数
func compressFile(src, dst string) error {
	// 打开源文件
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	// 创建目标文件
	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	// 创建gzip写入器
	gzipWriter := gzip.NewWriter(destFile)
	defer gzipWriter.Close()

	// 复制数据
	_, err = io.Copy(gzipWriter, sourceFile)
	return err
}

// Gzip解压函数
func decompressFile(src, dst string) error {
	// 打开压缩文件
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	// 创建gzip读取器
	gzipReader, err := gzip.NewReader(sourceFile)
	if err != nil {
		return err
	}
	defer gzipReader.Close()

	// 创建目标文件
	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	// 复制解压数据
	_, err = io.Copy(destFile, gzipReader)
	return err
}

// 目录操作
func directoryOperations() {
	fmt.Println("\n=== 目录操作 ===")

	// 1. 创建目录
	fmt.Println("--- 创建目录 ---")

	testDir := "test_directory"
	nestedDir := filepath.Join(testDir, "level1", "level2", "level3")

	// 创建嵌套目录
	if err := os.MkdirAll(nestedDir, 0755); err == nil {
		fmt.Printf("成功创建嵌套目录: %s\n", nestedDir)
	} else {
		fmt.Printf("创建目录失败: %v\n", err)
		return
	}
	defer os.RemoveAll(testDir) // 清理

	// 2. 读取目录内容
	fmt.Println("\n--- 读取目录内容 ---")

	// 在目录中创建一些文件
	testFiles := []string{
		filepath.Join(testDir, "file1.txt"),
		filepath.Join(testDir, "file2.go"),
		filepath.Join(testDir, "file3.md"),
	}

	for _, filename := range testFiles {
		if file, err := os.Create(filename); err == nil {
			file.WriteString(fmt.Sprintf("内容: %s\n", filepath.Base(filename)))
			file.Close()
		}
	}

	// 读取目录内容
	if entries, err := ioutil.ReadDir(testDir); err == nil {
		fmt.Printf("目录 %s 的内容:\n", testDir)
		for _, entry := range entries {
			if entry.IsDir() {
				fmt.Printf("  📁 %s/\n", entry.Name())
			} else {
				fmt.Printf("  📄 %s (%d bytes)\n", entry.Name(), entry.Size())
			}
		}
	}

	// 3. 获取当前目录和改变目录
	fmt.Println("\n--- 目录导航 ---")

	if currentDir, err := os.Getwd(); err == nil {
		fmt.Printf("当前工作目录: %s\n", currentDir)
	}

	// 4. 路径操作
	fmt.Println("\n--- 路径操作 ---")

	samplePath := "/home/user/documents/file.txt"
	fmt.Printf("完整路径: %s\n", samplePath)
	fmt.Printf("目录部分: %s\n", filepath.Dir(samplePath))
	fmt.Printf("文件名: %s\n", filepath.Base(samplePath))
	fmt.Printf("扩展名: %s\n", filepath.Ext(samplePath))

	// 路径拼接
	newPath := filepath.Join("home", "user", "documents", "newfile.txt")
	fmt.Printf("拼接路径: %s\n", newPath)

	// 路径清理
	messyPath := "home//user/../user/./documents//file.txt"
	cleanPath := filepath.Clean(messyPath)
	fmt.Printf("清理前: %s\n", messyPath)
	fmt.Printf("清理后: %s\n", cleanPath)

	// 绝对路径
	if absPath, err := filepath.Abs("example.txt"); err == nil {
		fmt.Printf("相对路径 'example.txt' 的绝对路径: %s\n", absPath)
	}
}

// 文件监视示例（简单版）
func fileWatchingExample() {
	fmt.Println("\n=== 文件监视示例 ===")

	// 创建测试文件
	testFile := "watch_test.txt"
	if file, err := os.Create(testFile); err == nil {
		file.WriteString("初始内容\n")
		file.Close()
	} else {
		fmt.Printf("创建测试文件失败: %v\n", err)
		return
	}
	defer os.Remove(testFile)

	// 获取初始文件信息
	initialInfo, err := os.Stat(testFile)
	if err != nil {
		fmt.Printf("获取文件信息失败: %v\n", err)
		return
	}

	fmt.Printf("开始监视文件: %s\n", testFile)
	fmt.Printf("初始大小: %d 字节\n", initialInfo.Size())
	fmt.Printf("初始修改时间: %s\n", initialInfo.ModTime().Format("15:04:05"))

	// 模拟文件修改
	time.Sleep(1 * time.Second)

	// 修改文件
	if file, err := os.OpenFile(testFile, os.O_APPEND|os.O_WRONLY, 0644); err == nil {
		file.WriteString("添加的内容\n")
		file.Close()
	}

	// 检查变化
	newInfo, err := os.Stat(testFile)
	if err != nil {
		fmt.Printf("获取新文件信息失败: %v\n", err)
		return
	}

	fmt.Printf("修改后大小: %d 字节\n", newInfo.Size())
	fmt.Printf("修改后时间: %s\n", newInfo.ModTime().Format("15:04:05"))

	if newInfo.Size() != initialInfo.Size() {
		fmt.Println("✅ 检测到文件大小变化")
	}

	if newInfo.ModTime().After(initialInfo.ModTime()) {
		fmt.Println("✅ 检测到文件修改时间变化")
	}
}

func main() {
	fmt.Println("=== Go语言文件和I/O操作详解 ===")
	fmt.Println("本文件演示Go语言的文件操作和I/O处理")

	basicFileOperations()
	advancedFileOperations()
	ioInterfacesAndBuffering()
	jsonAndXMLProcessing()
	fileCompressionExample()
	directoryOperations()
	fileWatchingExample()

	fmt.Println("\n=== 文件和I/O总结 ===")
	fmt.Println("1. 基本操作：创建、读取、写入、删除文件")
	fmt.Println("2. 高级功能：权限管理、文件复制、临时文件")
	fmt.Println("3. I/O接口：Reader、Writer、Closer等统一接口")
	fmt.Println("4. 缓冲I/O：提高性能的缓冲读写")
	fmt.Println("5. 格式处理：JSON、XML等结构化数据")
	fmt.Println("6. 压缩功能：Gzip等压缩算法支持")
	fmt.Println("7. 目录操作：目录创建、遍历、路径处理")
	fmt.Println("8. 跨平台：统一的文件系统抽象")
}

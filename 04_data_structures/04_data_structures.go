// 04_data_structures.go - Go语言数据结构详解
// 这个文件介绍Go语言的数组、切片、映射等数据结构

package main

import (
	"fmt"
	"sort"
)

// 定义包级别的接口和结构体
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width, Height float64
}

type Circle struct {
	Radius float64
}

type Student struct {
	ID    int
	Name  string
	Age   int
	Grade string
	Score map[string]int // 科目成绩
}

// 数组（Array）- 固定长度的数据结构
func arrays() {
	fmt.Println("=== 数组（Array）===")

	// 数组声明和初始化
	// 与Java对比：
	// Java: int[] arr = new int[5]; 或 int[] arr = {1, 2, 3, 4, 5};
	// Go: var arr [5]int 或 arr := [5]int{1, 2, 3, 4, 5}

	// 1. 声明数组
	var arr1 [5]int // 零值初始化，所有元素为0
	fmt.Printf("零值数组: %v\n", arr1)

	// 2. 声明并初始化
	arr2 := [5]int{1, 2, 3, 4, 5}
	fmt.Printf("初始化数组: %v\n", arr2)

	// 3. 部分初始化
	arr3 := [5]int{1, 2} // 后面的元素自动为0
	fmt.Printf("部分初始化: %v\n", arr3)

	// 4. 让编译器推断长度
	arr4 := [...]int{10, 20, 30, 40} // 长度为4
	fmt.Printf("自动推断长度: %v, 长度: %d\n", arr4, len(arr4))

	// 5. 指定索引初始化
	arr5 := [5]int{0: 100, 2: 200, 4: 400} // 索引0=100, 索引2=200, 索引4=400
	fmt.Printf("指定索引初始化: %v\n", arr5)

	// 数组操作
	fmt.Printf("arr2[0] = %d\n", arr2[0]) // 访问元素
	arr2[0] = 99                          // 修改元素
	fmt.Printf("修改后 arr2[0] = %d\n", arr2[0])

	// 数组长度
	fmt.Printf("数组长度: %d\n", len(arr2))

	// 遍历数组
	fmt.Print("遍历数组: ")
	for i := 0; i < len(arr2); i++ {
		fmt.Printf("%d ", arr2[i])
	}
	fmt.Println()

	// 使用range遍历
	fmt.Print("range遍历: ")
	for index, value := range arr2 {
		fmt.Printf("[%d]=%d ", index, value)
	}
	fmt.Println()

	// 多维数组
	// Java: int[][] matrix = new int[3][4];
	// Go: var matrix [3][4]int
	var matrix [3][4]int
	matrix[0][0] = 1
	matrix[1][1] = 2
	matrix[2][2] = 3
	fmt.Printf("二维数组: %v\n", matrix)

	// 初始化二维数组
	matrix2 := [3][3]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	fmt.Println("初始化的二维数组:")
	for i, row := range matrix2 {
		fmt.Printf("行%d: %v\n", i, row)
	}

	// 注意：Go中数组是值类型，赋值时会拷贝整个数组
	arr6 := arr2 // 拷贝整个数组
	arr6[0] = 888
	fmt.Printf("原数组: %v\n", arr2) // 不受影响
	fmt.Printf("拷贝数组: %v\n", arr6)
}

// 切片（Slice）- 动态数组
func slices() {
	fmt.Println("\n=== 切片（Slice）===")

	// 切片是对数组的抽象，提供动态数组功能
	// 与Java对比：
	// Java: ArrayList<Integer> list = new ArrayList<>();
	// Go: var slice []int 或 slice := make([]int, 0)

	// 1. 声明切片
	var slice1 []int // 零值为nil
	fmt.Printf("空切片: %v, 长度: %d, 容量: %d, 是否为nil: %t\n", slice1, len(slice1), cap(slice1), slice1 == nil)

	// 2. 使用make创建切片
	slice2 := make([]int, 5)     // 长度为5，容量为5
	slice3 := make([]int, 3, 10) // 长度为3，容量为10
	fmt.Printf("make切片: %v, 长度: %d, 容量: %d\n", slice2, len(slice2), cap(slice2))
	fmt.Printf("make切片: %v, 长度: %d, 容量: %d\n", slice3, len(slice3), cap(slice3))

	// 3. 切片字面量
	slice4 := []int{1, 2, 3, 4, 5}
	fmt.Printf("字面量切片: %v\n", slice4)

	// 4. 从数组创建切片
	arr := [5]int{10, 20, 30, 40, 50}
	slice5 := arr[1:4] // 从索引1到3（不包括4）
	slice6 := arr[:3]  // 从开始到索引2
	slice7 := arr[2:]  // 从索引2到结束
	slice8 := arr[:]   // 整个数组

	fmt.Printf("原数组: %v\n", arr)
	fmt.Printf("arr[1:4]: %v\n", slice5)
	fmt.Printf("arr[:3]: %v\n", slice6)
	fmt.Printf("arr[2:]: %v\n", slice7)
	fmt.Printf("arr[:]: %v\n", slice8)

	// 切片操作
	fmt.Println("\n--- 切片操作 ---")

	// append：向切片追加元素
	// Java: list.add(element) 或 list.addAll(collection)
	// Go: slice = append(slice, element...)
	nums := []int{1, 2, 3}
	fmt.Printf("原切片: %v\n", nums)

	nums = append(nums, 4) // 追加单个元素
	fmt.Printf("追加4: %v\n", nums)

	nums = append(nums, 5, 6, 7) // 追加多个元素
	fmt.Printf("追加5,6,7: %v\n", nums)

	other := []int{8, 9, 10}
	nums = append(nums, other...) // 追加另一个切片
	fmt.Printf("追加切片: %v\n", nums)

	// copy：复制切片
	// Java: Collections.copy() 或 System.arraycopy()
	// Go: copy(dst, src)
	source := []int{1, 2, 3, 4, 5}
	target := make([]int, len(source))
	copied := copy(target, source)
	fmt.Printf("复制: 源=%v, 目标=%v, 复制了%d个元素\n", source, target, copied)

	// 删除元素（Go没有内置删除函数）
	// 删除索引为2的元素
	index := 2
	nums = append(nums[:index], nums[index+1:]...)
	fmt.Printf("删除索引%d后: %v\n", index, nums)

	// 插入元素
	index = 2
	value := 999
	nums = append(nums[:index], append([]int{value}, nums[index:]...)...)
	fmt.Printf("在索引%d插入%d: %v\n", index, value, nums)
}

// 映射（Map）- 键值对数据结构
func maps() {
	fmt.Println("\n=== 映射（Map）===")

	// Map类似Java的HashMap
	// Java: Map<String, Integer> map = new HashMap<>();
	// Go: var m map[string]int 或 m := make(map[string]int)

	// 1. 声明map
	var map1 map[string]int // 零值为nil，不能直接使用
	fmt.Printf("空map: %v, 长度: %d, 是否为nil: %t\n", map1, len(map1), map1 == nil)

	// 2. 使用make创建map
	map2 := make(map[string]int)
	fmt.Printf("make map: %v, 长度: %d\n", map2, len(map2))

	// 3. map字面量
	map3 := map[string]int{
		"apple":  5,
		"banana": 3,
		"orange": 8,
	}
	fmt.Printf("字面量map: %v\n", map3)

	// map操作
	fmt.Println("\n--- map操作 ---")

	// 添加/修改元素
	// Java: map.put(key, value)
	// Go: map[key] = value
	scores := make(map[string]int)
	scores["张三"] = 95
	scores["李四"] = 87
	scores["王五"] = 92
	fmt.Printf("学生成绩: %v\n", scores)

	// 访问元素
	// Java: Integer score = map.get("张三")
	// Go: score := map["张三"] 或 score, ok := map["张三"]
	score := scores["张三"]
	fmt.Printf("张三的成绩: %d\n", score)

	// 安全访问（检查键是否存在）
	score, exists := scores["赵六"]
	if exists {
		fmt.Printf("赵六的成绩: %d\n", score)
	} else {
		fmt.Println("赵六不在成绩单中")
	}

	// 更简洁的检查方式
	if score, ok := scores["李四"]; ok {
		fmt.Printf("李四的成绩: %d\n", score)
	}

	// 删除元素
	// Java: map.remove(key)
	// Go: delete(map, key)
	delete(scores, "王五")
	fmt.Printf("删除王五后: %v\n", scores)

	// 遍历map
	fmt.Println("遍历map:")
	for name, score := range scores {
		fmt.Printf("  %s: %d分\n", name, score)
	}

	// 只遍历键
	fmt.Print("所有学生: ")
	for name := range scores {
		fmt.Printf("%s ", name)
	}
	fmt.Println()

	// 只遍历值
	fmt.Print("所有成绩: ")
	for _, score := range scores {
		fmt.Printf("%d ", score)
	}
	fmt.Println()

	// map的值为切片
	fmt.Println("\n--- map的值为切片 ---")
	studentCourses := map[string][]string{
		"张三": {"数学", "物理", "化学"},
		"李四": {"语文", "英语", "历史"},
		"王五": {"数学", "英语"},
	}

	// 添加课程
	studentCourses["张三"] = append(studentCourses["张三"], "生物")

	fmt.Println("学生课程:")
	for student, courses := range studentCourses {
		fmt.Printf("  %s: %v\n", student, courses)
	}

	// 嵌套map
	fmt.Println("\n--- 嵌套map ---")
	classScores := map[string]map[string]int{
		"一班": {
			"张三": 95,
			"李四": 87,
		},
		"二班": {
			"王五": 92,
			"赵六": 88,
		},
	}

	fmt.Println("班级成绩:")
	for class, students := range classScores {
		fmt.Printf("  %s:\n", class)
		for student, score := range students {
			fmt.Printf("    %s: %d分\n", student, score)
		}
	}
}

// 结构体（Struct）- 自定义数据类型
func structs() {
	fmt.Println("\n=== 结构体（Struct）===")

	// 结构体类似Java的类，但没有继承
	// Java: class Person { private String name; private int age; }
	// Go: type Person struct { Name string; Age int }

	// 定义结构体
	type Person struct {
		Name    string
		Age     int
		Email   string
		Address string
	}

	// 1. 结构体字面量
	person1 := Person{
		Name:    "张三",
		Age:     25,
		Email:   "zhangsan@example.com",
		Address: "北京市",
	}
	fmt.Printf("person1: %+v\n", person1) // %+v显示字段名

	// 2. 按字段顺序初始化（不推荐）
	person2 := Person{"李四", 30, "lisi@example.com", "上海市"}
	fmt.Printf("person2: %v\n", person2)

	// 3. 部分初始化
	person3 := Person{
		Name: "王五",
		Age:  28,
	}
	fmt.Printf("person3: %+v\n", person3)

	// 4. 零值初始化
	var person4 Person
	fmt.Printf("零值person: %+v\n", person4)

	// 访问和修改字段
	fmt.Printf("姓名: %s, 年龄: %d\n", person1.Name, person1.Age)
	person1.Age = 26
	fmt.Printf("修改年龄后: %s, %d岁\n", person1.Name, person1.Age)

	// 结构体指针
	// Java: Person person = new Person();
	// Go: person := &Person{} 或 person := new(Person)
	personPtr := &Person{
		Name: "赵六",
		Age:  35,
	}

	// Go自动解引用，不需要 personPtr->Name
	fmt.Printf("指针访问: %s, %d岁\n", personPtr.Name, personPtr.Age)
	personPtr.Age = 36
	fmt.Printf("修改后: %s, %d岁\n", personPtr.Name, personPtr.Age)

	// 嵌套结构体
	type Address struct {
		Street   string
		City     string
		PostCode string
	}

	type Employee struct {
		Person   // 匿名字段（嵌入）
		ID       int
		Position string
		Address  Address // 命名字段
	}

	emp := Employee{
		Person: Person{
			Name:  "职员一",
			Age:   30,
			Email: "emp1@company.com",
		},
		ID:       1001,
		Position: "软件工程师",
		Address: Address{
			Street:   "中关村大街1号",
			City:     "北京",
			PostCode: "100000",
		},
	}

	fmt.Printf("员工信息: %+v\n", emp)
	// 可以直接访问嵌入结构体的字段
	fmt.Printf("员工姓名: %s\n", emp.Name) // 等价于 emp.Person.Name
	fmt.Printf("员工地址: %s, %s\n", emp.Address.Street, emp.Address.City)
}

// 接口（Interface）- 定义行为契约
func interfaces() {
	fmt.Println("\n=== 接口（Interface）===")

	// 接口定义了方法签名，类似Java的interface
	// Java: interface Drawable { void draw(); }
	// Go: type Drawable interface { Draw() }

	// 使用已在包级别定义的接口和结构体
	var shape Shape

	// Rectangle实现了Shape接口
	shape = Rectangle{Width: 5, Height: 3}
	fmt.Printf("矩形 - 面积: %.2f, 周长: %.2f\n", shape.Area(), shape.Perimeter())

	// Circle也实现了Shape接口
	shape = Circle{Radius: 2.5}
	fmt.Printf("圆形 - 面积: %.2f, 周长: %.2f\n", shape.Area(), shape.Perimeter())

	// 接口切片
	shapes := []Shape{
		Rectangle{Width: 4, Height: 6},
		Circle{Radius: 3},
		Rectangle{Width: 2, Height: 8},
	}

	fmt.Println("所有形状:")
	for i, s := range shapes {
		fmt.Printf("  形状%d - 面积: %.2f\n", i+1, s.Area())
	}

	// 空接口 interface{}
	// 类似Java的Object，可以存储任何类型
	var anything interface{}
	anything = 42
	fmt.Printf("空接口存储int: %v\n", anything)
	anything = "hello"
	fmt.Printf("空接口存储string: %v\n", anything)
	anything = []int{1, 2, 3}
	fmt.Printf("空接口存储slice: %v\n", anything)

	// 类型断言
	if str, ok := anything.(string); ok {
		fmt.Printf("断言为字符串: %s\n", str)
	} else {
		fmt.Println("不是字符串类型")
	}
}

// 为Rectangle实现Shape接口的方法
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// 为Circle实现Shape接口的方法
func (c Circle) Area() float64 {
	return 3.14159 * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * 3.14159 * c.Radius
}

// 实际应用示例：学生管理系统
func studentManagementExample() {
	fmt.Println("\n=== 学生管理系统示例 ===")

	// 创建学生数据
	students := []Student{
		{
			ID:    1001,
			Name:  "张三",
			Age:   16,
			Grade: "高一",
			Score: map[string]int{"数学": 95, "语文": 87, "英语": 92},
		},
		{
			ID:    1002,
			Name:  "李四",
			Age:   17,
			Grade: "高二",
			Score: map[string]int{"数学": 88, "语文": 94, "英语": 89},
		},
		{
			ID:    1003,
			Name:  "王五",
			Age:   16,
			Grade: "高一",
			Score: map[string]int{"数学": 92, "语文": 85, "英语": 95},
		},
	}

	// 显示所有学生信息
	fmt.Println("所有学生信息:")
	for _, student := range students {
		fmt.Printf("  %s\n", student)
		fmt.Printf("    平均分: %.2f\n", student.AverageScore())

		// 显示各科成绩
		fmt.Print("    成绩: ")
		for subject, score := range student.Score {
			fmt.Printf("%s:%d ", subject, score)
		}
		fmt.Println()
	}

	// 按平均分排序
	sort.Slice(students, func(i, j int) bool {
		return students[i].AverageScore() > students[j].AverageScore()
	})

	fmt.Println("\n按平均分排序后:")
	for i, student := range students {
		fmt.Printf("  第%d名: %s, 平均分: %.2f\n", i+1, student.Name, student.AverageScore())
	}

	// 统计各年级人数
	gradeCount := make(map[string]int)
	for _, student := range students {
		gradeCount[student.Grade]++
	}

	fmt.Println("\n各年级人数统计:")
	for grade, count := range gradeCount {
		fmt.Printf("  %s: %d人\n", grade, count)
	}
}

// 学生方法
func (s Student) AverageScore() float64 {
	if len(s.Score) == 0 {
		return 0
	}
	total := 0
	for _, score := range s.Score {
		total += score
	}
	return float64(total) / float64(len(s.Score))
}

func (s Student) String() string {
	return fmt.Sprintf("学生[ID:%d, 姓名:%s, 年龄:%d, 年级:%s]", s.ID, s.Name, s.Age, s.Grade)
}

func main() {
	fmt.Println("=== Go语言数据结构详解 ===")
	fmt.Println("本文件演示Go语言的各种数据结构")

	arrays()
	slices()
	maps()
	structs()
	interfaces()
	studentManagementExample()

	fmt.Println("\n=== 数据结构总结 ===")
	fmt.Println("1. 数组：固定长度，值类型，性能高")
	fmt.Println("2. 切片：动态数组，引用类型，使用灵活")
	fmt.Println("3. 映射：键值对存储，类似HashMap")
	fmt.Println("4. 结构体：自定义类型，可以有方法")
	fmt.Println("5. 接口：定义行为契约，支持多态")
	fmt.Println("6. 组合优于继承：Go通过嵌入实现代码复用")
}

// 05_pointers_and_memory.go - Go语言指针和内存管理详解
// 这个文件介绍Go语言的指针概念、内存管理和垃圾回收

package main

import (
	"fmt"
	"unsafe"
)

// 指针基础概念
func pointerBasics() {
	fmt.Println("=== 指针基础概念 ===")

	// 与Java对比：
	// Java: 所有对象都是引用，基本类型是值；没有显式指针概念
	// Go: 有显式的指针概念，可以获取任何变量的地址

	// 1. 声明和初始化变量
	var num int = 42
	var str string = "Hello"

	// 2. 获取变量的地址（使用&操作符）
	var numPtr *int = &num    // numPtr是指向int的指针
	var strPtr *string = &str // strPtr是指向string的指针

	fmt.Printf("变量值: num=%d, str=%s\n", num, str)
	fmt.Printf("变量地址: &num=%p, &str=%p\n", &num, &str)
	fmt.Printf("指针值: numPtr=%p, strPtr=%p\n", numPtr, strPtr)

	// 3. 解引用指针（使用*操作符）
	fmt.Printf("指针解引用: *numPtr=%d, *strPtr=%s\n", *numPtr, *strPtr)

	// 4. 通过指针修改值
	*numPtr = 100
	*strPtr = "World"
	fmt.Printf("通过指针修改后: num=%d, str=%s\n", num, str)

	// 5. 零值指针
	var nilPtr *int
	fmt.Printf("零值指针: nilPtr=%v, 是否为nil: %t\n", nilPtr, nilPtr == nil)

	// 注意：解引用nil指针会导致panic
	// *nilPtr = 10  // 这会引发panic

	// 6. 指针的指针
	var ptrToPtr **int = &numPtr
	fmt.Printf("指针的指针: ptrToPtr=%p, *ptrToPtr=%p, **ptrToPtr=%d\n", ptrToPtr, *ptrToPtr, **ptrToPtr)
}

// new函数 - 分配内存
func newFunction() {
	fmt.Println("\n=== new函数 ===")

	// new函数分配内存并返回指针
	// 与Java对比：
	// Java: Integer obj = new Integer(0); (自动装箱后很少直接用)
	// Go: ptr := new(int)

	// 1. 使用new分配内存
	ptr := new(int) // 分配一个int的内存，返回指针
	fmt.Printf("new(int): ptr=%p, *ptr=%d\n", ptr, *ptr)

	*ptr = 42 // 给分配的内存赋值
	fmt.Printf("赋值后: *ptr=%d\n", *ptr)

	// 2. new vs 直接取地址
	var num int = 42
	ptr1 := &num     // 取已存在变量的地址
	ptr2 := new(int) // 分配新内存
	*ptr2 = 42

	fmt.Printf("&num: %p, new(int): %p\n", ptr1, ptr2)
	fmt.Printf("值相等: %t, 地址相等: %t\n", *ptr1 == *ptr2, ptr1 == ptr2)

	// 3. new用于复杂类型
	type Person struct {
		Name string
		Age  int
	}

	personPtr := new(Person) // 分配Person内存，字段为零值
	fmt.Printf("new(Person): %+v\n", *personPtr)

	personPtr.Name = "张三" // 等价于 (*personPtr).Name = "张三"
	personPtr.Age = 25
	fmt.Printf("赋值后: %+v\n", *personPtr)
}

// make函数 - 创建slice、map、channel
func makeFunction() {
	fmt.Println("\n=== make函数 ===")

	// make函数用于创建slice、map、channel
	// 与Java对比：
	// Java: List<Integer> list = new ArrayList<>(); Map<String, Integer> map = new HashMap<>();
	// Go: slice := make([]int, 0); map := make(map[string]int)

	// 1. make创建slice
	slice1 := make([]int, 5)     // 长度为5，容量为5
	slice2 := make([]int, 3, 10) // 长度为3，容量为10

	fmt.Printf("slice1: %v, len=%d, cap=%d\n", slice1, len(slice1), cap(slice1))
	fmt.Printf("slice2: %v, len=%d, cap=%d\n", slice2, len(slice2), cap(slice2))

	// 2. make创建map
	m := make(map[string]int)
	m["apple"] = 5
	m["banana"] = 3
	fmt.Printf("map: %v\n", m)

	// 3. make创建channel（后续章节详细介绍）
	ch := make(chan int, 2) // 带缓冲的channel
	fmt.Printf("channel: %v\n", ch)

	// 4. new vs make的区别
	// new返回指针，make返回类型本身
	slicePtr := new([]int)     // *[]int类型
	sliceVal := make([]int, 0) // []int类型

	fmt.Printf("new([]int): %T, %v\n", slicePtr, slicePtr)
	fmt.Printf("make([]int, 0): %T, %v\n", sliceVal, sliceVal)
}

// 指针作为函数参数
func pointerParameters() {
	fmt.Println("\n=== 指针作为函数参数 ===")

	// 值传递 vs 指针传递
	// Java: 基本类型是值传递，对象是引用传递
	// Go: 可以明确选择值传递还是指针传递

	// 值传递函数
	modifyByValue := func(num int) {
		num = 100
		fmt.Printf("函数内修改值: %d\n", num)
	}

	// 指针传递函数
	modifyByPointer := func(numPtr *int) {
		*numPtr = 200
		fmt.Printf("函数内通过指针修改: %d\n", *numPtr)
	}

	num := 42
	fmt.Printf("原始值: %d\n", num)

	modifyByValue(num)
	fmt.Printf("值传递后: %d\n", num) // 值不变

	modifyByPointer(&num)
	fmt.Printf("指针传递后: %d\n", num) // 值改变

	// 结构体的值传递 vs 指针传递
	type Person struct {
		Name string
		Age  int
	}

	// 值传递（会拷贝整个结构体）
	updatePersonByValue := func(p Person) {
		p.Age = 30
		fmt.Printf("函数内修改结构体: %+v\n", p)
	}

	// 指针传递（传递指针，不拷贝结构体）
	updatePersonByPointer := func(p *Person) {
		p.Age = 35
		fmt.Printf("函数内通过指针修改: %+v\n", *p)
	}

	person := Person{Name: "张三", Age: 25}
	fmt.Printf("原始结构体: %+v\n", person)

	updatePersonByValue(person)
	fmt.Printf("值传递后: %+v\n", person) // 不变

	updatePersonByPointer(&person)
	fmt.Printf("指针传递后: %+v\n", person) // 改变
}

// 指针与切片、映射
func pointerWithSliceMap() {
	fmt.Println("\n=== 指针与切片、映射 ===")

	// 切片和映射本身就是引用类型
	// Java: ArrayList和HashMap都是引用类型
	// Go: slice和map是引用类型，但仍然可以取指针

	// 1. 切片的引用特性
	modifySlice := func(s []int) {
		s[0] = 999 // 修改切片元素
		fmt.Printf("函数内修改切片: %v\n", s)
	}

	slice := []int{1, 2, 3, 4, 5}
	fmt.Printf("原始切片: %v\n", slice)
	modifySlice(slice)
	fmt.Printf("函数调用后切片: %v\n", slice) // 元素被修改

	// 2. 重新分配切片
	reallocateSlice := func(s []int) {
		s = append(s, 6, 7, 8) // 可能重新分配内存
		fmt.Printf("函数内重新分配: %v\n", s)
	}

	reallocateSlice(slice)
	fmt.Printf("重新分配后原切片: %v\n", slice) // 原切片不变

	// 3. 使用指针修改切片本身
	reallocateSlicePtr := func(s *[]int) {
		*s = append(*s, 6, 7, 8)
		fmt.Printf("函数内通过指针重新分配: %v\n", *s)
	}

	reallocateSlicePtr(&slice)
	fmt.Printf("指针重新分配后切片: %v\n", slice) // 切片被修改

	// 4. 映射的引用特性
	modifyMap := func(m map[string]int) {
		m["new"] = 100
		fmt.Printf("函数内修改映射: %v\n", m)
	}

	m := map[string]int{"a": 1, "b": 2}
	fmt.Printf("原始映射: %v\n", m)
	modifyMap(m)
	fmt.Printf("函数调用后映射: %v\n", m) // 映射被修改
}

// 数组和切片的区别
func arrayVsSlice() {
	fmt.Println("\n=== 数组和切片的区别 ===")

	// 数组是值类型，切片是引用类型
	// Java: 数组是引用类型 int[] arr = new int[5];
	// Go: 数组是值类型 var arr [5]int，切片是引用类型 var slice []int

	// 1. 数组的值传递
	modifyArray := func(arr [5]int) {
		arr[0] = 999
		fmt.Printf("函数内修改数组: %v\n", arr)
	}

	arr := [5]int{1, 2, 3, 4, 5}
	fmt.Printf("原始数组: %v\n", arr)
	modifyArray(arr)
	fmt.Printf("函数调用后数组: %v\n", arr) // 数组不变

	// 2. 数组指针传递
	modifyArrayPtr := func(arr *[5]int) {
		arr[0] = 888
		fmt.Printf("函数内通过指针修改数组: %v\n", *arr)
	}

	modifyArrayPtr(&arr)
	fmt.Printf("指针传递后数组: %v\n", arr) // 数组被修改

	// 3. 切片的引用传递
	modifySlice := func(slice []int) {
		slice[0] = 777
		fmt.Printf("函数内修改切片: %v\n", slice)
	}

	slice := []int{1, 2, 3, 4, 5}
	fmt.Printf("原始切片: %v\n", slice)
	modifySlice(slice)
	fmt.Printf("函数调用后切片: %v\n", slice) // 切片被修改

	// 4. 数组转切片
	arraySlice := arr[:] // 从数组创建切片
	fmt.Printf("从数组创建的切片: %v\n", arraySlice)
	arraySlice[1] = 666
	fmt.Printf("修改切片后的数组: %v\n", arr) // 数组也被修改
}

// 内存对齐和unsafe包
func memoryAlignment() {
	fmt.Println("\n=== 内存对齐和unsafe包 ===")

	// Go的内存对齐类似C语言
	// Java: JVM自动处理内存对齐，开发者无需关心
	// Go: 可以使用unsafe包查看内存布局

	type Example struct {
		a bool  // 1字节
		b int64 // 8字节
		c bool  // 1字节
	}

	type OptimizedExample struct {
		b int64 // 8字节
		a bool  // 1字节
		c bool  // 1字节
	}

	fmt.Printf("Example结构体大小: %d字节\n", unsafe.Sizeof(Example{}))
	fmt.Printf("OptimizedExample结构体大小: %d字节\n", unsafe.Sizeof(OptimizedExample{}))

	// 查看字段偏移量
	e := Example{}
	fmt.Printf("Example字段偏移:\n")
	fmt.Printf("  a: %d\n", unsafe.Offsetof(e.a))
	fmt.Printf("  b: %d\n", unsafe.Offsetof(e.b))
	fmt.Printf("  c: %d\n", unsafe.Offsetof(e.c))

	oe := OptimizedExample{}
	fmt.Printf("OptimizedExample字段偏移:\n")
	fmt.Printf("  b: %d\n", unsafe.Offsetof(oe.b))
	fmt.Printf("  a: %d\n", unsafe.Offsetof(oe.a))
	fmt.Printf("  c: %d\n", unsafe.Offsetof(oe.c))

	// 基本类型大小
	fmt.Printf("\n基本类型大小:\n")
	fmt.Printf("bool: %d字节\n", unsafe.Sizeof(bool(true)))
	fmt.Printf("int8: %d字节\n", unsafe.Sizeof(int8(0)))
	fmt.Printf("int16: %d字节\n", unsafe.Sizeof(int16(0)))
	fmt.Printf("int32: %d字节\n", unsafe.Sizeof(int32(0)))
	fmt.Printf("int64: %d字节\n", unsafe.Sizeof(int64(0)))
	fmt.Printf("int: %d字节\n", unsafe.Sizeof(int(0)))
	fmt.Printf("uintptr: %d字节\n", unsafe.Sizeof(uintptr(0)))
	fmt.Printf("string: %d字节\n", unsafe.Sizeof(string("")))
	fmt.Printf("[]int: %d字节\n", unsafe.Sizeof([]int{}))
	fmt.Printf("map[string]int: %d字节\n", unsafe.Sizeof(map[string]int{}))
}

// 垃圾回收相关
func garbageCollection() {
	fmt.Println("\n=== 垃圾回收 ===")

	// Go有自动垃圾回收
	// Java: 也有自动垃圾回收，使用分代回收算法
	// Go: 使用三色标记清除算法，低延迟

	// 1. 创建大量对象测试GC
	createObjects := func() {
		for i := 0; i < 1000; i++ {
			_ = make([]int, 1000) // 创建大量切片
		}
	}

	fmt.Println("创建大量对象前...")
	createObjects()
	fmt.Println("创建大量对象后（Go会自动回收不再使用的内存）")

	// 2. 手动触发GC（通常不需要）
	// runtime.GC()  // 手动触发垃圾回收

	// 3. 内存泄漏示例（需要避免）
	leakyFunction := func() []int {
		// 这种情况可能导致内存泄漏
		slice := make([]int, 1000000)
		return slice[:1] // 返回小切片，但底层数组仍在内存中
	}

	smallSlice := leakyFunction()
	fmt.Printf("小切片长度: %d, 容量: %d\n", len(smallSlice), cap(smallSlice))

	// 4. 避免内存泄漏的正确做法
	properFunction := func() []int {
		slice := make([]int, 1000000)
		result := make([]int, 1) // 创建新的小切片
		copy(result, slice[:1])  // 复制数据
		return result
	}

	properSlice := properFunction()
	fmt.Printf("正确的小切片长度: %d, 容量: %d\n", len(properSlice), cap(properSlice))
}

// 实际应用：链表实现
func linkedListExample() {
	fmt.Println("\n=== 链表实现示例 ===")

	// 使用已在包级别定义的类型
	list := &LinkedList{}

	// 添加元素
	list.Add(1)
	list.Add(2)
	list.Add(3)
	list.Add(4)
	list.Print()

	// 查找元素
	if node := list.Find(3); node != nil {
		fmt.Printf("找到元素: %d\n", node.Value)
	}

	// 删除元素
	if list.Remove(2) {
		fmt.Println("删除元素2成功")
		list.Print()
	}

	if list.Remove(10) {
		fmt.Println("删除元素10成功")
	} else {
		fmt.Println("元素10不存在")
	}
}

// 链表节点结构
type ListNode struct {
	Value int
	Next  *ListNode
}

// 链表结构
type LinkedList struct {
	Head *ListNode
	Size int
}

// 添加元素
func (ll *LinkedList) Add(value int) {
	newNode := &ListNode{Value: value}
	if ll.Head == nil {
		ll.Head = newNode
	} else {
		current := ll.Head
		for current.Next != nil {
			current = current.Next
		}
		current.Next = newNode
	}
	ll.Size++
}

// 查找元素
func (ll *LinkedList) Find(value int) *ListNode {
	current := ll.Head
	for current != nil {
		if current.Value == value {
			return current
		}
		current = current.Next
	}
	return nil
}

// 删除元素
func (ll *LinkedList) Remove(value int) bool {
	if ll.Head == nil {
		return false
	}

	if ll.Head.Value == value {
		ll.Head = ll.Head.Next
		ll.Size--
		return true
	}

	current := ll.Head
	for current.Next != nil {
		if current.Next.Value == value {
			current.Next = current.Next.Next
			ll.Size--
			return true
		}
		current = current.Next
	}
	return false
}

// 打印链表
func (ll *LinkedList) Print() {
	current := ll.Head
	fmt.Print("链表: ")
	for current != nil {
		fmt.Printf("%d ", current.Value)
		current = current.Next
	}
	fmt.Printf("(大小: %d)\n", ll.Size)
}

func main() {
	fmt.Println("=== Go语言指针和内存管理详解 ===")
	fmt.Println("本文件演示Go语言的指针概念和内存管理")

	pointerBasics()
	newFunction()
	makeFunction()
	pointerParameters()
	pointerWithSliceMap()
	arrayVsSlice()
	memoryAlignment()
	garbageCollection()
	linkedListExample()

	fmt.Println("\n=== 指针和内存管理总结 ===")
	fmt.Println("1. 指针：Go有显式指针，&取地址，*解引用")
	fmt.Println("2. new：分配内存并返回指针，初始化为零值")
	fmt.Println("3. make：创建slice、map、channel")
	fmt.Println("4. 值类型：int、数组等，传参时拷贝")
	fmt.Println("5. 引用类型：slice、map、channel等，传递引用")
	fmt.Println("6. 垃圾回收：自动内存管理，三色标记算法")
	fmt.Println("7. 内存对齐：影响结构体大小，可用unsafe包查看")
	fmt.Println("8. 避免内存泄漏：注意切片的底层数组引用")
}

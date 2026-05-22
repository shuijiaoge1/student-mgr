package main

import (
	"fmt"
)

type Student struct {
	Name  string
	Score float64
}

var students []Student

func main() {
	for {
		fmt.Println("\n===== 学生管理系统 =====")
		fmt.Println("1. 添加学生")
		fmt.Println("2. 查看所有")
		fmt.Println("3. 查找学生")
		fmt.Println("4. 修改分数")
		fmt.Println("5. 删除学生")
		fmt.Println("6. 退出")
		fmt.Print("请选择: ")

		var choice int
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			add()
		case 2:
			list()
		case 3:
			find()
		case 4:
			update()
		case 5:
			del()
		case 6:
			fmt.Println("再见！")
			return
		default:
			fmt.Println("无效选项")
		}
	}
}

func add() {
	var name string
	var score float64
	fmt.Print("姓名: ")
	fmt.Scanln(&name)
	fmt.Print("分数: ")
	fmt.Scanln(&score)

	students = append(students, Student{Name: name, Score: score})
	fmt.Println("添加成功！")
}

func list() {
	if len(students) == 0 {
		fmt.Println("暂无学生")
		return
	}
	for i, s := range students {
		fmt.Printf("%d. %s — %.1f 分\n", i+1, s.Name, s.Score)
	}
}

func find() {
	fmt.Print("输入姓名: ")
	var name string
	fmt.Scanln(&name)

	for _, s := range students {
		if s.Name == name {
			fmt.Printf("找到: %s — %.1f 分\n", s.Name, s.Score)
			return
		}
	}
	fmt.Println("未找到")
}

func update() {
	fmt.Print("输入姓名: ")
	var name string
	fmt.Scanln(&name)

	for i, s := range students {
		if s.Name == name {
			fmt.Print("新分数: ")
			fmt.Scanln(&students[i].Score)
			fmt.Println("修改成功！")
			return
		}
	}
	fmt.Println("未找到")
}

func del() {
	fmt.Print("输入姓名: ")
	var name string
	fmt.Scanln(&name)

	for i, s := range students {
		if s.Name == name {
			students = append(students[:i], students[i+1:]...)
			fmt.Println("删除成功！")
			return
		}
	}
	fmt.Println("未找到")
}

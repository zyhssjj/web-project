package main
import ("fmt")
//Len:计算字符串长度
//s:输入字符串
//count:返回字符串长度
func Len(s string) int {
	count := 0
	for range s {
		count++
	}
	return count
}





func main(){
	// 打印小明信息
	var name string = "小明"
	var age int = 18
	var gender string = "男" 
	fmt.Printf("姓名：%s，年龄：%d，性别：%s\n", name, age, gender)
	fmt.Println(Len("hello,world"))


}

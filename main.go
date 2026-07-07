package main

import (
	"embed"
	"fmt"
	"strings"
)

//go:embed *
var f embed.FS

func main() {
	a1 := "asdlkjaksldjknnxm,nm,xvc";
	str := "lkj";
	flag := strings.Contains(a1,str);
	fmt.Println(flag)
	// arr := []int{1, 2, 3}
	// for _, value := range arr {
	// 	fmt.Println(value)
	// }
	// str, err := f.ReadFile("hello.txt")
	// if err != nil {
	// 	fmt.Println("ERR:", err)
	// 	return
	// }
	// // d := 1129.6
	// // fmt.Printf("%f\n", (d * 100))
	// // fmt.Println(d * 100)
	// // str := "C:Go\"bin"
	// // arr := strings.Split(str, ":")
	// // fmt.Println(arr)

	// // arrs := []int{1, 2, 3}
	// // for _, value := range arrs {
	// // 	fmt.Println(value)
	// // }
	// //str := "您好阿斯 顿金克拉 手机打开了 xcjvhjkhjk123jhjkahjk"
	// // count := len(str)
	// // for i := 0; i < count; i++ {
	// // 	fmt.Printf("%v(%c)", str[i], str[i])
	// // }

	// // for _, r := range str {
	// // 	fmt.Printf("%v(%c)", r, r)
	// // }
	// var aj strings.Builder
	// var jz strings.Builder
	// var hz strings.Builder
	// var sz strings.Builder
	// for _, a := range string(str) {
	// 	if a >= 'a' && a <= 'j' {
	// 		aj.WriteRune(a)
	// 	} else if a >= 'k' && a <= 'z' {
	// 		jz.WriteRune(a)
	// 	} else if a >= '0' && a <= '9' {
	// 		sz.WriteRune(a)
	// 	} else {
	// 		hz.WriteRune(a)
	// 	}
	// }

	// fmt.Printf("aj = %v,jz = %v,sz = %v,hz = %v", aj.String(), jz.String(), sz.String(), hz.String())

}

package main

import (
	"fmt"
	"reflect"
)

func main() {
	// 整形
	// 十六进制
	var a uint8 = 0xF
	var b uint8 = 0xf

	fmt.Println(a == b)

	// 八进制
	var c uint8 = 017
	var d uint8 = 0o17
	var e uint8 = 0o17
	fmt.Println(b == c)
	fmt.Println(c == d)
	fmt.Println(d == e)

	// 二进制
	var f uint8 = 0b1111
	var g uint8 = 0b1111
	fmt.Println(f == g)

	// 十进制
	var h uint8 = 15
	fmt.Println(h)

	var i int = 33
	fmt.Println(reflect.TypeOf(i))

	// 浮点数
	var float1 float32 = 10
	float2 := 10.0
	// 下面的比较，因为float32和float64类型不匹配，在编译过程中就会提示无效运算，除非强制转换比较
	//fmt.Println(float1 == float2)
	fmt.Println(float1 == (float32(float2)))

	// 复数
	// c1是complex64  c2和c3都是complex128
	var c1 complex64
	c1 = 1.10 + 0.1i
	// c2与c3是等价的
	c2 := 1.10 + 0.1i
	c3 := complex(1.10, 0.1)
	fmt.Println(c1, c2, c3)
	fmt.Println(c2 == c3)

	x := real(c2)
	y := imag(c2)
	fmt.Println("x:", x)
	fmt.Println("y:", y)

	// byte类型
	var s string = "Hello, World!"
	var bytes []byte = []byte(s)
	fmt.Println("convert \"Hello, World!\" to []bytes: ", bytes)

	var ss string = string(bytes)
	fmt.Println(ss)
	fmt.Println(ss == s)

	// rune类型
	var r1 rune = 'a'
	var r2 rune = '世'
	fmt.Println("r1:", r1)
	fmt.Println("r2:", r2)
	fmt.Println('你')
	fmt.Println('好')
	fmt.Println('世')
	fmt.Println('界')

	var abc string = "abc,你好，世界！"
	fmt.Println("abc:", abc)
	var abcRunes []rune = []rune(abc)
	fmt.Println("abcRunes:")
	fmt.Println(abcRunes)
	var abcv = string(abcRunes)
	fmt.Println("abcv:")
	fmt.Println(abcv)

	// 字符串类型：
	var str string = "Hello\nworld!\n"
	fmt.Println("str:")
	fmt.Println(str)
	var str2 string = `Hello
world!
`
	fmt.Println("str2:")
	fmt.Println(str2)
	fmt.Println(str == str2)
}

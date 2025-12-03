# 基本数据类型

## 1. 数字
### 1.1 整型
整型：int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, uintptr。   
以`u`开头的整型被称为无符号整数类型，即都是非负数。后面的数字代表这个值在内存中占有多少二进制位。   
比如`uint8`将占有8位，其最大值是255（2^8 - 1）。   
比如`int8`,同样占有8位，但是最高位时符号位，所以最大值是127（2^7 - 1），最小值是-128（-2^7）。   
以uint8举例，为整型赋值时，可以直接使用十六进制、八进制、二进制以及十进制声明。
```go
// 十六进制
var a uint8 = 0xF
var b uint8 = 0xf

// 八进制
var c uint8 = 017
var d uint8 = 0o17
var e uint8 = 0O17

// 二进制
var f uint8 = 0b1111
var g uint8 = 0B1111

// 十进制
var h uint8 = 15
```

`int`、`uint`以及`uintptr`类型比较特殊，它们的值尺寸依赖于具体的编辑器实现。   
在64位的架构上，它们是64位的。   
而在32位的架构上，它们是32位的。

> - 在go中使用整型，尽量避免直接声明不带位数精度的类型

### 1.2 浮点数
浮点数： float32, float64.  
`float32`是单精度浮点数，精确到小数点后7位。  
`float64`是双精度浮点数，可以精确到小数点后15位。程序自动推导的浮点类型默认为`float64`

```go
var float1 float32 = 10
float2 := 10.0
```

> 注意：
> - float32和float64不能直接做比较，需要一方强制转换
> - 实际开发中，更推荐使用float64类型。因为官方标准库`math`包中，所有有关数字运算的函数的入参都是float64类型


### 1.3 复数
complex64, complex128   
整型与浮点数日常中常见的数字都是实数，复数是实数的延伸。   
可以通过两个部分构成，一个实部，一个虚部，常见的声明形式如下：

```go
var z complex64 = a + bi
```  
a和b均为实数，i位虚数单位。  
当b=0时，z就是常见的实数。   
当a=0且b≠0时，z为纯虚数。
示例：
```go
var c1 complex64
c1 = 1.10 + 0.1i
// c2与c3是等价的
c2 := 1.10 + 0.1i
c3 := complex(1.10, 0.1) 
```

复数类型程序自动推导的类型是complex128。   
go提供了内置的real函数和imag函数，分别获取复数的实部和虚部
```go
x := real(c2)
y := imag(c2)
```

### 1.4 byte类型
`byte`是`uint8`的内置别名，可以把`byte`和`uint8`视为同一种类型。  
在Go中，字符串可以直接被转换为`[]byte`（byte切片）。

```go
var s string = "Hello, World!"
var bytes []byte = []byte(s)
fmt.Println("convert \"Hello, World!\" to []bytes: ", bytes)
```   
同时， []byte也可以直接转换为string

```go
var bytes2 []byte = []byte{72, 101, 108, 111, 44}
var ss string = string(bytes2)
fmt.Println(ss)
```

### 1.5 rune类型
`rune`是`int32`的内置别名，可以把`rune`和`int32`视为同一种类型。但rune是特殊的整数类型。  
在Go中，一个rune值表示一个Unicode码点。一般情况下，一个Unicode码点可以看做一个Unicode字符。  
有些比较特殊的Unicode字符由多个Unicode码点组成。  
一个rune类型的值由一个个被单引号包住的字符组成，比如：  
```go
var r1 rune = 'a'
var r2 rune = '世'
```   

字符串可以直接转换成[]rune(rune切片)。例如：   
```go
var abc string = "abc,你好，世界！"
var abcRunes []rune = []rune(s)
```


## 2. 字符串
在Go中，字符串时UTF-8编码的，并且所有的Go源码都必须是UTF-8编码。  
字符串的字面量有两种形式。  
一种是解释型字面表示（interpreted string literal, 双引号风格），例如：  
```go
var str string = "Hello\nworld!\n"
```  
另一种是直白字面量表示（raw string literal, 反引号风格），例如：  
```go
var str2 string = `Hello
world!
`
```  
上面举例的两种字符串是等价的  
```go
fmt.Println(str == str2)
```  
> 注意
> - string的length函数，取的是对应byte切片的长度

## 3. 布尔类型


## 4. 零值
Go中每种类型都有一个零值，一个类型的零值可以看成此类型的默认值，当一个类型的变量么有被初始化时，其值就是默认值。  
数字类型的零值都是0。  
字符串类型的零值都是空字符串。  
布尔类型的零值都是false。  


package main

import (
	"encoding/json"

	"fmt"
	"math/rand"
	"sync"
	"unsafe"

	compose "github.com/yecyec313/go-start/composition"

	jalali "github.com/jalaali/go-jalaali"
)

// const apiUrl = "https://api.github.com/users/"

type OrderStatus int
type Order struct {
	Id     int
	Price  int
	status OrderStatus
}

const (
	Created        OrderStatus = 0
	Processing     OrderStatus = 1
	WaitForPayment OrderStatus = 2
	PaymentDone    OrderStatus = 3
	Issue          OrderStatus = 4
	Refund         OrderStatus = 5
)

type CreditCard struct {
	CardNumber string
	ExpireDate string
	Cvv2       string
	BankName   string
}

type Number interface {
	int | float64
}

func main() {
	iSonyImpel()
	year, month, day, error := jalali.ToGregorian(1404, 100, 1)
	if error == nil {
		fmt.Printf("%d/%d/%d", year, month, day)
	} else {
		fmt.Printf("%s\n", error)
	}
	compose.Employees()
	person := initPerson()
	aliyar, ok := person["12121435451"]
	if ok {
		fmt.Println(aliyar, "kossss", ok)
	} else {
		fmt.Println("kirrrrrr", ok)
	}
	value2 := twoSumMap([]int{2, 6, 23, 5, 6, 7, 2}, 9)
	fmt.Println(value2)
	usageAnonymousFunc()
	price, finalPrice, tax := CalculateRoomPrice("standard", 3, 3)
	fmt.Println(price, finalPrice, tax)
	value := twoSum([]int{5, 5, 66, 6, 7, 8, 9, 10}, 10)
	fmt.Println(value)
	array2D := [3][2]int{
		{1, 2},
		{3, 100},
		{209, 23},
	}
	fmt.Println(array2D[2][0])
	cards := [4]CreditCard{
		{CardNumber: "201221212", ExpireDate: "01/01", Cvv2: "122", BankName: "aliyar"},
		{CardNumber: "201221212", ExpireDate: "01/02", Cvv2: "122", BankName: "aliyar"},
		{CardNumber: "201221212", ExpireDate: "01/09", Cvv2: "122", BankName: "aliyar"},
		{CardNumber: "201221212", ExpireDate: "01/09", Cvv2: "122", BankName: "aliyar"},
	}
	sentess := [4]string{
		"asss looo poiu lkki",
		"aas sdd eee",
		"ddsfdf rfgrtg tyhghhgyhjhjhj ghghhgj hhh hjkk ggh kk",
		"aliu lp koss pool kuuuy",
	}

	for i := 0; i < 10; i++ {
		defer fmt.Println(i)
	}
	//راه استاندارد بدون قفل کردن ترید اصلی
	var wg sync.WaitGroup

	for i, name := range sentess {
		wg.Add(1)
		go func(index int, name string) {
			defer wg.Done()
			fmt.Println(index, name)
		}(i, name)
	}
	wg.Wait()
	//کار روی ترید های غیر اصلی تمام شد

	CopyFile("destination.txt", "E:\\mohammad ali image\\text\\New Text Document.txt")

	fmt.Println(mostWordFoundd(sentess))

	for _, item := range cards {
		var remainAmount = getBankAccountRemainAmount(item.CardNumber, item.ExpireDate)
		fmt.Println("card:", item.CardNumber, "remain amount is:", remainAmount)
	}

	order1 := Order{Id: 1, Price: 100, status: Created}
	order2 := Order{Id: 2, Price: 200, status: PaymentDone}
	order3 := Order{Id: 3, Price: 300, status: Issue}
	order1Json, _ := json.Marshal(order1)
	order2Json, _ := json.Marshal(order2)
	order3Json, _ := json.Marshal(order3)
	fmt.Println(string(order1Json))
	fmt.Println(string(order2Json))
	fmt.Println(string(order3Json))
	i, j := 100, 200
	var ip *int = &i
	var jp *int = &j

	changeValue(&i)
	b := [...]int{1, 2, 3, 4}
	a := &b
	fmt.Println(a, ip, jp)
	p := map[string]int{"ali": 3, "aliyar": 5}
	b[0] = p["ali"]
	fmt.Printf("%v\n,%v\n", p, b)
	myRune := []rune(string(order2Json))

	fmt.Printf("size: %d\n", unsafe.Sizeof(myRune))
	for i := 0; i < len(myRune); i++ {
		fmt.Printf("myStr[%d]: %c :%T\n", i, myRune[i], myRune[i])
	}
	var (
		i1 = 3
		i2 = 2
		i3 = 1
	)
	// var i0 float64
	fmt.Println(i1, i2, i3)
	// fmt.Scanln(&i0)
	// switch {
	// case i0 > 0:
	// 	fmt.fmt.Println("kos")
	// case i0 == 0:
	// 	changeValue(&i0)
	// case i0 < 0:
	// 	fmt.fmt.Println("kosyyyyyyyyyy")
	// default:
	// 	fmt.fmt.Println("unknown")
	// }
}
func getBankAccountRemainAmount(cardNumber string, expirDate string) int {
	min := 100000
	max := 3000000
	if expirDate < "01/03" {
		return 0
	}
	return (rand.Intn(max-min) + min)
}
func changeValue[T Number](num *T) {
	*num = *num + 2
	fmt.Printf("%v", *num)
}

func derefOr[T any](p *T, def T) T {
	if p == nil {
		return def
	}
	return *p
}

var isSpace = [256]bool{
	' ':  true,
	'\t': true,
	'\n': true,
	'\r': true,
	'\v': true,
	'\f': true,
}

func twoSum(array []int, target int) []int {
	for i, j := range array {
		complete := target - j
		for j := i + 1; j < len(array); j++ {
			if i != j && array[j] == complete {
				return []int{array[i], array[j]}
			}
		}
	}
	return []int{0, 0}
}

// func twoSum(array []int, target int) []int {
// 	seen := make(map[int]int, len(array))
// 	for i, v := range array {
// 		if j, ok := seen[target-v]; ok {
// 			return []int{array[j], v}
// 		}
// 		seen[v] = i
// 	}
// 	return []int{0, 0}
// }

func mostWordFoundd(sente [4]string) int {
	max := 0
	for _, item := range sente {
		if len(item) < 2*max+1 {
			continue
		}

		count := 0
		inWord := false
		for i := 0; i < len(item); i++ {
			c := item[i]
			if isSpace[c] {
				inWord = false
			} else if !inWord {
				count++
				inWord = true
			}
		}

		if count > max {
			max = count
		}
	}
	return max
}

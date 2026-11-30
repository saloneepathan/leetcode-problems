package main

import "fmt"

type Cashier struct {
	n        int
	discount int
	count    int
	prices   map[int]int
}

func Constructor(n int, discount int, products []int, prices []int) Cashier {
	priceMap := make(map[int]int)

	for i := 0; i < len(products); i++ {
		priceMap[products[i]] = prices[i]
	}

	return Cashier{
		n:        n,
		discount: discount,
		count:    0,
		prices:   priceMap,
	}
}

func (this *Cashier) GetBill(product []int, amount []int) float64 {
	this.count++

	var bill float64

	for i := 0; i < len(product); i++ {
		bill += float64(this.prices[product[i]] * amount[i])
	}

	// Every nth customer gets the discount.
	if this.count%this.n == 0 {
		bill *= float64(100-this.discount) / 100.0
	}

	return bill
}

func main() {
	cashier := Constructor(
		3,
		50,
		[]int{1, 2, 3, 4, 5, 6, 7},
		[]int{100, 200, 300, 400, 300, 200, 100},
	)

	fmt.Println(cashier.GetBill([]int{1, 2}, []int{1, 2}))                      // 500
	fmt.Println(cashier.GetBill([]int{3, 7}, []int{10, 10}))                  // 4000
	fmt.Println(cashier.GetBill([]int{1, 2, 3, 4, 5, 6, 7}, []int{1, 1, 1, 1, 1, 1, 1})) // 800
	fmt.Println(cashier.GetBill([]int{4}, []int{10}))                         // 4000
	fmt.Println(cashier.GetBill([]int{7, 3}, []int{10, 10}))                  // 4000
	fmt.Println(cashier.GetBill([]int{7, 5, 3, 1, 6, 4, 2}, []int{10, 10, 10, 9, 9, 9, 7})) // 7350
	fmt.Println(cashier.GetBill([]int{2, 3, 5}, []int{5, 3, 2}))             // 2500
}
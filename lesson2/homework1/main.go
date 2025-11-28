package main

import (
	"errors"
	"fmt"
)

type Product struct {
	Name  string
	price float64
	stock int
}

func (p Product) TotalValue() float64 {
	total := p.price * float64(p.stock)
	fmt.Printf("总价值%f\n", total)
	fmt.Println()
	return total
}
func (p *Product) info() string {

	return fmt.Sprintf("商品：%s,价格：%f,库存：%d", p.Name, p.price, p.stock)
}

// 进货
func (p *Product) Restock(amount int) error {
	if amount <= 0 {
		return errors.New("错误！进货量不为负数或者0")
	}

	p.stock += amount
	fmt.Printf("成功！%s当前库存%d\n", p.Name, p.stock)
	return nil
}

// 售卖
func (p *Product) Sell(amount int) error {
	if amount <= 0 {
		return errors.New("售出数量不能为负数或者零")
	}
	if amount > p.stock {
		return fmt.Errorf("库存不足，当前%s库存仅%d", p.Name, p.stock)
	}
	p.stock -= amount
	fmt.Printf("售出成功！%s当前库存：%d\n", p.Name, p.stock)
	return nil
}
func main() {

	p := Product{Name: "iphone17", price: 5999.00, stock: 1}
	if p.stock <= 0 {
		fmt.Printf("失败, 库存不足")
	} else {

		fmt.Printf("商品名称：%s\n", p.Name)
		fmt.Printf("价格：%f\n", p.price)
		fmt.Printf("货物量：%d\n", p.stock)
		result := p.TotalValue()
		fmt.Println(result)
	}

	err := p.Restock(5)
	if err != nil {
		fmt.Println("进货失败", err)
	}
	err = p.Sell(5)
	if err != nil {
		fmt.Println("售货失败", err)
	}
	fmt.Println()
}
  

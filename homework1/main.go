package main

import (
	"fmt"
)

type Product struct {
	Name  string
	Price float64
	Stock int //库存数量
}

// TotalPrice 计算总价值
func (p Product) TotalValue() float64 {
	return p.Price * float64(p.Stock)
}

// IsInStock 有货否
func (p Product) IsInStock() bool {
	return p.Stock > 0
}

// Info 返回格式化信息
func (p Product) Info() string {
	return fmt.Sprintf("商品: %s,单价: %.1f元,库存: %d件", p.Name, p.Price, p.Stock)
}

// Restock 进货
func (p *Product) Restock(amount int) {
	p.Stock += amount
}

// Sell 售卖商品/看购物成功否
func (p *Product) Sell(amount int) (success bool, message string) {
	if p.Stock < amount {
		return false, "库存不足"
	}
	p.Stock -= amount
	return true, fmt.Sprintf("成功售出 %d 件商品", amount)
}

func main() {
	product := Product{
		Name:  "笔记本电脑",
		Price: 5999.0,
		Stock: 10,
	}
	//测完你的测你的，测完你的测你的
	//关于要写完了才发现要卖书
	fmt.Println(product.Info())
	fmt.Printf("库存总价值: %.2f元\n", product.TotalValue())
	fmt.Printf("是否有货: %t\n", product.IsInStock())

	fmt.Println("\n--- 测试售卖 ---")
	success, message := product.Sell(3)
	fmt.Printf("售卖结果: %t,消息: %s\n", success, message)
	fmt.Println("售卖后:", product.Info())

	fmt.Println("\n--- 测试库存不足 ---")
	success, message = product.Sell(15)
	fmt.Printf("售卖结果: %t,消息: %s\n", success, message)

	fmt.Println("\n--- 测试进度 ---")
	product.Restock(20)
	fmt.Println("进货后:", product.Info())

	fmt.Println("\n--- 再见测试售卖 ---")
	success, message = product.Sell(5)
	fmt.Printf("售卖结果: %t,消息: %s\n", success, message)
	fmt.Println("最终状态:", product.Info())
	fmt.Printf("最终库存总价值: %.2f元\n", product.TotalValue())
	//git还在探索中，下次一定
}

package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	syncRunRestaurant()
	asyncRunRestaurant()
}

func syncRunRestaurant() {
	fmt.Println("syncRunRestaurant started  ", time.Now().Format("15:04:05"))
	fetchUser()
	fetchOrders()
	fetchProducts()
	fmt.Println("syncRunRestaurant ended  ", time.Now().Format("15:04:05"))
}

func asyncRunRestaurant() {
	wg := &sync.WaitGroup{}
	wg.Add(3)
	fmt.Println("asyncRunRestaurant started  ", time.Now().Format("15:04:05"))
	go fetchUserAsync(wg)
	go fetchOrdersAsync(wg)
	go fetchProductsAsync(wg)
	wg.Wait()
	fmt.Println("asyncRunRestaurant ended  ", time.Now().Format("15:04:05"))
}

func fetchUser() {
	time.Sleep(1 * time.Second)
}

func fetchOrders() {
	time.Sleep(1 * time.Second)
}

func fetchProducts() {
	time.Sleep(1 * time.Second)
}

// the defer keyword `defers` the function to run after the surrounding function completes
// this means that wg.Done() is called AFTER fetchUserAsync() has been called and ensures that wg.Done() is always called.
func fetchUserAsync(wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(1 * time.Second)
}

func fetchOrdersAsync(wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(1 * time.Second)
}

func fetchProductsAsync(wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(1 * time.Second)
}

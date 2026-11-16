package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

/* Goroutines, defer, WG */
//
//	func checkEpisodes(title string, delay int, wg *sync.WaitGroup) {
//		defer wg.Done()
//		time.Sleep(time.Duration(delay) * time.Millisecond)
//		fmt.Printf("%s episode ready to load\n", title)
//	}
//
//	func work(id int, wg *sync.WaitGroup) {
//		defer wg.Done()
//		time.Sleep(10 * time.Millisecond)
//		fmt.Println("done", id)
//	}
//
//	func processOrder(id int) {
//		time.Sleep(100 * time.Millisecond)
//		fmt.Printf("order %d done:\n", id)
//	}
//
//	func main() {
//		/* 1-2
//		var wg sync.WaitGroup
//		start := time.Now()
//		episodes := []string{"Ep 1", "Ep 2", "Ep 3", "Ep 4", "Ep 5"}
//		delays := []int{50, 100, 150, 200, 400}
//		for i := range episodes {
//			wg.Add(1)
//			go checkEpisodes(episodes[i], delays[i], &wg)
//		}
//		wg.Wait()
//		elapsed := time.Since(start)
//		fmt.Println("all episodes ready", elapsed)
//		*/
//
//		/* 3
//		orders := []string{"Order 1", "Order 2", "Order 3", "Order 4", "Order 5", "Order 6", "Order 7", "Order 8", "Order 9"}
//		for i := range orders {
//			//wg.Add(1)
//			//go func() {
//			//	defer wg.Done()
//			//	fmt.Println("processing order", order)
//			//}()
//			go func() {
//				defer wg.Done()
//				processOrder(i)
//			}()
//		}
//		//wg.Wait()
//		//elapsed := time.Since(start)
//		//fmt.Println("all orders ready", elapsed)
//		*/
//
//		/* 4
//		episodes := []string{"Ep 1", "Ep 2", "Ep 3", "Ep 4", "Ep 5"}
//		var wg sync.WaitGroup
//		for _, ep := range episodes {
//			wg.Add(1)
//			go func() {
//				defer wg.Done()
//				fmt.Println("working", ep)
//			}()
//
//		}
//		wg.Wait()
//		*/
//
//		/* 5
//		result := make([]string, 5)
//		var wg sync.WaitGroup
//		for i := range result {
//			wg.Add(1)
//			go func() {
//				defer wg.Done()
//				fmt.Println("worker start", i)
//				result[i] = fmt.Sprintf("Worker %d", i)
//			}()
//		}
//		wg.Wait()
//		fmt.Println("done", result)
//		*/
//
//		/* 6 (code review)
//		for i := 0; i < 3; i++ {
//			wg.Add(1)
//			go func() {
//				work(i, &wg)
//			}()
//		}
//		wg.Wait()
//		fmt.Println("finished")
//		*/
//
//		/* 7
//		deferLine()
//		for i := 0; i < 3; i++ {
//			defer fmt.Println(i)
//		}
//		*/
//
//		/* 8
//		x := 10
//		defer fmt.Println(x)
//		defer func() {
//			fmt.Println(x)
//		}()
//		x = 20
//		fmt.Println(x)
//		*/
//
//		/* 9
//		var wg sync.WaitGroup
//		url := "http://www.google.com"
//		wg.Add(1)
//		checkPage(url, &wg)
//		wg.Wait()
//		*/
//
//		/* 10
//		var wg sync.WaitGroup
//		for i := 1; i < 5; i++ {
//			wg.Add(1)
//			go safeWorker(i, &wg)
//		}
//		wg.Wait()
//		fmt.Println("all goroutines done, panic recovered")
//		*/
//
//		/* 11
//		urls := []string{"https://www.google.com", "https://www.google.co.uk", "https://www.google.co.ru", "https://www.google.co.uk",
//			"https://www.google.com", "https://www.google.co.ru", "https://www.google.co.uk", "https://www.google.co.uk"}
//		var wg sync.WaitGroup
//		for _, url := range urls {
//			wg.Add(1)
//			go checkPage(url, &wg)
//		}
//		wg.Wait()
//		fmt.Println("All urls checked")
//		 */
//	}
//
//	func deferLine() {
//		defer fmt.Println("first defer")
//		defer fmt.Println("second defer")
//		defer fmt.Println("third defer")
//		fmt.Println("Hello World!")
//	}
//
//	func trackTime(name string) func() {
//		start := time.Now()
//		return func() {
//			fmt.Printf("%s took %s\n", name, time.Since(start))
//		}
//	}
//
//	func checkPage(url string, wg *sync.WaitGroup) {
//		var hasAt = strings.Contains(url, "ru")
//
//		defer wg.Done()
//		defer trackTime("checkPage")()
//		time.Sleep(time.Duration(rand.IntN(50)) * time.Millisecond)
//		defer func() {
//			if r := recover(); r != nil {
//				fmt.Println("Recovered in checkPage", r)
//			}
//		}()
//		if hasAt {
//			panic("bad url")
//		}
//		fmt.Println("checked", url)
//
// }
//
//	func safeWorker(id int, wg *sync.WaitGroup) {
//		defer wg.Done()
//		defer func() {
//			if r := recover(); r != nil {
//				fmt.Printf("Recovered in %d\n", id)
//			}
//		}()
//		if id%2 == 0 {
//			panic("bad id")
//		}
//	}
/*func main() {
	var wg sync.WaitGroup
	results := make([]int, 6)
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = factorial(i + 1)
		}()
	}
	wg.Wait()
	fmt.Println("all results:", results)
}
func factorial(n int) int {
	result := 1
	for k := 2; k <= n; k++ {
		result *= k
	}
	return result
}
*/
/* Channels, mutex, context */
//	func main() {
//		ch := make(chan int)
//		go func() {
//			defer close(ch)
//			for i := 1; i <= 5; i++ {
//				ch <- i
//			}
//		}()
//		for v := range ch {
//			fmt.Println("value:", v)
//		}
//	}
//func main() {
//	ch := make(chan int)
//	slice := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
//	mid := len(slice) / 2
//	go sum(slice[mid:], ch)
//	go sum(slice[:mid], ch)
//	a := <-ch
//	b := <-ch
//	fmt.Println(a + b)
//
//	go func() {
//		defer close(ch)
//		sum(slice, ch)
//	}()
//	for v := range ch {
//		fmt.Println(v)
//	}
//}
//func sum(n []int, ch chan<- int) {
//	var total int
//	for _, v := range n {
//		total += v
//	}
//	ch <- total
//}
//func main() {
//	ch := make(chan int, 3)
//	ch <- 1
//	ch <- 2
//	ch <- 3
//	close(ch)
//	for n := range ch {
//		fmt.Println(n)
//	}
//}
/*func main() {
//	var counter Counter
//	var balance Account
//	cache := &RwMutex{Cache: make(map[string]int)}
//	var wg sync.WaitGroup
//
//	for i := 1; i <= 100; i++ {
//		wg.Add(1)
//		go func() {
//			defer wg.Done()
//			counter.Inc()
//		}()
//	}
//	wg.Wait()
//	fmt.Println(counter.value)
//
//	for i := 1; i <= 10; i++ {
//		wg.Add(1)
//		go func() {
//			defer wg.Done()
//			balance.Deposit(100)
//		}()
//	}
//	wg.Wait()
//	fmt.Printf("Balance for deposit: %v\n", balance.balance)
//	for i := 1; i <= 5; i++ {
//		wg.Add(1)
//		go func() {
//			defer wg.Done()
//			balance.Withdraw(50)
//		}()
//	}
//	wg.Wait()
//	fmt.Printf("Balance for withdraw: %v\n", balance.balance)
//	for i := 1; i <= 3; i++ {
//		wg.Add(1)
//		go func(k string, v int) {
//			defer wg.Done()
//			cache.Set(k, v)
//		}("key", 5)
//	}
//	wg.Wait()
//	fmt.Printf("Set the key: %v\n", cache)
//	if k, ok := cache.Get("key"); ok {
//		fmt.Printf("Found key: %v\n", k)
//	}
//}
//
//type Counter struct {
//	mu    sync.Mutex
//	value int
//}
//
//func (c *Counter) Inc() {
//	c.mu.Lock()
//	c.value++
//	c.mu.Unlock()
//}
//
//type Account struct {
//	mu      sync.Mutex
//	balance int
//}
//
//func (a *Account) Deposit(amount int) {
//	a.mu.Lock()
//	a.balance += amount
//	a.mu.Unlock()
//}
//func (a *Account) Withdraw(amount int) bool {
//	a.mu.Lock()
//	defer a.mu.Unlock()
//
//	if a.balance < amount {
//		return false
//	}
//	a.balance -= amount
//	return true
//}
//
//type RwMutex struct {
//	rwMutex sync.RWMutex
//	Cache   map[string]int
//}
//
//func (m *RwMutex) Set(key string, value int) bool {
//	m.rwMutex.Lock()
//	m.Cache[key] = value
//	m.rwMutex.Unlock()
//	return true
//}
//func (m *RwMutex) Get(key string) (int, bool) {
//	m.rwMutex.RLock()
//	defer m.rwMutex.RUnlock()
//	v, ok := m.Cache[key]
//	return v, ok
//}
*/
//func main() {
//ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
//defer cancel()
//slowTask(ctx)
//fmt.Println("ctx.Err(): ", ctx.Err())
//
//if errors.Is(ctx.Err(), context.DeadlineExceeded) {
//	fmt.Println("timeout")
//}
//var wg sync.WaitGroup
//ctx, cancel := context.WithCancel(context.Background())
//defer cancel()
//wg.Add(1)
//go printTick(ctx, &wg)
//time.Sleep(450 * time.Millisecond)
//cancel()
//wg.Wait()
//run(100 * time.Millisecond)
//run(500 * time.Millisecond)
//}
//func run(timeout time.Duration) {
//	ch := make(chan int, 1)
//	ctx, cancel := context.WithTimeout(context.Background(), timeout)
//	defer cancel()
//
//	go func() {
//		time.Sleep(300 * time.Millisecond)
//		ch <- 42
//	}()
//	select {
//	case v := <-ch:
//		fmt.Println(timeout, v)
//	case <-ctx.Done():
//		fmt.Println(timeout, ctx.Err())
//	}
//}
//func printTick(ctx context.Context, wg *sync.WaitGroup) {
//	defer wg.Done()
//
//	ticker := time.NewTicker(100 * time.Millisecond)
//	defer ticker.Stop()
//
//	count := 0
//	for {
//		select {
//		case <-ticker.C:
//			count++
//			fmt.Println("tick", count)
//		case <-ctx.Done():
//			fmt.Println("ticker done", ctx.Err(), count)
//			return
//		}
//	}
//
//}
//func slowTask(ctx context.Context) error {
//	select {
//	case <-ctx.Done():
//		return ctx.Err()
//	case <-time.After(500 * time.Millisecond):
//		fmt.Println("slow task")
//	}
//	return nil
//}

func main() {
	//var wg sync.WaitGroup
	//start := time.Now()
	//for i := 1; i <= 5; i++ {
	//	wg.Add(1)
	//	go func() {
	//		time.Sleep(100 * time.Millisecond)
	//		defer wg.Done()
	//		defer fmt.Printf("goroutine %d ended\n", i)
	//		fmt.Printf("goroutine %d started\n", i)
	//	}()
	//}
	//wg.Wait()
	//fmt.Printf("time elapsed: %s\n", time.Since(start))

	//var wg sync.WaitGroup
	//results := make([]int, 6)
	//for i := 1; i < 6; i++ {
	//	wg.Add(1)
	//	go func() {
	//		time.Sleep(100 * time.Millisecond)
	//		defer wg.Done()
	//		results[i] = factorial(i + 1)
	//	}()
	//}
	//wg.Wait()
	//fmt.Println(results)
	//demo()
	//	var counter LikesCounter
	//	var wg sync.WaitGroup
	//	for i := 1; i <= 50; i++ {
	//		wg.Add(1)
	//		go func() {
	//			time.Sleep(100 * time.Millisecond)
	//			defer wg.Done()
	//			counter.Inc()
	//			counter.Value()
	//		}()
	//	}
	//	wg.Wait()
	//	fmt.Println(counter.value)

	//wallet := &Wallet{balance: 400}
	//var wg sync.WaitGroup
	//for i := 1; i <= 5; i++ {
	//	wg.Add(1)
	//	go func() {
	//		time.Sleep(100 * time.Millisecond)
	//		defer wg.Done()
	//		wallet.Add(100)
	//	}()
	//}
	//wg.Wait()
	//fmt.Println("balance is", wallet.balance)
	//
	//spent := make([]bool, 4)
	//for i := range spent {
	//	wg.Add(1)
	//	go func() {
	//		time.Sleep(100 * time.Millisecond)
	//		defer wg.Done()
	//		wallet.Spend(100)
	//		spent[i] = true
	//	}()
	//}
	//wg.Wait()
	//fmt.Println("balance is", wallet.balance)
	//cache := &Cache{data: make(map[string]int)}
	//var wg sync.WaitGroup
	//
	//for i := 1; i <= 2; i++ {
	//	wg.Add(1)
	//	go func(k string, v int) {
	//		time.Sleep(1 * time.Second)
	//		defer wg.Done()
	//		cache.Set(k, v)
	//	}("ye", 40)
	//}
	//wg.Wait()
	//fmt.Printf("Key for Set: %v\n", cache.data)
	//
	//for i := 1; i <= 5; i++ {
	//	wg.Add(1)
	//	go func(k string) (v int) {
	//		time.Sleep(2 * time.Second)
	//		defer wg.Done()
	//		cache.Get(k)
	//		return v
	//	}("key")
	//}
	//wg.Wait()
	//fmt.Printf("Key for Get: %v\n", cache.data)
	//fmt.Printf("Len: %v\n", cache.Len())
	//ch := make(chan string)
	//titles := []string{"Film 1", "Film 2", "Film 3", "Film 4", "Film 5"}
	//go func() {
	//	defer close(ch)
	//	for _, title := range titles {
	//		ch <- title
	//	}
	//}()
	//for title := range ch {
	//	fmt.Printf("%s\n", title)
	//}
	//slice := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	//chEven := make(chan int)
	//chOdd := make(chan int)
	//go func() {
	//	defer close(chEven)
	//	for _, sl := range slice {
	//		if sl%2 == 0 {
	//			chEven <- sl
	//		}
	//	}
	//}()
	//
	//go func() {
	//	defer close(chOdd)
	//	for _, sl := range slice {
	//		if sl%2 != 0 {
	//
	//			chOdd <- sl
	//		}
	//	}
	//}()
	//
	//for even := range chEven {
	//	fmt.Println(even)
	//}
	//for odd := range chOdd {
	//	fmt.Println(odd)
	//}

	//sum
	//	go func() {
	//		defer close(chEven)
	//		chEven <- sum(slice, true)
	//	}()
	//
	//	go func() {
	//		defer close(chOdd)
	//		chOdd <- sum(slice, false)
	//	}()
	//	even := <-chEven
	//	odd := <-chOdd
	//	fmt.Println(even, odd)
	//	fmt.Println(even + odd)
	//
	//	bufCh := make(chan string, 2)
	//	bufCh <- "hello"
	//	fmt.Printf("Length: %d -- Cap: %d\n", len(bufCh), cap(bufCh))
	//	bufCh <- "world"
	//	fmt.Printf("Length: %d -- Cap: %d\n", len(bufCh), cap(bufCh))
	//	//bufCh <- "hello" // fatal error
	//}
	//func sum(nums []int, even bool) int {
	//	total := 0
	//	for _, n := range nums {
	//		if (n%2 == 0) == even {
	//			total += n
	//		}
	//	}
	//	return total
	//delay := 300
	//ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	//defer cancel()
	//if errors.Is(ctx.Err(), context.DeadlineExceeded) {
	//	fmt.Println("context timeout")
	//	return
	//}
	//fmt.Println(fetchPoster(ctx, delay))
	//var wg sync.WaitGroup
	//ctx, cancel := context.WithCancel(context.Background())
	//defer cancel()
	//wg.Add(1)
	//go showTicker(ctx, &wg)
	//
	//time.Sleep(700 * time.Millisecond)
	//cancel()
	//wg.Wait()
	//fmt.Println("done")
	var wg sync.WaitGroup
	ch := make(chan int, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	wg.Add(1)

	go func() {
		time.Sleep(400 * time.Millisecond)
		defer wg.Done()
		select {
		case ch <- 1:
			fmt.Println("send 1")
		case ch <- 2:
			fmt.Println("send 2")
		case <-ctx.Done():
			fmt.Println(ctx.Err())
		}
	}()
	cancel()
	wg.Wait()
	fmt.Println("all done")

	run(100 * time.Millisecond)
	run(400 * time.Millisecond)

}
func run(timeout time.Duration) {
	ch := make(chan int, 1)
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	go func() {
		time.Sleep(300 * time.Millisecond)
		ch <- 42
	}()
	select {
	case v := <-ch:
		fmt.Println(timeout, v)
	case <-ctx.Done():
		fmt.Println(timeout, ctx.Err())
	}
}
func fetchPoster(ctx context.Context, delay int) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Duration(delay) * time.Millisecond):
		return nil
	}
}
func showTicker(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	n := 0
	for {
		select {
		case <-ticker.C:
			n++
			fmt.Printf("n=%d\n", n)
		case <-ctx.Done():
			fmt.Println("stopped", ctx.Err())
			return
		}
	}
}

//type Cache struct {
//	rw   sync.RWMutex
//	data map[string]int
//}
//
//func (c *Cache) Set(k string, v int) {
//	c.rw.Lock()
//	c.data[k] = v
//	c.rw.Unlock()
//}
//func (c *Cache) Get(k string) (v int) {
//	c.rw.RLock()
//	v = c.data[k]
//	c.rw.RUnlock()
//	return v
//}
//func (c *Cache) Len() int {
//	c.rw.RLock()
//	v := len(c.data)
//	c.rw.RUnlock()
//	return v
//}

//type Wallet struct {
//	balance int
//	mu      sync.Mutex
//}
//
//func (w *Wallet) Add(n int) {
//	w.mu.Lock()
//	w.balance += n
//	w.mu.Unlock()
//}
//func (w *Wallet) Spend(n int) bool {
//	w.mu.Lock()
//	defer w.mu.Unlock()
//	if w.balance < n {
//		return false
//	}
//	w.balance -= n
//	return true
//}

//func demo() {
//	defer fmt.Println("1")
//	defer fmt.Println("2")
//	n := 5
//	defer fmt.Println("n =", n)
//	n = 7
//	fmt.Println("конец, n =", n)
//}

//	type LikesCounter struct {
//		mu    sync.Mutex
//		value int
//	}
//
//	func (l *LikesCounter) Inc() {
//		l.mu.Lock()
//		l.value++
//		l.mu.Unlock()
//	}
//
//	func (l *LikesCounter) Value() int {
//		l.mu.Lock()
//		return l.value
//	}

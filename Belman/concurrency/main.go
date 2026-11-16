// Конспект: горутины, каналы, sync.WaitGroup, sync.Mutex
//
// Запуск:            go run main.go
// Проверка гонок:    go run -race main.go
//
// ТЕОРИЯ В КОРОТКОМ ВИДЕ
//
// 1. Горутина — лёгкий «поток», которым управляет рантайм Go.
//    Запускается ключевым словом go: go f(). Весь код после go продолжает
//    выполняться сразу, не дожидаясь горутины.
//    ВАЖНО: когда main() завершается, ВСЕ горутины убиваются.
//
// 2. sync.WaitGroup — счётчик «сколько горутин ещё работает».
//    wg.Add(n)  — увеличить счётчик (вызывать ДО запуска горутины)
//    wg.Done()  — уменьшить на 1 (обычно через defer внутри горутины)
//    wg.Wait()  — заблокироваться, пока счётчик не станет 0
//    WaitGroup нельзя копировать: в функции передаём *sync.WaitGroup.
//
// 3. Канал (chan) — труба для передачи данных между горутинами.
//    ch := make(chan T)      — небуферизованный: отправитель ждёт получателя
//    ch := make(chan T, N)   — буферизованный: отправка блокируется, только если буфер полон
//    ch <- v   отправить       v := <-ch   получить
//    close(ch) — закрывает канал (делает только отправитель!)
//    for v := range ch — читает, пока канал не закрыт
//    Чтение из закрытого канала не блокируется: вернёт нулевое значение
//    (v, ok := <-ch, где ok == false, если канал закрыт и пуст).
//    chan<- T — только отправка, <-chan T — только чтение (для сигнатур функций).
//
// 4. select — как switch, но для каналов: выполняется тот case, который готов.
//    Часто используется с time.After для таймаутов.
//
// 5. sync.Mutex — защита общих данных от одновременной записи.
//    mu.Lock() / mu.Unlock() — в «критической секции» одновременно только одна горутина.
//    Без мьютекса при одновременной записи возникает data race (гонка данных).
//    sync.RWMutex — много читателей ИЛИ один писатель (RLock/RUnlock для чтения).
//
// 6. defer — откладывает вызов функции до момента выхода из ТЕКУЩЕЙ функции
//    (через return, конец функции или панику). Главное применение в конкурентном коде —
//    гарантированно «прибраться» за собой:
//      defer wg.Done()      — счётчик уменьшится, даже если горутина вышла раньше времени
//      defer mu.Unlock()    — мьютекс разблокируется при любом return и при панике
//      defer close(ch)      — канал закроется, когда горутина-производитель закончит
//    Правила defer:
//      а) несколько defer выполняются в обратном порядке (LIFO, как стопка тарелок);
//      б) АРГУМЕНТЫ defer вычисляются в момент строки defer, а не при выходе;
//      в) defer срабатывает при выходе из ФУНКЦИИ, а не из блока или цикла
//         (defer в цикле накапливаются до конца функции);
//      г) recover() работает только внутри defer и «ловит» панику ТОЙ ЖЕ горутины.
//         Паника в горутине без recover роняет всю программу.
//    Пишем defer сразу после Lock() / Add(1) / открытия ресурса, чтобы не забыть.
//
// 7. context.Context — способ сообщить горутинам «хватит, отменяем» или «время вышло».
//    Создание:
//      context.Background()                  — корневой пустой контекст (в main, тестах)
//      ctx, cancel := context.WithCancel(parent)           — отмена вручную: cancel()
//      ctx, cancel := context.WithTimeout(parent, 2*time.Second) — отмена по таймауту
//      ctx, cancel := context.WithDeadline(parent, t)      — отмена к моменту t
//      context.WithValue(parent, key, val)   — передать значение (requestID и т.п.)
//    Использование внутри горутины:
//      <-ctx.Done()   — канал, который закрывается при отмене (ждём его в select)
//      ctx.Err()      — причина: context.Canceled или context.DeadlineExceeded
//    Правила:
//      а) ВСЕГДА вызываем cancel() — обычно сразу пишем defer cancel(), иначе утечка ресурсов;
//      б) ctx — первый параметр функции, называется ctx: func Do(ctx context.Context, ...);
//      в) ctx не храним в структурах, а передаём вниз по цепочке вызовов;
//      г) отмена родителя отменяет всех потомков;
//      д) отмена кооперативная: горутина сама должна проверять ctx.Done(), иначе не остановится;
//      е) WithValue — только для данных запроса (requestID), не для параметров функций;
//         ключ делаем собственного типа, а не string.
//
// 8. Что выбрать:
//    «Передай данные» -> канал.   «Защити общую переменную» -> мьютекс.
//    «Останови / ограничь по времени» -> context.

package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func main() {
	fmt.Println("=== 1. Горутина ===")
	example1Goroutine()

	fmt.Println("\n=== 2. WaitGroup ===")
	example2WaitGroup()

	fmt.Println("\n=== 3. Каналы ===")
	example3Channels()

	fmt.Println("\n=== 4. select и таймаут ===")
	example4Select()

	fmt.Println("\n=== 5. Worker pool (каналы + WaitGroup) ===")
	example5WorkerPool()

	fmt.Println("\n=== 6. Mutex ===")
	example6Mutex()

	fmt.Println("\n=== 7. RWMutex ===")
	example7RWMutex()

	fmt.Println("\n=== 8. defer ===")
	example8Defer()

	fmt.Println("\n=== 9. context ===")
	example9Context()
}

// ---------------------------------------------------------------------------
// 1. Горутина
// ---------------------------------------------------------------------------

func example1Goroutine() {
	// Запускаем горутину. Без паузы main мог бы завершиться раньше неё.
	go fmt.Println("  Привет из горутины!")

	// Sleep здесь — только для демонстрации. В реальном коде ждём через WaitGroup или канал.
	time.Sleep(2 * time.Millisecond)

	fmt.Println("  Привет из main!") // Гарантии порядка запуска горутин нет
}

// ---------------------------------------------------------------------------
// 2. WaitGroup
// ---------------------------------------------------------------------------

func example2WaitGroup() {
	var wg sync.WaitGroup

	movies := []string{"Интерстеллар", "Дюна", "Начало"}

	for _, movie := range movies {
		wg.Add(1) // увеличиваем счётчик ПЕРЕД запуском горутины

		go func(title string) {
			defer wg.Done() // уменьшит счётчик при завершении

			duration := time.Duration(rand.Intn(100)) * time.Millisecond
			time.Sleep(duration)

			fmt.Printf("  Загружен постер: %s (%v)\n", title, duration)
		}(movie) // передаём movie параметром, чтобы у каждой горутины была своя копия
	}

	wg.Wait() // ждём, пока все горутины не закончат

	fmt.Println("  Все постеры загружены!")
}

// ---------------------------------------------------------------------------
// 3. Каналы
// ---------------------------------------------------------------------------

func example3Channels() {
	// --- 3.1 Небуферизованный канал ---
	ch := make(chan string)

	go func() {
		ch <- "постер готов" // блокируется, пока кто-то не прочитает
	}()

	msg := <-ch // блокируется, пока кто-то не отправит
	fmt.Println("  Получено:", msg)

	// --- 3.2 Буферизованный канал ---
	buf := make(chan int, 3)
	buf <- 1
	buf <- 2 // не блокируются: в буфере есть место
	fmt.Printf("  В буфере: %d из %d\n", len(buf), cap(buf))
	fmt.Println("  Прочитали:", <-buf, <-buf)

	// --- 3.3 close + range: производитель и потребитель ---
	for title := range producer([]string{"Матрица", "Омен", "Субстанция"}) {
		fmt.Println("  Обработка фильма:", title)
	}

	// --- 3.4 Проверка закрытия канала ---
	done := make(chan int, 1)
	done <- 42
	close(done)

	v, ok := <-done
	fmt.Println("  Значение:", v, "ok:", ok) // 42 true
	v, ok = <-done
	fmt.Println("  Значение:", v, "ok:", ok) // 0 false (канал закрыт и пуст)
}

// producer возвращает канал ТОЛЬКО ДЛЯ ЧТЕНИЯ (<-chan string).
// Закрывает канал тот, кто в него пишет.
func producer(items []string) <-chan string {
	out := make(chan string)

	go func() {
		defer close(out) // обязательно закрываем, иначе range в main будет ждать вечно
		for _, item := range items {
			out <- item
		}
	}()

	return out
}

// ---------------------------------------------------------------------------
// 4. select и таймаут
// ---------------------------------------------------------------------------

func example4Select() {
	// Буфер 1 — чтобы горутина не «зависла» навсегда, если мы уже ушли по таймауту
	// (иначе получится утечка горутины).
	result := make(chan string, 1)

	go func() {
		time.Sleep(200 * time.Millisecond) // «долгая» операция
		result <- "ответ получен"
	}()

	select {
	case r := <-result:
		fmt.Println("  ", r)
	case <-time.After(100 * time.Millisecond):
		fmt.Println("  Таймаут: ответ не пришёл за 100 мс")
	}
}

// ---------------------------------------------------------------------------
// 5. Worker pool: несколько воркеров читают задачи из одного канала
// ---------------------------------------------------------------------------

func example5WorkerPool() {
	jobs := make(chan string, 5)
	results := make(chan string, 5)

	var wg sync.WaitGroup

	// Запускаем 3 воркера
	for id := 1; id <= 3; id++ {
		wg.Add(1)
		go worker(id, jobs, results, &wg)
	}

	// Отправляем задачи и закрываем канал задач — воркеры выйдут из range
	for _, t := range []string{"эпизод 1", "эпизод 2", "эпизод 3", "эпизод 4", "эпизод 5"} {
		jobs <- t
	}
	close(jobs)

	// Закрываем results, когда все воркеры закончат (в отдельной горутине,
	// чтобы main мог параллельно читать results)
	go func() {
		wg.Wait()
		close(results)
	}()

	for r := range results {
		fmt.Println("  ", r)
	}
}

// jobs — только чтение, results — только запись.
func worker(id int, jobs <-chan string, results chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		time.Sleep(time.Duration(rand.Intn(50)) * time.Millisecond)
		results <- fmt.Sprintf("воркер %d обработал: %s", id, job)
	}
}

// ---------------------------------------------------------------------------
// 6. Mutex
// ---------------------------------------------------------------------------

// Counter — счётчик, безопасный для использования из многих горутин.
type Counter struct {
	mu    sync.Mutex // мьютекс обычно лежит рядом с данными, которые защищает
	value int
}

func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock() // defer гарантирует разблокировку, даже если будет паника
	c.value++
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

func example6Mutex() {
	// --- Без мьютекса: ГОНКА ДАННЫХ ---
	// c++ — это три шага (прочитать, увеличить, записать), горутины перебивают друг друга,
	// и часть увеличений теряется. Запусти с -race — Go покажет предупреждение.
	// (Оставлено закомментированным, чтобы не ловить race при обычном запуске.)
	//
	// unsafe := 0
	// for i := 0; i < 1000; i++ {
	// 	wg.Add(1)
	// 	go func() { defer wg.Done(); unsafe++ }()
	// }

	// --- С мьютексом: всегда ровно 1000 ---
	var (
		wg      sync.WaitGroup
		counter Counter
	)

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter.Inc()
		}()
	}

	wg.Wait()
	fmt.Println("  Итоговое значение счётчика:", counter.Value()) // 1000
}

// ---------------------------------------------------------------------------
// 7. RWMutex: много читателей или один писатель
// ---------------------------------------------------------------------------

// RatingCache — кэш рейтингов фильмов: читают часто, пишут редко.
type RatingCache struct {
	mu      sync.RWMutex
	ratings map[string]float64
}

func (rc *RatingCache) Set(title string, rating float64) {
	rc.mu.Lock() // полная блокировка на запись
	defer rc.mu.Unlock()
	rc.ratings[title] = rating
}

func (rc *RatingCache) Get(title string) (float64, bool) {
	rc.mu.RLock() // блокировка на чтение: несколько читателей могут работать одновременно
	defer rc.mu.RUnlock()
	r, ok := rc.ratings[title]
	return r, ok
}

func example7RWMutex() {
	cache := &RatingCache{ratings: make(map[string]float64)}

	var wg sync.WaitGroup

	// Писатели
	for i, title := range []string{"Бойцовский клуб", "Семь", "Исчезнувшая"} {
		wg.Add(1)
		go func(t string, r float64) {
			defer wg.Done()
			cache.Set(t, r)
		}(title, 8.0+float64(i)*0.3)
	}

	wg.Wait() // сначала дожидаемся записи, потом читаем

	if r, ok := cache.Get("Семь"); ok {
		fmt.Printf("  Рейтинг фильма «Семь»: %.1f\n", r)
	}
}

// ---------------------------------------------------------------------------
// 8. defer
// ---------------------------------------------------------------------------

func example8Defer() {
	// --- 8.1 Порядок LIFO ---
	deferOrder()

	// --- 8.2 Аргументы вычисляются сразу ---
	deferArgs()

	// --- 8.3 defer + Mutex при нескольких return ---
	var c Counter
	for i := 0; i < 5; i++ {
		ok := c.IncIfLess(3)
		fmt.Printf("  IncIfLess(3) #%d -> %v\n", i+1, ok)
	}

	// --- 8.4 defer + recover: паника в одной горутине не роняет программу ---
	var wg sync.WaitGroup
	for id := 1; id <= 3; id++ {
		wg.Add(1)
		go safeWorker(id, &wg)
	}
	wg.Wait()
	fmt.Println("  Все горутины завершились, программа жива")
}

// Вывод: Начало, Конец, defer 3, defer 2, defer 1
func deferOrder() {
	fmt.Println("  Начало")
	defer fmt.Println("  defer 1 (выполнится последним)")
	defer fmt.Println("  defer 2")
	defer fmt.Println("  defer 3 (выполнится первым)")
	fmt.Println("  Конец функции")
}

// Аргумент x фиксируется на строке defer, поэтому напечатается 10, а не 20.
func deferArgs() {
	x := 10
	defer fmt.Println("  x в defer:", x) // 10
	x = 20
	fmt.Println("  x в конце функции:", x) // 20
}

// IncIfLess: с defer не нужно писать Unlock перед каждым return.
// Без defer легко забыть Unlock в одной из веток и получить deadlock.
func (c *Counter) IncIfLess(limit int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.value >= limit {
		return false // Unlock сработает
	}
	c.value++
	return true // Unlock сработает и здесь
}

// safeWorker: у горутины с id == 2 происходит паника.
// Defer выполняются в обратном порядке: сначала recover, потом wg.Done().
// Поэтому wg.Done() вызовется в любом случае и Wait() не зависнет.
func safeWorker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  горутина %d: паника перехвачена: %v\n", id, r)
		}
	}()

	if id == 2 {
		panic("что-то пошло не так")
	}
	fmt.Printf("  горутина %d: отработала нормально\n", id)
}

// ---------------------------------------------------------------------------
// 9. context
// ---------------------------------------------------------------------------

func example9Context() {
	// --- 9.1 WithTimeout: операция дольше лимита ---
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel() // всегда освобождаем ресурсы контекста

	err := fetchPoster(ctx, "Интерстеллар", 300*time.Millisecond)
	if errors.Is(err, context.DeadlineExceeded) {
		fmt.Println("  Ошибка (таймаут):", err)
	}

	// --- 9.2 WithTimeout: операция успевает ---
	ctx2, cancel2 := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel2()

	if err := fetchPoster(ctx2, "Дюна", 50*time.Millisecond); err == nil {
		fmt.Println("  Загрузка прошла без ошибок")
	}

	// --- 9.3 WithCancel: останавливаем сразу нескольких воркеров ---
	ctx3, cancel3 := context.WithCancel(context.Background())

	var wg sync.WaitGroup
	for id := 1; id <= 3; id++ {
		wg.Add(1)
		go ctxWorker(ctx3, id, &wg)
	}

	time.Sleep(120 * time.Millisecond) // воркеры немного поработали
	cancel3()                          // сигнал «стоп» сразу всем
	wg.Wait()                          // ждём, пока все корректно завершатся

	// --- 9.4 WithValue: данные запроса (например, requestID) ---
	ctx4 := context.WithValue(context.Background(), requestIDKey, "req-42")
	logWithRequestID(ctx4, "заказ создан")
}

// fetchPoster принимает ctx первым параметром и уважает его отмену.
// %w оборачивает ошибку, чтобы errors.Is мог найти context.DeadlineExceeded.
func fetchPoster(ctx context.Context, title string, work time.Duration) error {
	select {
	case <-time.After(work): // «работа» закончилась
		fmt.Printf("  Постер «%s» загружен\n", title)
		return nil
	case <-ctx.Done(): // отмена или таймаут
		return fmt.Errorf("постер «%s»: %w", title, ctx.Err())
	}
}

// ctxWorker работает в цикле, пока контекст не отменят.
func ctxWorker(ctx context.Context, id int, wg *sync.WaitGroup) {
	defer wg.Done()

	ticker := time.NewTicker(40 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("  воркер %d остановлен: %v\n", id, ctx.Err())
			return
		case <-ticker.C:
			// здесь была бы полезная работа
		}
	}
}

// Ключ для WithValue делаем собственного типа, чтобы не конфликтовать с чужими ключами.
type ctxKey string

const requestIDKey ctxKey = "requestID"

func logWithRequestID(ctx context.Context, msg string) {
	id, _ := ctx.Value(requestIDKey).(string)
	fmt.Printf("  [%s] %s\n", id, msg)
}

// ---------------------------------------------------------------------------
// ЧАСТЫЕ ОШИБКИ
//
//  - Забыли wg.Wait() или time.Sleep -> main завершился раньше горутин.
//  - wg.Add(1) внутри горутины -> Wait() может проскочить раньше Add.
//  - Передали WaitGroup по значению (wg вместо &wg) -> копия, Wait() зависнет.
//  - Забыли wg.Done() -> Wait() блокируется навсегда (deadlock).
//  - Закрыли канал дважды или отправили в закрытый -> panic.
//  - Не закрыли канал при range -> горутина-читатель ждёт вечно.
//  - Запись в общую переменную без Mutex -> data race (ищем флагом -race).
//  - Копирование структуры с Mutex -> мьютекс копируется, защита ломается.
//  - Unlock() без defer и ранний return -> мьютекс остаётся заблокированным (deadlock).
//  - defer в цикле -> выполнится только при выходе из функции, а не на каждой итерации
//    (для ресурсов в цикле выносим тело в отдельную функцию).
//  - Ждать, что defer прочитает «новое» значение переменной -> аргументы вычисляются сразу.
//  - Паника в горутине без recover -> падает вся программа, а не только горутина.
//  - Не вызвали cancel() -> утечка ресурсов контекста (go vet это ловит).
//  - Горутина не проверяет ctx.Done() -> отмена не останавливает её.
//  - Хранение ctx в структуре или использование WithValue вместо обычных параметров.
//  - Сравнение ошибки через == вместо errors.Is(err, context.DeadlineExceeded).
// ---------------------------------------------------------------------------

package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

const (
	SIZE   = 100_000_000 //_000
	CHUNKS = 8
)

// Функция должна генерировать числа и записывать в созданный слайс.
// Функция принимает размер слайса и возвращает слайс с данными.
// Для генерации случайных чисел используйте функцию из пакета math/rand.
// Обязательно обработайте крайние случаи, например, если был передан размер слайса, равный 0. // generateRandomElements generates random elements.

func generateRandomElements(size int) []int {
	if size <= 0 {
		return []int{}
	}
	// rnd := rand.NewSource(time.Now().Unix())
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	data := make([]int, size)
	for i := 0; i < size; i++ {
		data[i] = rnd.Intn(size)
	}
	return data
}

// Эта функция должна находить максимальное число в слайсе, который передаётся в функцию, и возвращать его.
// Обязательно обработайте все возможные крайние случаи, чтобы ваша программа не паниковала, когда они произойдут.
// maximum returns the maximum number of elements.

func maximum(data []int) int {
	if len(data) == 0 {
		return 0
	}
	max := data[0]
	for _, v := range data[1:] {
		if v > max {
			max = v
		}
	}
	return max
}

// Эта функция также принимает слайс и возвращает максимальное значение
// Алгоритм функции:
//
//	Чтобы найти максимальное значение быстрее, можно разделить слайс на восемь частей и в каждом из них найти максимум.
//	Находить максимумы в каждом из восьми срезов вашего большого слайса нужно будет в отдельных горутинах.
//	Все 8 максимальных значений можно сохранить в другом новом слайсе, который нужно будет создать.
//	Таким образом, у вас будет слайс из восьми максимальных значений для каждого среза нашего большого слайса, среди которых вы также сможете найти максимум.
//	Для запуска горутин (их будет 8, так как мы решили разделить слайс на 8 частей), создайте переменную типа sync.WaitGroup и используйте её при запуске и ожидании горутин.
//	Для запуска горутин используйте цикл.
//
// В цикле:
//
//	Чтобы вычислить размер среза, нужно длину вашего слайса разделить на количество частей — их 8.
//	Для количества частей в прекоде будет объявлена константа CHUNKS.
//	Чтобы найти начальный индекс среза, нужно умножить переменную цикла на размер среза.
//	Чтобы найти конечный индекс среза, нужно к начальному индексу прибавить размер среза.
//	Запустите анонимную функцию асинхронно (горутина), которая принимает срез вашего слайса, находит максимум и записывает в слайс максимумов.
//
// Далее нужно найти максимум в вашем слайсе максимумов и вернуть его.
// maxChunks returns the maximum number of elements in a chunks.
func maxChunks(data []int) int {
	if len(data) == 0 {
		return 0
	}

	chunkSize := len(data) / CHUNKS
	if chunkSize == 0 {
		return maximum(data)
	}

	maxValues := make([]int, CHUNKS)
	var wg sync.WaitGroup

	for i := 0; i < CHUNKS; i++ {
		start := i * chunkSize
		end := start + chunkSize

		if i == CHUNKS-1 {
			end = len(data)
		}

		wg.Add(1)

		go func(idx int, part []int) {
			defer wg.Done()
			maxValues[idx] = maximum(part)
		}(i, data[start:end])
	}

	wg.Wait()

	return maximum(maxValues)
}

func main() {
	fmt.Printf("Генерируем %d целых чисел", SIZE)
	// ваш код здесь

	data := generateRandomElements(SIZE)

	fmt.Println("Ищем максимальное значение в один поток")
	start := time.Now()
	max := maximum(data)
	elapsed := time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d\nВремя поиска: %d ms\n", max, elapsed)

	fmt.Printf("Ищем максимальное значение в %d потоков\n", CHUNKS)
	start = time.Now()
	max = maxChunks(data)
	elapsed = time.Since(start).Microseconds()
	fmt.Printf("Максимальное значение элемента: %d \nВремя поиска: %d ms\n", max, elapsed)
}

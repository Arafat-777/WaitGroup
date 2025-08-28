package main

import (
	"fmt"
	"sync"
	"time"
)

func runTask(id int, seconds int, wg *sync.WaitGroup) {
	defer wg.Done() // сообщаем, что горутина завершится

	fmt.Printf("Таск #%d выполняется %d секунд...\n", id, seconds)
	time.Sleep(time.Duration(seconds) * time.Second)
	fmt.Printf("Таск #%d завершился\n", id)
}

func main() {
	var wg sync.WaitGroup

	// фиксированные длительности как в примере
	durations := map[int]int{
		1: 1,
		2: 5,
		3: 10,
		4: 3,
		5: 7,
	}

	wg.Add(len(durations)) // ожидаем 5 горутин

	for id, sec := range durations {
		// передаём значения как параметры, чтобы не поймать баг с замыканием
		go runTask(id, sec, &wg)
	}

	wg.Wait() // ждём окончания всех
	fmt.Println("Все таски выполнены")
}

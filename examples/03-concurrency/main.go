// ============================================================
// 03강 예제 — 동시성 (goroutine, WaitGroup, channel, select, 워커풀, mutex)
// 실행:  examples 폴더에서  ->  go run ./03-concurrency
//
// 동시성 코드는 항상 -race 로도 돌려보세요:  go run -race ./03-concurrency
// ============================================================
package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("=== 1. goroutine + WaitGroup ===")
	demoWaitGroup()

	fmt.Println("\n=== 2. channel 로 결과 받기 ===")
	demoChannel()

	fmt.Println("\n=== 3. select 로 타임아웃 ===")
	demoSelectTimeout()

	fmt.Println("\n=== 4. 워커풀 (실무 핵심 패턴) ===")
	demoWorkerPool()

	fmt.Println("\n=== 5. mutex 로 공유 카운터 보호 ===")
	demoMutex()
}

// ------------------------------------------------------------
// 1. goroutine = "go" 를 붙여 실행하는 가벼운 동시 실행 단위.
//    WaitGroup = "N개의 작업이 끝날 때까지 기다리는" 카운터.
// ------------------------------------------------------------
func demoWaitGroup() {
	var wg sync.WaitGroup // 기다림을 관리하는 도구

	for i := 1; i <= 3; i++ {
		wg.Add(1) // "기다릴 작업이 하나 늘었다" (카운터 +1)

		// go 를 붙이면 이 익명 함수가 동시에 실행됩니다.
		// ❗ i 를 인자(n)로 넘기는 이유: 그래야 각 goroutine 이 자기 값을 확실히 가집니다.
		go func(n int) {
			defer wg.Done() // 이 함수가 끝나면 카운터 -1. defer = "함수 끝날 때 실행"
			fmt.Printf("  일꾼 %d 작업 완료\n", n)
		}(i)
	}

	wg.Wait() // 카운터가 0이 될 때까지(=셋 다 끝날 때까지) 여기서 멈춰 기다림
	fmt.Println("  모든 일꾼 종료")
}

// ------------------------------------------------------------
// 2. channel = goroutine 사이에 값을 안전하게 주고받는 "파이프".
//    ch <- v : 보내기 / v := <-ch : 받기
// ------------------------------------------------------------
func demoChannel() {
	ch := make(chan int) // 정수를 주고받는 채널 생성

	// 다른 goroutine 에서 계산 결과를 채널로 보냄
	go func() {
		result := 2 + 3
		ch <- result // 채널에 결과를 넣음(보냄). 받는 쪽이 준비될 때까지 여기서 대기
	}()

	got := <-ch // 채널에서 값을 꺼냄(받음). 값이 올 때까지 여기서 대기
	fmt.Println("  받은 결과:", got)
}

// ------------------------------------------------------------
// 3. select = 여러 채널 중 "먼저 준비된 것"을 처리. 타임아웃 패턴에 자주 씀.
// ------------------------------------------------------------
func demoSelectTimeout() {
	slow := make(chan string)

	go func() {
		time.Sleep(2 * time.Second) // 2초 걸리는 느린 작업 흉내
		slow <- "느린 작업 결과"
	}()

	select {
	case res := <-slow:
		fmt.Println("  성공:", res)
	case <-time.After(1 * time.Second): // 1초 안에 안 오면 이쪽이 먼저 준비됨
		fmt.Println("  타임아웃! (1초 안에 결과가 안 옴)")
	}
	// 위 작업은 2초 걸리고 타임아웃은 1초라 → "타임아웃!" 이 출력됩니다.
}

// ------------------------------------------------------------
// 4. 워커풀 = 일감(jobs)을 여러 일꾼(worker)이 나눠 처리하는 패턴.
//    서버에서 "동시 처리 개수를 제한하며" 대량 작업을 돌릴 때 핵심입니다.
// ------------------------------------------------------------
func demoWorkerPool() {
	const numJobs = 9
	const numWorkers = 3

	jobs := make(chan int, numJobs)    // 일감이 담기는 채널 (버퍼 크기 9)
	results := make(chan int, numJobs) // 결과가 담기는 채널

	// 일꾼 3명을 띄웁니다. 각자 jobs 채널에서 일감을 꺼내 처리합니다.
	for w := 1; w <= numWorkers; w++ {
		go func(id int) {
			for j := range jobs { // jobs 채널이 닫힐 때까지 계속 꺼냄
				results <- j * 2 // 일감을 처리(2배)해서 결과 채널로
			}
		}(w)
	}

	// 일감 9개를 넣고
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs) // "더 넣을 일감 없다"는 신호. 닫는 건 보내는 쪽의 책임!

	// 결과 9개를 거둬들임
	sum := 0
	for a := 1; a <= numJobs; a++ {
		sum += <-results
	}
	fmt.Printf("  일꾼 %d명이 일감 %d개 처리, 결과 합계=%d\n", numWorkers, numJobs, sum)
}

// ------------------------------------------------------------
// 5. mutex = 여러 goroutine 이 "같은 변수"를 동시에 건드릴 때 충돌을 막는 자물쇠.
//    단순 공유 상태(카운터 등)에는 채널보다 mutex 가 더 단순하고 빠릅니다.
// ------------------------------------------------------------
func demoMutex() {
	var (
		mu      sync.Mutex // 자물쇠
		counter int        // 여러 goroutine 이 함께 증가시킬 공유 변수
		wg      sync.WaitGroup
	)

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()   // 자물쇠 잠금 — 이 순간 한 goroutine 만 통과
			counter++   // 안전하게 증가
			mu.Unlock() // 자물쇠 풀기
		}()
	}
	wg.Wait()
	fmt.Println("  최종 카운터(기대값 1000):", counter)
	// 만약 mu.Lock/Unlock 을 지우고 -race 로 돌리면 데이터 레이스 경고가 뜨고,
	// 값도 1000 이 안 될 수 있습니다. 직접 실험해보세요.
}

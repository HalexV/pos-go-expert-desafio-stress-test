package blastoise

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Stats struct {
	Duration            time.Duration
	RequestsTotal       atomic.Uint32
	StatusOkTotal       atomic.Uint32
	OthersStatusesTotal map[int]*atomic.Uint32
}

func (s *Stats) Report() string {
	b := strings.Builder{}
	b.WriteString(fmt.Sprintf("Total time: %.2fs\n", s.Duration.Seconds()))
	b.WriteString(fmt.Sprintf("Requests total: %d\n", s.RequestsTotal.Load()))
	b.WriteString(fmt.Sprintf("Status 200 total: %d", s.StatusOkTotal.Load()))

	for k, v := range s.OthersStatusesTotal {
		b.WriteString(fmt.Sprintf("\nStatus %d total: %d", k, v.Load()))
	}

	return b.String()
}

var globalMutex = sync.Mutex{}

func distribute(requests, concurrency uint32) []uint32 {
	baseQuantity := requests / concurrency
	remainder := requests % concurrency

	distribution := []uint32{}

	for i := uint32(0); i < concurrency; i++ {
		distribution = append(distribution, baseQuantity)
	}

	for i := uint32(0); i < remainder; i++ {
		distribution[i] += 1
	}

	return distribution
}

func fire(target string, times uint32, stats *Stats, wg *sync.WaitGroup) {
	defer wg.Done()

	req, err := http.NewRequest("GET", target, nil)
	if err != nil {
		panic(err)
	}

	for i := uint32(0); i < times; i++ {
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			panic(err)
		}

		res.Body.Close()

		if res.StatusCode == http.StatusOK {
			stats.StatusOkTotal.Add(1)
		} else {
			globalMutex.Lock()

			counter, ok := stats.OthersStatusesTotal[res.StatusCode]
			if !ok {
				counter = &atomic.Uint32{}
				stats.OthersStatusesTotal[res.StatusCode] = counter
			}

			globalMutex.Unlock()

			counter.Add(1)

		}

		stats.RequestsTotal.Add(1)
	}

}

func HydroPump(url string, requests, concurrency uint32) (*Stats, error) {

	stats := &Stats{
		OthersStatusesTotal: make(map[int]*atomic.Uint32),
	}
	wg := &sync.WaitGroup{}

	if requests < concurrency {
		return nil, errors.New("number of requests must be greater than or equal to number of concurrency")
	}

	distribution := distribute(requests, concurrency)

	start := time.Now()

	for _, times := range distribution {
		wg.Add(1)

		go fire(url, times, stats, wg)
	}

	wg.Wait()

	stats.Duration = time.Since(start)

	return stats, nil
}

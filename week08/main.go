package main

import (
	"fmt"
	"log"
	"net/http"
	"runtime"
	"strconv"
	"strings"
)

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())
	http.Handle("/", http.FileServer(http.Dir("public/")))

	http.HandleFunc("/avg", func(w http.ResponseWriter, r *http.Request) {
		data := strings.Split(r.URL.Query().Get("dd"), ",")

		var sum float64
		bins := make([]int, 11)

		for _, v := range data {
			score, _ := strconv.Atoi(v)
			sum += float64(score)

			idx := score / 10
			if idx > 10 {
				idx = 10
			}
			bins[idx]++
		}

		avg := sum / float64(len(data))

		fmt.Fprintf(w, "平均点: %.2f\n\n--- 得点分布 ---\n", avg)

		for i := 0; i < 10; i++ {
			fmt.Fprintf(w, "%2d〜%2d点: %d\n", i*10, i*10+9, bins[i])
		}
		fmt.Fprintf(w, "100点: %d\n", bins[10])
	})

	fmt.Println("Launch server...")

	log.Fatal(http.ListenAndServe(":8080", nil))
}

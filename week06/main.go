package main

import (
	"fmt"
	"math"
	"net/http"
	"runtime"
	"strconv"
)

func main() {
    fmt.Printf("Go version: %s\n", runtime.Version())

	http.Handle("/", http.FileServer(http.Dir("public/")))
	http.HandleFunc("/bmi", bmiHandler)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func bmiHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		fmt.Fprintln(w, "errorだよ")
		return
	}

	weight, _ := strconv.ParseFloat(r.FormValue("weight"), 64)
	height, _ := strconv.ParseFloat(r.FormValue("height"), 64)

	hm := height / 100.0
	bmi := weight / (hm * hm)
	bmi = math.Round(bmi*10) / 10

	var judge string
	if bmi < 18.5 {
		judge = "低体重"
	} else if bmi < 25 {
		judge = "標準"
	} else {
		judge = "肥満"
	}

	fmt.Fprintf(w, "あなたのBMIは %.1f です（%s）", bmi, judge)
}

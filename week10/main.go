package main

import (
	"fmt"
	"html"
	"net/http"
	"os"
	"runtime"
    "strings"
)

const saveFile = "public/memo.txt" // データファイルの保存先

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/memo", memo)
	http.HandleFunc("/mwrite", mwrite)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

func memo(w http.ResponseWriter, r *http.Request) {
	// データファイルを開く
	text, err := os.ReadFile(saveFile)
	if err != nil {
		text = []byte("ここにメモを記入してください。")
	}

	escaped := html.EscapeString(string(text))
	display := strings.ReplaceAll(escaped, "\n", "<br>")

	message := ""
	if r.URL.Query().Get("saved") == "1" {
		message = "<p style='color:green;'>保存しました。 </p>"
	}

	// HTMLのフォームを返す
	s := "<html><body>" +
		"<h2>メモ一覧</h2>" +
		message +
		"<div style='border:1px solid #ccc; padding:10px; margin-bottom:20px;'>" +
		display +
		"</div>" +
		"<h3>新しいメモを書く</h3>" +
		"<form method='post' action='/mwrite'>" +
		"<textarea name='text' style='width:99%; height:100px;'></textarea><br>" +
		"<input type='submit' value='保存'>" +
		"</form>" +
		"</body></html>"

	_, _ = w.Write([]byte(s))
}

func mwrite(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()

	if len(r.Form["text"]) == 0 {
		_, _ = w.Write([]byte("フォームから投稿してください。"))
		return
	}

	text := strings.TrimSpace(r.Form["text"][0])
	if text == "" {
		_, _ = w.Write([]byte("フォームから投稿してください。"))
		return
	}

	// 追記内容
	saveText := text + "\n\n"
	// ファイルに追記保存
	f, _ := os.OpenFile(saveFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer f.Close()
	_, _ = f.WriteString(saveText)
	// 保存完了付きで戻る
	http.Redirect(w, r, "/memo?saved=1", 303)
}


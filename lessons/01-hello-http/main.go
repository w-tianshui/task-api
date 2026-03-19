package main

import (
	"fmt"
	"net/http"
)

func main() {
	// 最基础的 HTTP 服务：只有一个路由，一个处理函数。
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "hello, http")
	})

	fmt.Println("lesson 01 listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		panic(err)
	}
}

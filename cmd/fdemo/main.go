package main

import (
	"context"
	"fmt"
	"net/http"
	"time"
	"example.com/ctxhttp/internal/fetch"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	b, err := fetch.GetBody(ctx, http.DefaultClient, "http://127.0.0.1:9/")
	fmt.Println(len(b), err)
}

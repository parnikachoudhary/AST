package imports

import (
	"context"
	"fmt"
	nethttp "net/http"
)

type Logger struct{}

func (l *Logger) Println(s string) {}

func helper() {}

func run(r *nethttp.Request) {
	fmt.Println("x")
	_ = context.Background()
	_ = nethttp.StatusText(200)
	helper()
}
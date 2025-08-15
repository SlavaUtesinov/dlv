package main

import (
	"fmt"
	"io"
	"net/http"
)

type (
	A struct {
	}

	ArgsA struct {
		URL string
	}
)

func (a *A) MethodA(args *ArgsA) (string, error) {
	resp, err := http.Get(args.URL)
	if err != nil {
		return "", nil
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", nil
	}

	return string(body), nil
}

type (
	B struct {
		a *A
	}

	ArgsB struct {
		URL string
	}
)

func (b *B) MethodB(args *ArgsB) error {
	r, err := b.a.MethodA(&ArgsA{
		URL: args.URL,
	})
	if err != nil {
		return err
	}
	fmt.Println(r)

	return nil
}

func main() {
	b := &B{
		a: &A{},
	}
	if err := b.MethodB(&ArgsB{
		URL: "https://jsonplaceholder.typicode.com/posts",
	}); err != nil {
		panic(err)
	}
}

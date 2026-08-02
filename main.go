package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"regexp"

)

func main() {
	flag.Usage = func() { fmt.Fprintf(os.Stderr, "pii-mask-text — Mask emails and CPF-like numbers in text\n") }
	flag.Parse()
	var in string
	if flag.NArg() > 0 { in = strings.Join(flag.Args(), " ") } else {
		b, err := io.ReadAll(os.Stdin)
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		in = string(b)
	}
	out, err := Process(strings.TrimSpace(in))
	if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	fmt.Println(out)
}

func Process(in string) (string, error) {
	reEmail:=regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	reCPF:=regexp.MustCompile(`\b\d{3}\.?\d{3}\.?\d{3}-?\d{2}\b`)
	out:=reEmail.ReplaceAllString(in,"***@***")
	out=reCPF.ReplaceAllString(out,"***.***.***-**")
	return out,nil
}

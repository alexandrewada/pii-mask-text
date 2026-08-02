package main

import (
	"os"
	"strings"
	"testing"
)

func init() { _ = os.DevNull; _ = strings.TrimSpace }

func TestProcess(t *testing.T){ out,_:=Process("mail a@b.com cpf 123.456.789-09"); if strings.Contains(out,"a@b.com")||strings.Contains(out,"123.456"){t.Fatal(out)} }

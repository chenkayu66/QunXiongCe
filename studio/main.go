package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

//go:embed editor.html
var page []byte

type request struct {
	Operation string
	INI       bool
	File      []byte
	Changes   edits
	Example   example
}

func process(x request) (any, []byte, error) {
	if x.INI {
		list, out, e := traits(x.File, x.Changes)
		if e != nil {
			return nil, nil, e
		}
		switch x.Operation {
		case "open":
			return list, nil, nil
		case "export":
			if _, _, e = traits(out, nil); e != nil {
				return nil, nil, e
			}
			return nil, out, nil
		}
		return nil, nil, errors.New("此操作不用于个性表")
	}
	b := baseline
	var overlay []byte
	var e error
	if len(x.File) > 0 {
		b, overlay, e = unpack(x.File)
		if e != nil {
			return nil, nil, e
		}
	}
	b, e = apply(b, x.Changes)
	if e != nil {
		return nil, nil, e
	}
	switch x.Operation {
	case "open":
		list, e := items(b)
		return list, nil, e
	case "preview":
		d, e := decode(b)
		if e != nil {
			return nil, nil, e
		}
		a := x.Example
		if a.Cities < 0 || a.Rank < 1 || a.Rank > 10 || a.Current < 0 || a.Total < a.Current || a.Capacity < a.Current {
			return nil, nil, errors.New("请核对爵位、现有兵力、势力合计和容量")
		}
		return preview(d, x.Example), nil, nil
	case "export":
		out, e := pack(b, overlay)
		return nil, out, e
	}
	return nil, nil, errors.New("未知操作")
}
func handler(host string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if r.Host != host {
			http.Error(w, "host", 403)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		if r.Method != "POST" || r.URL.Path != "/edit" || r.Header.Get("Origin") != "http://"+host || r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "仅接受本机页面请求", 403)
			return
		}
		var x request
		body, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<20))
		if e != nil || json.Unmarshal(body, &x) != nil || len(x.File) > 2<<20 {
			http.Error(w, "内容无效，文件上限为 2 MiB", 400)
			return
		}
		result, download, e := process(x)
		if e != nil {
			http.Error(w, e.Error(), 400)
			return
		}
		if download != nil {
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Write(download)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}
func run() error {
	in := flag.String("in", "", "读取 .ckyai 或 .ini")
	out := flag.String("out", "", "另存为新文件，已存在时终止")
	delta := flag.String("changes", "", "参数 ID 到整数或布尔值的 JSON 文件")
	list := flag.Bool("list", false, "打印当前可用参数")
	flag.Parse()
	if *list || *out != "" || *in != "" || *delta != "" {
		var e error
		x := request{Operation: "open", INI: strings.HasSuffix(strings.ToLower(*in), ".ini")}
		if *in != "" {
			x.File, e = os.ReadFile(*in)
			if e != nil {
				return e
			}
			if len(x.File) == 0 || len(x.File) > 2<<20 {
				return errors.New("文件为空或超过 2 MiB")
			}
		}
		if *delta != "" {
			data, err := os.ReadFile(*delta)
			if err != nil {
				return err
			}
			if err = json.Unmarshal(data, &x.Changes); err != nil {
				return err
			}
		}
		if *out != "" {
			x.Operation = "export"
		} else if *delta != "" {
			return errors.New("批量修改需要指定 -out")
		}
		result, data, e := process(x)
		if e != nil {
			return e
		}
		if *out == "" {
			if *list {
				return json.NewEncoder(os.Stdout).Encode(result)
			}
			fmt.Println("校验通过")
			return nil
		}
		ext := ".ckyai"
		if x.INI {
			ext = ".ini"
		}
		if !strings.HasSuffix(strings.ToLower(*out), ext) {
			return fmt.Errorf("请另存为 %s 文件", ext)
		}
		f, e := os.OpenFile(*out, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			return e
		}
		_, e = f.Write(data)
		closeErr := f.Close()
		if e != nil {
			return e
		}
		return closeErr
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}
	host := ln.Addr().String()
	fmt.Printf("群雄策 3.17 · 请在本机浏览器打开 http://%s/\n按 Ctrl+C 退出。\n", host)
	server := &http.Server{Handler: handler(host), ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	return server.Serve(ln)
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}

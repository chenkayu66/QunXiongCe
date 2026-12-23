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

//go:embed theme.css
var theme []byte

//go:embed workbench.js
var workbench []byte

//go:embed study.json
var demonstration []byte

type request struct {
	Operation string
	INI, CSV  bool
	File      []byte
	Changes   edits
	Example   example
	WithUI    bool
	View      viewOptions
	Study     json.RawMessage
}

func process(x request) (any, []byte, error) {
	if x.WithUI && (len(x.File) > 0 || x.CSV || x.INI) {
		return nil, nil, errors.New("只可给随包默认方案添加界面设置")
	}
	if x.CSV {
		return scenarioRequest(x)
	}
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
	if x.WithUI {
		overlay = overlayDefaults
	}
	core, front := edits{}, edits{}
	for k, v := range x.Changes {
		if strings.HasPrefix(k, "overlay.") {
			front[k] = v
		} else {
			core[k] = v
		}
	}
	extra, overlay, e := displayItems(overlay, front)
	if e != nil {
		return nil, nil, e
	}
	b, e = apply(b, core)
	if e != nil {
		return nil, nil, e
	}
	switch x.Operation {
	case "open", "panel", "find":
		list, e := items(b)
		if e != nil {
			return nil, nil, e
		}
		list = append(list, extra...)
		if x.Operation == "panel" {
			return panel(list, x.View), nil, nil
		}
		if x.Operation == "find" {
			ids, e := searchPanel(list, x.View.Query)
			return ids, nil, e
		}
		return list, nil, nil
	case "study":
		d, e := decode(b)
		if e != nil {
			return nil, nil, e
		}
		result, e := decide(d, x.Study)
		return result, nil, e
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
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		if r.Host != host {
			http.Error(w, "host", 403)
			return
		}
		if r.Method == "GET" {
			var data []byte
			var mime string
			switch r.URL.Path {
			case "/":
				data = page
				mime = "text/html; charset=utf-8"
			case "/theme.css":
				data = theme
				mime = "text/css; charset=utf-8"
			case "/workbench.js":
				data = workbench
				mime = "text/javascript; charset=utf-8"
			case "/study.json":
				data = demonstration
				mime = "application/json; charset=utf-8"
			default:
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", mime)
			w.Write(data)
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
	in := flag.String("in", "", "读取 .ckyai、.ini 或原版剧本 CSV")
	out := flag.String("out", "", "另存为新文件，已存在时终止")
	delta := flag.String("changes", "", "参数 ID 到整数或布尔值的 JSON 文件")
	list := flag.Bool("list", false, "打印当前可用参数")
	plan := flag.String("plan", "", "读取离线试算 JSON，结果打印到终端")
	withUI := flag.Bool("with-ui", false, "以随包的核心参数和界面、天气参数为起点")
	flag.Parse()
	if flag.NArg() != 0 {
		return errors.New("请使用 -help 查看命令选项")
	}
	if *withUI || *plan != "" || *list || *out != "" || *in != "" || *delta != "" {
		var e error
		x := request{Operation: "open", WithUI: *withUI, INI: strings.HasSuffix(strings.ToLower(*in), ".ini"), CSV: strings.HasSuffix(strings.ToLower(*in), ".csv")}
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
		if *plan != "" {
			if *list || *out != "" || x.CSV || x.INI {
				return errors.New("试算仅接受方案，不同时导出文件或清单")
			}
			x.Study, e = os.ReadFile(*plan)
			if e != nil {
				return e
			}
			if len(x.Study) > 2<<20 {
				return errors.New("试算文件过大")
			}
			x.Operation = "study"
		} else if *out != "" {
			x.Operation = "export"
		} else if *delta != "" {
			return errors.New("批量修改需要指定 -out")
		}
		result, data, e := process(x)
		if e != nil {
			return e
		}
		if *out == "" {
			if *list || *plan != "" {
				return json.NewEncoder(os.Stdout).Encode(result)
			}
			fmt.Println("校验通过")
			return nil
		}
		ext := ".ckyai"
		if x.INI {
			ext = ".ini"
		}
		if x.CSV {
			ext = ".csv"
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

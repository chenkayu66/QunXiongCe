package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
)

type totals struct {
	windows, invalid                         int
	scans, calls, errors, failures           uint64
	elapsed, scan, projection, detail, guard float64
	max, p95                                 int64
	worst                                    int
}

func summarize(r io.Reader) (totals, error) {
	var s totals
	in := bufio.NewScanner(r)
	in.Buffer(make([]byte, 65536), 1<<20)
	for line := 1; in.Scan(); line++ {
		var a battlePerformanceReportS5
		text := strings.TrimPrefix(in.Text(), "\ufeff")
		if json.Unmarshal([]byte(text), &a) != nil || a.IntervalMS <= 0 || a.Requests == 0 || a.Scans > a.Requests || a.ScanTotalUS < 0 || a.ScanMaxUS < 0 || a.ScanP95US < 0 || a.ScanP95US > a.ScanMaxUS || a.ScanMaxUS > a.ScanTotalUS || a.ProjectionUS < 0 || a.DetailsUS < 0 || a.GuardUS < 0 {
			s.invalid++
			continue
		}
		s.windows++
		s.scans += a.Scans
		s.calls += a.ReadCalls
		s.errors += a.RequestErrors
		s.failures += a.ReadFailures
		s.elapsed += float64(a.IntervalMS)
		s.scan += float64(a.ScanTotalUS)
		s.projection += float64(a.ProjectionUS)
		s.detail += float64(a.DetailsUS)
		s.guard += float64(a.GuardUS)
		if a.ScanMaxUS > s.max {
			s.max = a.ScanMaxUS
			s.worst = line
		}
		s.p95 = max(s.p95, a.ScanP95US)
	}
	return s, in.Err()
}
func main() {
	if len(os.Args) != 2 {
		fmt.Println("请在终端指定 performance_S3072_5.jsonl 日志路径。")
		return
	}
	f, e := os.Open(os.Args[1])
	if e != nil {
		fmt.Println("无法打开日志")
		os.Exit(1)
	}
	s, e := summarize(f)
	f.Close()
	if e != nil || s.windows == 0 {
		fmt.Println("没有可用的 S5 统计窗口，请确认文件格式。")
		os.Exit(1)
	}
	fmt.Printf("有效窗口 %d，跳过 %d，覆盖 %.1f 秒。请求异常 %d，读取失败 %d。\n", s.windows, s.invalid, s.elapsed/1000, s.errors, s.failures)
	if s.scans == 0 {
		fmt.Println("没有战斗扫描样本，无法判断扫描开销。")
		return
	}
	n := float64(s.scans)
	fmt.Printf("战斗扫描 %d 次，平均 %.3f 毫秒，最慢 %.3f 毫秒（第 %d 行），最高单窗口 P95 %.3f 毫秒。\n", s.scans, s.scan/n/1000, float64(s.max)/1000, s.worst, float64(s.p95)/1000)
	fmt.Printf("每次平均投影 %.3f、详情 %.3f、校验 %.3f 毫秒，读取 %.1f 次。\n", s.projection/n/1000, s.detail/n/1000, s.guard/n/1000, float64(s.calls)/n)
	if math.Max(s.projection, math.Max(s.detail, s.guard)) > 0 {
		fmt.Println("仅统计后台战斗扫描，不能代表画面帧耗时或证明卡顿原因。")
	}
}

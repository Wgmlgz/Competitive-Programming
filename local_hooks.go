//go:build local

package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"runtime"
	"sync/atomic"
	"time"
)

const (
	Reset  = "\033[0m"
	Black  = "\033[30m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Purple = "\033[35m"
	Cyan   = "\033[36m"
	White  = "\033[37m"
	CURS   = "\033[3m"
	BGREEN = "\033[102m"
	IBLUE  = "\033[44m"
)

const (
	BRCOLOR  = Green
	MCOLOR   = White
	KEYCOLOR = Blue
)

var (
	startTime     time.Time
	peakHeapBytes atomic.Uint64
)

func init() {
	RunEnv = "local"
	Dbg = dbg
	startTime = time.Now()
	startMemSampler()
	BeforeTest = beforeTest
	AfterAll = afterAll
}

func beforeTest(i int) {
	fmt.Fprintf(os.Stderr, "%s-- %d --%s\n", Yellow, i, Reset)
}

func afterAll() {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	recordPeakHeap(mem.HeapAlloc)

	fmt.Fprintf(
		os.Stderr,
		"%sgg %.6f mem %.2f MB peak %.2f MB sys %.2f MB%s\n",
		Red,
		time.Since(startTime).Seconds(),
		bytesToMB(mem.HeapAlloc),
		bytesToMB(peakHeapBytes.Load()),
		bytesToMB(mem.Sys),
		Reset,
	)
}

func startMemSampler() {
	recordCurrentHeap()

	go func() {
		ticker := time.NewTicker(time.Millisecond)
		defer ticker.Stop()

		for range ticker.C {
			recordCurrentHeap()
		}
	}()
}

func recordCurrentHeap() {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	recordPeakHeap(mem.HeapAlloc)
}

func recordPeakHeap(heapAlloc uint64) {
	for {
		prev := peakHeapBytes.Load()
		if heapAlloc <= prev || peakHeapBytes.CompareAndSwap(prev, heapAlloc) {
			return
		}
	}
}

func bytesToMB(b uint64) float64 {
	return float64(b) / 1024 / 1024
}

func dbg(vals ...any) {
	_, file, line, ok := runtime.Caller(1)
	if !ok {
		fmt.Fprintln(os.Stderr, vals...)
		return
	}

	names := dbgArgNames(file, line)

	for i, v := range vals {
		name := "?"
		if i < len(names) {
			name = names[i]
		}
		fmt.Fprintf(os.Stderr, "%s%s%s=%s%#v%s", KEYCOLOR, name, BRCOLOR, MCOLOR, v, Reset)
		if i+1 < len(vals) {
			fmt.Fprint(os.Stderr, ", ")
		}
	}
	fmt.Fprintln(os.Stderr)
}

func dbgArgNames(filename string, callLine int) []string {
	src, err := os.ReadFile(filename)
	if err != nil {
		return nil
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil
	}

	var result []string
	found := false

	ast.Inspect(file, func(n ast.Node) bool {
		if found {
			return false
		}

		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		start := fset.Position(call.Lparen).Line
		end := fset.Position(call.Rparen).Line
		if callLine < start || callLine > end {
			return true
		}

		if !isDbgCall(call) {
			return true
		}

		result = result[:0]
		for _, arg := range call.Args {
			var b bytes.Buffer
			_ = printer.Fprint(&b, fset, arg)
			result = append(result, b.String())
		}
		found = true

		return false
	})

	return result
}

func isDbgCall(call *ast.CallExpr) bool {
	switch fn := call.Fun.(type) {
	case *ast.Ident:
		return fn.Name == "Dbg"
	case *ast.SelectorExpr:
		return fn.Sel.Name == "Dbg"
	default:
		return false
	}
}

package main

import (
	"fmt"
	"os"
	"strconv"

	"euler-col/internal/column"
	"euler-col/internal/report"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fail("缺少子命令，运行 euler-col help 查看用法")
	}

	switch args[0] {
	case "buck", "buckle":
		if len(args) < 2 {
			fail("buck 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runBuck(args[1])
	case "check":
		if len(args) < 2 {
			fail("check 需要一个算例文件参数（或 - 表示 stdin）")
		}
		runCheck(args[1])
	case "design":
		if len(args) < 3 {
			fail("design 需要算例文件参数与目标载荷（kN），如：design example/pinned-ipe.json 300")
		}
		runDesign(args[1], args[2])
	case "serve":
		runServe(args[1:])
	case "version", "-v", "--version":
		fmt.Println(report.VersionLine())
	case "help", "-h", "--help":
		fmt.Print(report.HelpText)
	default:
		fail("未知子命令 %q，运行 euler-col help 查看用法", args[0])
	}
}

func runBuck(path string) {
	c, err := loadColumn(path)
	if err != nil {
		fail("%v", err)
	}
	rep, err := report.BuildReport(c)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(rep.String())
}

func runCheck(path string) {
	c, err := loadColumn(path)
	if err != nil {
		fail("%v", err)
	}
	rules, err := report.BuildRulesReport(c)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(rules.String())
	if !rules.AllPass() {
		fail("交叉规则存在 FAIL，请检查输入算例是否异常")
	}
}

func runDesign(path, targetStr string) {
	c, err := loadColumn(path)
	if err != nil {
		fail("%v", err)
	}
	targetKN, err := strconv.ParseFloat(targetStr, 64)
	if err != nil {
		fail("目标载荷 %q 不是合法数字（期望 kN）", targetStr)
	}
	d, err := report.BuildDesignReport(c, targetKN*column.NewtonsPerKilonewton)
	if err != nil {
		fail("%v", err)
	}
	fmt.Print(d.String())
}

func loadColumn(path string) (*column.Column, error) {
	if path == "-" {
		return column.ReadFrom(os.Stdin)
	}
	return column.LoadFile(path)
}

func fail(format string, a ...any) {
	fmt.Fprint(os.Stderr, report.FormatError(fmt.Errorf(format, a...)), "\n")
	os.Exit(1)
}

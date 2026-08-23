// Command euler-col 是轴压杆 Euler 屈曲与 Perry–Robertson 核算命令行工具。
//
// 用户以 JSON 给出杆长、截面惯性矩、截面积、弹性模量、屈服强度、
// 端部约束系数 K 与 Perry 初始缺陷系数 a，工具核算：
//
//   - 欧拉临界载荷 Pcr=π²EI/(KL)²；
//   - 长细比 λ=KL/r（r=sqrt(I/A)）与极限长细比 λ0；
//   - Perry 缺陷折减后的设计承载力 Pdesign；
//   - 控制模式（yield 短柱屈服控制 / euler 无缺陷弹性屈曲 / perry 缺陷折减）。
//
// 子命令：
//
//	euler-col buck <算例.json>             核算并打印完整报表
//	euler-col check <算例.json>            交叉规则自查
//	euler-col design <算例.json> <目标kN>  反求满足目标承载力的惯性矩
//	euler-col version                     打印版本
//	euler-col help                        显示帮助
//
// 算例文件路径可写 "-" 从 stdin 读取。
//
// 所有错误写入 stderr 并以非零退出码结束；非法输入绝不静默给出数值。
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
	case "version", "-v", "--version":
		fmt.Println(report.VersionLine())
	case "help", "-h", "--help":
		fmt.Print(report.HelpText)
	default:
		fail("未知子命令 %q，运行 euler-col help 查看用法", args[0])
	}
}

// runBuck 核算算例并打印完整报表。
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

// runCheck 运行交叉规则自查并打印结果。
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

// runDesign 反求满足目标承载力的惯性矩。
// 目标载荷以 kN 为单位给出，内部换算为 N 后进入求解。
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

// loadColumn 按路径加载算例；路径为 "-" 时从 stdin 读取。
func loadColumn(path string) (*column.Column, error) {
	if path == "-" {
		return column.ReadFrom(os.Stdin)
	}
	return column.LoadFile(path)
}

// fail 把错误写入 stderr 并以退出码 1 结束。
func fail(format string, a ...any) {
	fmt.Fprint(os.Stderr, report.FormatError(fmt.Errorf(format, a...)), "\n")
	os.Exit(1)
}

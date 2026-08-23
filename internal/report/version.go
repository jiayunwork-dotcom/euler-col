package report

import (
	"fmt"
	"strings"
)

// Version 是 CLI 版本号。
const Version = "1.0.0"

// ProgramName 是程序名，用于错误信息前缀与帮助文本。
const ProgramName = "euler-col"

// HelpText 是 CLI 的完整帮助文本。
//
// 子命令清单与算例格式都集中在这里，main.go 直接打印。
// 所有错误信息用 "euler-col: ..." 前缀写往 stderr。
var HelpText = fmt.Sprintf(`%s —— 轴压杆 Euler 屈曲与 Perry–Robertson 核算

用法:
  %[1]s buck <算例.json>             核算并打印 Pcr、λ、折减承载力与控制模式
  %[1]s check <算例.json>            交叉规则自查（L×2 / K×2 / I×2 / a=0）
  %[1]s design <算例.json> <目标kN>  反求满足目标承载力的惯性矩
  %[1]s version                     打印版本
  %[1]s help                        显示本帮助

算例文件路径可写 "-" 从 stdin 读取:
  cat example/pinned-ipe.json | %[1]s buck -

输入 JSON 字段（长度 mm、惯性矩 mm^4、面积 mm^2、应力 MPa）:
%s
示例:
  %[1]s buck example/pinned-ipe.json
  %[1]s check example/pinned-ipe.json
  %[1]s design example/pinned-ipe.json 300

失败行为:
  文件不存在、JSON 非法、缺失字段、L≤0、I≤0、E≤0、K≤0、a<0、
  长细比 λ=0、设计迭代不收敛——一律向 stderr 输出错误并以非零
  退出码结束，绝不静默给出数值。
`, ProgramName, FieldTable())

// VersionLine 返回版本行文本。
func VersionLine() string {
	return fmt.Sprintf("%s %s", ProgramName, Version)
}

// ErrorPrefix 返回错误前缀，CLI 用它统一格式化 stderr 输出。
func ErrorPrefix() string {
	return ProgramName + ": "
}

// FormatError 把 error 转为带前缀的单行文本。
func FormatError(err error) string {
	if err == nil {
		return ""
	}
	msg := strings.TrimSpace(err.Error())
	if msg == "" {
		return ErrorPrefix() + "未知错误"
	}
	return ErrorPrefix() + msg
}

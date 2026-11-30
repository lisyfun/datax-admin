// Package redact 提供日志敏感信息脱敏能力。
//
// 任务参数、Shell 命令与 DataX 配置中可能包含数据库口令、Token 等凭据，
// 这些内容会被写入任务日志。写入前统一经过 Redact 处理，避免凭据落盘。
package redact

import "regexp"

type rule struct {
	re   *regexp.Regexp
	repl string
}

// 仅匹配「键 = 值 / 键: 值」以及 URL 内嵌口令等常见凭据形态，
// 避免对普通日志内容造成大范围误伤。
var rules = []rule{
	// JSON / properties 形式：password=xxx、"password": "xxx"
	{
		re:   regexp.MustCompile(`(?i)("?(?:password|passwd|pwd|secret|token|api[_-]?key|access[_-]?key|private[_-]?key|authorization)"?\s*[:=]\s*)("[^"]*"|'[^']*'|[^\s,;&"'}]+)`),
		repl: `${1}***`,
	},
	// 命令行长参数：--password=xxx / --password xxx
	{
		re:   regexp.MustCompile(`(?i)(--(?:password|passwd|token|secret|api-key|apikey)[=\s]+)("[^"]*"|'[^']*'|[^\s"']+)`),
		repl: `${1}***`,
	},
	// URL 内嵌凭据：scheme://user:<credential>@host
	{
		re:   regexp.MustCompile(`(?i)(://[^/\s:@]+:)([^@\s]+)(@)`),
		repl: `${1}***${3}`,
	},
}

// Redact 返回脱敏后的文本。
func Redact(s string) string {
	if s == "" {
		return s
	}
	for _, r := range rules {
		s = r.re.ReplaceAllString(s, r.repl)
	}
	return s
}

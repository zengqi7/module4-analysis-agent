package service

import (
	"fmt"
	"html"
	"sort"
	"strings"

	"module4-analysis-agent/internal/model"
)

func buildSummary(intent model.QueryIntent, rows []map[string]any, role string) []string {
	if len(rows) == 0 {
		return []string{"当前查询条件下没有匹配的数据。"}
	}

	switch intent.QueryType {
	case "top_departments":
		top := rows[0]
		return []string{
			fmt.Sprintf("在%s内，命中告警最多的部门是 %v。", humanizeTimeRange(intent.TimeRange.Label), top["department_name"]),
			fmt.Sprintf("该部门累计触发 %v 条事件。", top["event_count"]),
		}
	case "top_channels":
		top := rows[0]
		return []string{
			fmt.Sprintf("在%s内，最活跃的外发渠道是 %v。", humanizeTimeRange(intent.TimeRange.Label), humanizeValue(top["channel_type"])),
			fmt.Sprintf("该渠道累计触发 %v 条事件。", top["event_count"]),
		}
	case "risk_trend":
		return []string{
			fmt.Sprintf("风险趋势共返回 %d 个时间桶，覆盖范围为%s。", len(rows), humanizeTimeRange(intent.TimeRange.Label)),
			"可结合折线图观察风险活动的峰值变化。",
		}
	case "false_positive_trend":
		return []string{
			fmt.Sprintf("误报趋势共返回 %d 个时间桶，覆盖范围为%s。", len(rows), humanizeTimeRange(intent.TimeRange.Label)),
			"该结果用于观察智能体将事件判定为误报的变化情况。",
		}
	case "user_sensitive_files":
		userLabel := fallback(intent.Filters.UserName, "目标用户")
		if normalizeRole(role) != roleAdmin {
			userLabel = maskUserName(userLabel)
		}
		return []string{
			fmt.Sprintf("已返回用户 %s 在%s内的敏感文件访问明细。", userLabel, humanizeTimeRange(intent.TimeRange.Label)),
			fmt.Sprintf("结果共包含 %d 条事件。", len(rows)),
		}
	case "high_risk_events":
		return []string{
			fmt.Sprintf("结果列出了 %d 条%s内的高风险事件。", len(rows), humanizeTimeRange(intent.TimeRange.Label)),
			"表格已按时间倒序排列，便于快速排查。",
		}
	case "agent_verdict_summary":
		return []string{
			fmt.Sprintf("智能体判定聚合共返回 %d 个判定分组。", len(rows)),
			"表格同时展示事件量和平均置信度。",
		}
	case "false_positive_patterns":
		top := rows[0]
		return []string{
			fmt.Sprintf("误报库当前返回 %d 个场景模式。", len(rows)),
			fmt.Sprintf("命中最活跃的场景是 %v。", top["scenario_key"]),
		}
	case "whitelist_rules":
		return []string{
			fmt.Sprintf("白名单概览共返回 %d 条规则。", len(rows)),
			"可使用规则列表交叉检查当前放行范围与负责人。",
		}
	default:
		return []string{
			fmt.Sprintf("在%s内，查询返回了 %d 条近期告警。", humanizeTimeRange(intent.TimeRange.Label), len(rows)),
		}
	}
}

func buildCharts(intent model.QueryIntent, rows []map[string]any) []model.ChartSpec {
	switch intent.QueryType {
	case "top_departments":
		return buildCategoryCountChart(rows, "department_name", "event_count", "部门告警排行")
	case "top_channels":
		return buildCategoryCountChart(rows, "channel_type", "event_count", "外发渠道排行")
	case "risk_trend":
		return buildTimelineChart(rows, "day", "event_count", "风险趋势")
	case "false_positive_trend":
		return buildTimelineChart(rows, "day", "false_positive_count", "误报趋势")
	case "agent_verdict_summary":
		return buildCategoryCountChart(rows, "agent_verdict", "event_count", "智能体判定汇总")
	default:
		return nil
	}
}

func buildCategoryCountChart(rows []map[string]any, labelField, valueField, title string) []model.ChartSpec {
	labels := make([]string, 0, len(rows))
	values := make([]any, 0, len(rows))
	for _, row := range rows {
		labels = append(labels, fmt.Sprintf("%v", row[labelField]))
		values = append(values, row[valueField])
	}

	return []model.ChartSpec{{
		Type:  "bar",
		Title: title,
		Data: map[string]any{
			"labels": labels,
			"values": values,
		},
	}}
}

func buildTimelineChart(rows []map[string]any, labelField, valueField, title string) []model.ChartSpec {
	labels := make([]string, 0, len(rows))
	values := make([]any, 0, len(rows))
	for _, row := range rows {
		labels = append(labels, fmt.Sprintf("%v", row[labelField]))
		values = append(values, row[valueField])
	}

	return []model.ChartSpec{{
		Type:  "line",
		Title: title,
		Data: map[string]any{
			"labels": labels,
			"values": values,
		},
	}}
}

func buildReportMarkdown(intent model.QueryIntent, summary []string, rows []map[string]any) string {
	var b strings.Builder
	b.WriteString("# 模块四分析报告\n\n")
	b.WriteString(fmt.Sprintf("- 查询类型：%s\n", humanizeQueryType(intent.QueryType)))
	b.WriteString(fmt.Sprintf("- 时间范围：%s\n", humanizeTimeRange(intent.TimeRange.Label)))
	b.WriteString(fmt.Sprintf("- 返回行数：%d\n\n", len(rows)))
	b.WriteString("## 摘要\n")
	for _, line := range summary {
		b.WriteString(fmt.Sprintf("- %s\n", line))
	}
	b.WriteString("\n## 数据预览\n")
	if len(rows) == 0 {
		b.WriteString("- 无数据\n")
		return b.String()
	}
	for i, row := range rows {
		if i >= 5 {
			break
		}
		b.WriteString(fmt.Sprintf("- %v\n", localizeRow(row)))
	}
	return b.String()
}

func buildReportHTML(intent model.QueryIntent, summary []string, rows []map[string]any, charts []model.ChartSpec) string {
	var b strings.Builder
	b.WriteString("<!doctype html><html lang=\"zh-CN\"><head><meta charset=\"utf-8\">")
	b.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">")
	b.WriteString("<title>模块四分析报告</title>")
	b.WriteString("<style>")
	b.WriteString("body{font-family:'Segoe UI','PingFang SC','Microsoft YaHei',sans-serif;background:#f5f7fb;color:#1a2433;margin:0;padding:24px;}main{max-width:1100px;margin:0 auto;}h1,h2{margin:0 0 12px;}section{background:#fff;border-radius:16px;padding:20px;margin-bottom:16px;box-shadow:0 10px 30px rgba(15,23,42,.08);}ul{margin:0;padding-left:20px;}table{width:100%;border-collapse:collapse;font-size:14px;}th,td{padding:10px 12px;border-bottom:1px solid #e5e7eb;text-align:left;vertical-align:top;}th{background:#f8fafc;}code{background:#eef2ff;padding:2px 6px;border-radius:6px;} .meta{display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:10px;} .chart{padding:12px;border:1px solid #e5e7eb;border-radius:12px;margin-bottom:10px;background:#fafcff;} .bar-row{display:grid;grid-template-columns:140px 1fr auto;gap:8px;align-items:center;margin:8px 0;} .bar-track{background:#e8eef8;border-radius:999px;overflow:hidden;height:8px;} .bar{height:8px;border-radius:999px;background:linear-gradient(90deg,#0ea5e9,#6366f1);} .line-svg{width:100%;height:180px;display:block;} .line-legend{display:grid;grid-template-columns:repeat(auto-fit,minmax(120px,1fr));gap:8px;margin-top:12px;} .line-legend div{padding:8px 10px;border-radius:10px;background:#f0f6ff;font-size:12px;} ")
	b.WriteString("</style></head><body><main>")
	b.WriteString("<section><h1>模块四分析报告</h1>")
	b.WriteString("<div class=\"meta\">")
	b.WriteString(fmt.Sprintf("<div><strong>查询类型：</strong> <code>%s</code></div>", html.EscapeString(humanizeQueryType(intent.QueryType))))
	b.WriteString(fmt.Sprintf("<div><strong>时间范围：</strong> %s</div>", html.EscapeString(humanizeTimeRange(intent.TimeRange.Label))))
	b.WriteString(fmt.Sprintf("<div><strong>返回行数：</strong> %d</div>", len(rows)))
	b.WriteString("</div></section>")
	b.WriteString("<section><h2>摘要</h2><ul>")
	for _, line := range summary {
		b.WriteString(fmt.Sprintf("<li>%s</li>", html.EscapeString(line)))
	}
	b.WriteString("</ul></section>")
	if len(charts) > 0 {
		b.WriteString("<section><h2>图表</h2>")
		for _, chart := range charts {
			b.WriteString("<div class=\"chart\">")
			b.WriteString(fmt.Sprintf("<h3>%s</h3>", html.EscapeString(chart.Title)))
			labels, values, numbers := chartSeries(chart)
			if chart.Type == "line" {
				b.WriteString(renderLineChartHTML(labels, values, numbers))
			} else {
				max := 1.0
				for _, number := range numbers {
					if number > max {
						max = number
					}
				}
				for i, label := range labels {
					valueText := ""
					width := 0.0
					if i < len(values) {
						valueText = humanizeValue(values[i])
					}
					if i < len(numbers) {
						width = (numbers[i] / max) * 100
					}
					b.WriteString("<div class=\"bar-row\">")
					b.WriteString(fmt.Sprintf("<span>%s</span>", html.EscapeString(humanizeValue(label))))
					b.WriteString(fmt.Sprintf("<div class=\"bar-track\"><div class=\"bar\" style=\"width:%.2f%%\"></div></div>", width))
					b.WriteString(fmt.Sprintf("<strong>%s</strong>", html.EscapeString(valueText)))
					b.WriteString("</div>")
				}
			}
			b.WriteString("</div>")
		}
		b.WriteString("</section>")
	}
	b.WriteString("<section><h2>数据预览</h2>")
	if len(rows) == 0 {
		b.WriteString("<p>无数据</p>")
	} else {
		columns := orderedColumns(rows[0])
		b.WriteString("<table><thead><tr>")
		for _, column := range columns {
			b.WriteString(fmt.Sprintf("<th>%s</th>", html.EscapeString(humanizeColumn(column))))
		}
		b.WriteString("</tr></thead><tbody>")
		for i, row := range rows {
			if i >= 10 {
				break
			}
			b.WriteString("<tr>")
			for _, column := range columns {
				b.WriteString(fmt.Sprintf("<td>%s</td>", html.EscapeString(humanizeValue(row[column]))))
			}
			b.WriteString("</tr>")
		}
		b.WriteString("</tbody></table>")
	}
	b.WriteString("</section></main></body></html>")
	return b.String()
}

func orderedColumns(row map[string]any) []string {
	columns := make([]string, 0, len(row))
	for key := range row {
		columns = append(columns, key)
	}
	sort.Strings(columns)
	return columns
}

func fallback(value, defaultValue string) string {
	if value == "" {
		return defaultValue
	}
	return value
}

func chartSeries(chart model.ChartSpec) ([]string, []any, []float64) {
	labels, _ := chart.Data["labels"].([]string)
	if labels == nil {
		if raw, ok := chart.Data["labels"].([]any); ok {
			labels = make([]string, 0, len(raw))
			for _, item := range raw {
				labels = append(labels, fmt.Sprintf("%v", item))
			}
		}
	}

	values, _ := chart.Data["values"].([]any)
	numbers := make([]float64, 0, len(values))
	for _, value := range values {
		var current float64
		switch v := value.(type) {
		case int:
			current = float64(v)
		case int64:
			current = float64(v)
		case float64:
			current = v
		case string:
			fmt.Sscanf(v, "%f", &current)
		default:
			current = 0
		}
		numbers = append(numbers, current)
	}

	return labels, values, numbers
}

func renderLineChartHTML(labels []string, values []any, numbers []float64) string {
	if len(labels) == 0 {
		return "<p>暂无时间序列数据。</p>"
	}

	const (
		width   = 640.0
		height  = 180.0
		padding = 20.0
	)

	max := 1.0
	for _, number := range numbers {
		if number > max {
			max = number
		}
	}

	step := 0.0
	if len(labels) > 1 {
		step = (width - padding*2) / float64(len(labels)-1)
	}

	var points strings.Builder
	for index := range labels {
		x := padding + step*float64(index)
		y := height - padding
		if index < len(numbers) {
			y = height - padding - (numbers[index]/max)*(height-padding*2)
		}
		if index > 0 {
			points.WriteByte(' ')
		}
		points.WriteString(fmt.Sprintf("%.2f,%.2f", x, y))
	}

	var b strings.Builder
	b.WriteString(fmt.Sprintf("<svg class=\"line-svg\" viewBox=\"0 0 %.0f %.0f\" role=\"img\">", width, height))
	b.WriteString(fmt.Sprintf("<line x1=\"%.0f\" y1=\"%.0f\" x2=\"%.0f\" y2=\"%.0f\" stroke=\"rgba(15,23,42,.18)\" stroke-width=\"1\"></line>", padding, height-padding, width-padding, height-padding))
	b.WriteString(fmt.Sprintf("<polyline points=\"%s\" fill=\"none\" stroke=\"#0ea5e9\" stroke-width=\"3\" stroke-linecap=\"round\" stroke-linejoin=\"round\"></polyline>", html.EscapeString(points.String())))
	for index := range labels {
		x := padding + step*float64(index)
		y := height - padding
		if index < len(numbers) {
			y = height - padding - (numbers[index]/max)*(height-padding*2)
		}
		valueText := ""
		if index < len(values) {
			valueText = humanizeValue(values[index])
		}
		b.WriteString(fmt.Sprintf("<circle cx=\"%.2f\" cy=\"%.2f\" r=\"4\" fill=\"#6366f1\"><title>%s: %s</title></circle>", x, y, html.EscapeString(humanizeValue(labels[index])), html.EscapeString(valueText)))
	}
	b.WriteString("</svg>")
	b.WriteString("<div class=\"line-legend\">")
	for index, label := range labels {
		valueText := ""
		if index < len(values) {
			valueText = humanizeValue(values[index])
		}
		b.WriteString(fmt.Sprintf("<div>%s: %s</div>", html.EscapeString(humanizeValue(label)), html.EscapeString(valueText)))
	}
	b.WriteString("</div>")
	return b.String()
}

func humanizeQueryType(value string) string {
	switch value {
	case "top_departments":
		return "部门敏感外发排行"
	case "top_channels":
		return "外发渠道排行"
	case "risk_trend":
		return "风险趋势"
	case "false_positive_trend":
		return "误报趋势"
	case "user_sensitive_files":
		return "用户敏感文件访问"
	case "high_risk_events":
		return "高风险事件"
	case "agent_verdict_summary":
		return "智能体判定汇总"
	case "false_positive_patterns":
		return "误报模式库"
	case "whitelist_rules":
		return "白名单规则"
	case "recent_alerts":
		return "最近告警"
	default:
		return value
	}
}

func humanizeTimeRange(value string) string {
	switch value {
	case "last_24_hours":
		return "最近24小时"
	case "last_7_days":
		return "最近7天"
	case "last_30_days":
		return "最近30天"
	case "this_month":
		return "本月"
	default:
		return value
	}
}

func humanizeColumn(value string) string {
	switch value {
	case "department_name":
		return "部门名称"
	case "event_count":
		return "事件数量"
	case "channel_type":
		return "渠道类型"
	case "day":
		return "日期"
	case "false_positive_count":
		return "误报数量"
	case "agent_verdict":
		return "智能体判定"
	case "avg_confidence":
		return "平均置信度"
	case "scenario_key":
		return "场景标识"
	case "hit_count":
		return "命中次数"
	case "rule_name":
		return "规则名称"
	case "owner_name":
		return "负责人"
	case "updated_at":
		return "更新时间"
	case "event_id":
		return "事件 ID"
	case "host_id":
		return "主机 ID"
	case "user_id":
		return "用户 ID"
	case "user_name":
		return "用户名"
	case "sensitive":
		return "是否敏感"
	case "sensitive_type":
		return "敏感类型"
	case "risk_level":
		return "风险等级"
	case "process_name":
		return "进程名称"
	case "target":
		return "目标位置"
	case "operation":
		return "操作类型"
	case "event_type":
		return "事件类型"
	case "file_category":
		return "文件分类"
	case "timestamp":
		return "时间戳"
	default:
		return value
	}
}

func humanizeValue(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case bool:
		if v {
			return "是"
		}
		return "否"
	case string:
		switch v {
		case "browser":
			return "浏览器"
		case "email", "mail":
			return "电子邮件"
		case "wechat":
			return "企业微信 / 微信"
		case "qq":
			return "QQ"
		case "dingtalk":
			return "钉钉"
		case "lark":
			return "飞书"
		case "im":
			return "即时通信"
		case "netdisk":
			return "网盘"
		case "upload":
			return "上传"
		case "send":
			return "发送"
		case "open":
			return "打开"
		case "read":
			return "读取"
		case "file_upload":
			return "文件上传"
		case "file_send":
			return "文件发送"
		case "office_doc":
			return "办公文档"
		case "source_code":
			return "源代码"
		case "image":
			return "图片"
		case "archive":
			return "压缩包"
		case "high":
			return "高"
		case "critical":
			return "严重"
		case "medium":
			return "中"
		case "low":
			return "低"
		case "allow":
			return "放行"
		case "block":
			return "拦截"
		case "review":
			return "复核"
		case "false_positive":
			return "误报"
		case "last_24_hours", "last_7_days", "last_30_days", "this_month":
			return humanizeTimeRange(v)
		default:
			return v
		}
	default:
		return fmt.Sprintf("%v", value)
	}
}

func localizeRow(row map[string]any) map[string]any {
	result := make(map[string]any, len(row))
	for _, key := range orderedColumns(row) {
		result[humanizeColumn(key)] = humanizeValue(row[key])
	}
	return result
}

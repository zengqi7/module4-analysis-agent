const elements = {
  adminToken: document.querySelector("#adminToken"),
  role: document.querySelector("#role"),
  refreshReports: document.querySelector("#refreshReports"),
  status: document.querySelector("#status"),
  statusDetail: document.querySelector("#statusDetail"),
  sessionId: document.querySelector("#sessionId"),
  regenSession: document.querySelector("#regenSession"),
  question: document.querySelector("#question"),
  limit: document.querySelector("#limit"),
  runQuery: document.querySelector("#runQuery"),
  runReport: document.querySelector("#runReport"),
  runReportAsync: document.querySelector("#runReportAsync"),
  exportCsv: document.querySelector("#exportCsv"),
  summary: document.querySelector("#summary"),
  charts: document.querySelector("#charts"),
  resultTable: document.querySelector("#resultTable"),
  reportMarkdown: document.querySelector("#reportMarkdown"),
  reportHtmlFrame: document.querySelector("#reportHtmlFrame"),
  rawOutput: document.querySelector("#rawOutput"),
  reportList: document.querySelector("#reportList"),
  reportDetail: document.querySelector("#reportDetail"),
  historySearch: document.querySelector("#historySearch"),
  historyPageSize: document.querySelector("#historyPageSize"),
  historyPageInfo: document.querySelector("#historyPageInfo"),
  historyPrev: document.querySelector("#historyPrev"),
  historyNext: document.querySelector("#historyNext"),
  overviewSession: document.querySelector("#overviewSession"),
  overviewHistory: document.querySelector("#overviewHistory"),
  overviewQueryType: document.querySelector("#overviewQueryType"),
  overviewRows: document.querySelector("#overviewRows"),
  tabs: Array.from(document.querySelectorAll(".tab")),
  tabPanels: Array.from(document.querySelectorAll(".tab-panel")),
  exampleChips: Array.from(document.querySelectorAll("#exampleChips .chip")),
  scopeChips: Array.from(document.querySelectorAll("#scopeChips .chip"))
};

const QUERY_TYPE_LABELS = {
  idle: "空闲",
  top_departments: "部门敏感外发排行",
  top_channels: "外发渠道排行",
  risk_trend: "风险趋势",
  false_positive_trend: "误报趋势",
  user_sensitive_files: "用户敏感文件访问",
  high_risk_events: "高风险事件",
  agent_verdict_summary: "智能体判定汇总",
  false_positive_patterns: "误报模式库",
  whitelist_rules: "白名单规则",
  recent_alerts: "最近告警"
};

const REPORT_TYPE_LABELS = {
  analysis_report: "分析报告",
  async_analysis_report: "异步分析报告"
};

const STATUS_LABELS = {
  idle: "空闲",
  ok: "完成",
  running: "处理中",
  loading: "加载中",
  polling: "轮询中",
  submitting: "提交中",
  "queue accepted": "已加入队列",
  queued: "排队中",
  generated: "已生成",
  ready: "已就绪",
  failed: "失败",
  error: "错误",
  pending: "待处理"
};

const TIME_RANGE_LABELS = {
  last_24_hours: "最近24小时",
  last_7_days: "最近7天",
  last_30_days: "最近30天",
  this_month: "本月"
};

const CHART_TYPE_LABELS = {
  bar: "柱状图",
  line: "折线图"
};

const COLUMN_LABELS = {
  department_name: "部门名称",
  event_count: "事件数量",
  channel_type: "渠道类型",
  day: "日期",
  false_positive_count: "误报数量",
  agent_verdict: "智能体判定",
  avg_confidence: "平均置信度",
  scenario_key: "场景标识",
  hit_count: "命中次数",
  rule_name: "规则名称",
  owner_name: "负责人",
  updated_at: "更新时间",
  event_id: "事件 ID",
  host_id: "主机 ID",
  user_id: "用户 ID",
  user_name: "用户名",
  sensitive: "是否敏感",
  sensitive_type: "敏感类型",
  risk_level: "风险等级",
  process_name: "进程名称",
  target: "目标位置",
  operation: "操作类型",
  event_type: "事件类型",
  file_category: "文件分类",
  timestamp: "时间戳",
  file_name: "文件名",
  file_path: "文件路径",
  confidence: "置信度",
  status: "状态",
  created_at: "创建时间",
  report_type: "报告类型",
  query_text: "查询文本",
  report_id: "报告 ID",
  session_id: "会话 ID",
  filters_json: "过滤条件",
  chart_payload_json: "图表载荷",
  error_message: "错误信息",
  sql_preview: "SQL 预览"
};

const VALUE_LABELS = {
  browser: "浏览器",
  email: "电子邮件",
  mail: "电子邮件",
  wechat: "企业微信 / 微信",
  qq: "QQ",
  dingtalk: "钉钉",
  lark: "飞书",
  im: "即时通信",
  netdisk: "网盘",
  upload: "上传",
  send: "发送",
  open: "打开",
  read: "读取",
  file_upload: "文件上传",
  file_send: "文件发送",
  office_doc: "办公文档",
  source_code: "源代码",
  image: "图片",
  archive: "压缩包",
  high: "高",
  critical: "严重",
  medium: "中",
  low: "低",
  allow: "放行",
  block: "拦截",
  review: "复核",
  false_positive: "误报",
  analyst: "分析员",
  viewer: "查看者",
  admin: "管理员"
};

const state = {
  activeTab: "summary",
  busy: false,
  currentRows: [],
  currentResponse: null,
  historyItems: [],
  historyPage: 1,
  selectedReportId: null
};

function buildHeaders() {
  const headers = {
    "Content-Type": "application/json",
    "X-User-Role": elements.role.value
  };
  const token = elements.adminToken.value.trim();
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  return headers;
}

function generateSessionId() {
  return `session-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 8)}`;
}

function ensureSessionId() {
  if (!elements.sessionId.value.trim()) {
    elements.sessionId.value = generateSessionId();
  }
  return elements.sessionId.value.trim();
}

function currentPayload() {
  return {
    session_id: ensureSessionId(),
    question: elements.question.value.trim(),
    limit: Number(elements.limit.value) || 20,
    role: elements.role.value
  };
}

function pretty(value) {
  return JSON.stringify(value, null, 2);
}

function translateStatus(value) {
  return STATUS_LABELS[value] || value || "未知";
}

function translateQueryType(value) {
  return QUERY_TYPE_LABELS[value] || value || "未知";
}

function translateReportType(value) {
  return REPORT_TYPE_LABELS[value] || translateQueryType(value);
}

function translateTimeRange(value) {
  return TIME_RANGE_LABELS[value] || value || "未指定";
}

function translateChartType(value) {
  return CHART_TYPE_LABELS[value] || value || "图表";
}

function translateColumn(value) {
  return COLUMN_LABELS[value] || value;
}

function translateValue(value) {
  if (value === null || value === undefined) {
    return "";
  }
  if (typeof value === "boolean") {
    return value ? "是" : "否";
  }
  if (typeof value === "string") {
    return VALUE_LABELS[value] || TIME_RANGE_LABELS[value] || QUERY_TYPE_LABELS[value] || STATUS_LABELS[value] || value;
  }
  return String(value);
}

function localizeObject(value) {
  if (Array.isArray(value)) {
    return value.map((item) => localizeObject(item));
  }
  if (!value || typeof value !== "object") {
    return value;
  }
  const result = {};
  Object.entries(value).forEach(([key, item]) => {
    result[translateColumn(key)] = localizeObject(item);
  });
  return result;
}

function formatCell(column, value) {
  if (value === null || value === undefined) {
    return "";
  }
  if (typeof value === "object") {
    return pretty(localizeObject(value));
  }
  if (column === "timestamp") {
    const numeric = Number(value);
    if (!Number.isNaN(numeric) && numeric > 0) {
      return new Date(numeric * 1000).toLocaleString("zh-CN");
    }
  }
  if (column === "created_at" || column === "updated_at") {
    const parsed = new Date(value);
    if (!Number.isNaN(parsed.getTime())) {
      return parsed.toLocaleString("zh-CN");
    }
  }
  return translateValue(value);
}

function setStatus(text, detail = "") {
  elements.status.textContent = translateStatus(text);
  elements.statusDetail.textContent = detail || "";
  const normalized = String(text || "").toLowerCase();
  let tone = "idle";
  if (normalized.includes("ok") || normalized.includes("generated") || normalized.includes("ready")) {
    tone = "ok";
  } else if (normalized.includes("error") || normalized.includes("failed")) {
    tone = "error";
  } else if (
    normalized.includes("running") ||
    normalized.includes("polling") ||
    normalized.includes("loading") ||
    normalized.includes("submitting") ||
    normalized.includes("queue") ||
    normalized.includes("pending")
  ) {
    tone = "busy";
  }
  elements.status.dataset.tone = tone;
}

function setBusy(busy, detail) {
  state.busy = busy;
  [
    elements.runQuery,
    elements.runReport,
    elements.runReportAsync,
    elements.refreshReports,
    elements.exportCsv,
    elements.regenSession
  ].forEach((button) => {
    button.disabled = busy;
  });
  if (busy) {
    setStatus("running", detail || "请求执行中");
  }
}

function updateOverview() {
  elements.overviewSession.textContent = ensureSessionId();
  elements.overviewHistory.textContent = String(state.historyItems.length);
  elements.overviewQueryType.textContent = translateQueryType(state.currentResponse?.intent?.query_type || "idle");
  elements.overviewRows.textContent = String(state.currentRows.length);
}

function setActiveTab(tabName) {
  state.activeTab = tabName;
  elements.tabs.forEach((tab) => {
    const active = tab.dataset.tab === tabName;
    tab.classList.toggle("is-active", active);
    tab.setAttribute("aria-selected", active ? "true" : "false");
  });
  elements.tabPanels.forEach((panel) => {
    panel.classList.toggle("is-active", panel.dataset.tabPanel === tabName);
  });
}

function renderEmpty(container, text) {
  container.innerHTML = "";
  const node = document.createElement("div");
  node.className = "empty-state";
  node.textContent = text;
  container.appendChild(node);
}

function renderSummary(summary) {
  elements.summary.innerHTML = "";
  if (!summary || summary.length === 0) {
    renderEmpty(elements.summary, "当前没有可展示的摘要。");
    return;
  }
  summary.forEach((item) => {
    const node = document.createElement("div");
    node.className = "summary-item";
    node.textContent = item;
    elements.summary.appendChild(node);
  });
}

function normalizeChartSeries(chart) {
  const labels = Array.isArray(chart?.data?.labels) ? chart.data.labels.map((item) => String(item)) : [];
  const values = Array.isArray(chart?.data?.values) ? chart.data.values : [];
  const numericValues = values.map((value) => Number(value) || 0);
  return { labels, values, numericValues };
}

function renderBarChart(card, chart) {
  const { labels, values, numericValues } = normalizeChartSeries(chart);
  const max = Math.max(...numericValues, 1);

  labels.forEach((label, index) => {
    const row = document.createElement("div");
    row.className = "bar-row";

    const labelNode = document.createElement("span");
    labelNode.textContent = translateValue(label);

    const track = document.createElement("div");
    track.className = "bar-track";
    const bar = document.createElement("div");
    bar.className = "bar";
    bar.style.width = `${(numericValues[index] / max) * 100}%`;
    track.appendChild(bar);

    const valueNode = document.createElement("strong");
    valueNode.textContent = translateValue(values[index] ?? 0);

    row.append(labelNode, track, valueNode);
    card.appendChild(row);
  });
}

function createSvgNode(name, attributes) {
  const node = document.createElementNS("http://www.w3.org/2000/svg", name);
  Object.entries(attributes).forEach(([key, value]) => {
    node.setAttribute(key, String(value));
  });
  return node;
}

function renderLineChart(card, chart) {
  const { labels, values, numericValues } = normalizeChartSeries(chart);
  if (labels.length === 0) {
    renderEmpty(card, "当前折线图没有可绘制的数据。");
    return;
  }

  const width = 640;
  const height = 180;
  const padding = 20;
  const max = Math.max(...numericValues, 1);
  const step = labels.length > 1 ? (width - padding * 2) / (labels.length - 1) : 0;
  const points = labels.map((_, index) => {
    const x = padding + step * index;
    const y = height - padding - ((numericValues[index] || 0) / max) * (height - padding * 2);
    return { x, y };
  });

  const wrapper = document.createElement("div");
  wrapper.className = "line-chart";
  const svg = createSvgNode("svg", { viewBox: `0 0 ${width} ${height}`, role: "img", "aria-label": chart.title });

  svg.appendChild(createSvgNode("line", {
    x1: padding,
    y1: height - padding,
    x2: width - padding,
    y2: height - padding,
    stroke: "rgba(255,255,255,0.18)",
    "stroke-width": 1
  }));

  svg.appendChild(createSvgNode("polyline", {
    points: points.map((point) => `${point.x},${point.y}`).join(" "),
    fill: "none",
    stroke: "#87f0ce",
    "stroke-width": 3,
    "stroke-linecap": "round",
    "stroke-linejoin": "round"
  }));

  points.forEach((point, index) => {
    const circle = createSvgNode("circle", {
      cx: point.x,
      cy: point.y,
      r: 4,
      fill: "#86a9ff"
    });
    const title = createSvgNode("title", {});
    title.textContent = `${translateValue(labels[index])}: ${translateValue(values[index])}`;
    circle.appendChild(title);
    svg.appendChild(circle);
  });

  wrapper.appendChild(svg);

  const legend = document.createElement("div");
  legend.className = "line-legend";
  labels.forEach((label, index) => {
    const item = document.createElement("div");
    item.className = "line-legend-item";
    item.textContent = `${translateValue(label)}: ${translateValue(values[index])}`;
    legend.appendChild(item);
  });

  wrapper.appendChild(legend);
  card.appendChild(wrapper);
}

function renderCharts(charts) {
  elements.charts.innerHTML = "";
  if (!charts || charts.length === 0) {
    renderEmpty(elements.charts, "当前结果没有附带图表。");
    return;
  }

  charts.forEach((chart) => {
    const card = document.createElement("div");
    card.className = "chart-card";

    const title = document.createElement("h3");
    title.textContent = `${chart.title}（${translateChartType(chart.type)}）`;
    card.appendChild(title);

    if (chart.type === "line") {
      renderLineChart(card, chart);
    } else {
      renderBarChart(card, chart);
    }

    elements.charts.appendChild(card);
  });
}

function renderTable(rows) {
  state.currentRows = Array.isArray(rows) ? rows : [];
  const thead = elements.resultTable.querySelector("thead");
  const tbody = elements.resultTable.querySelector("tbody");
  thead.innerHTML = "";
  tbody.innerHTML = "";

  if (state.currentRows.length === 0) {
    updateOverview();
    return;
  }

  const columns = Object.keys(state.currentRows[0]);
  const headRow = document.createElement("tr");
  columns.forEach((column) => {
    const th = document.createElement("th");
    th.textContent = translateColumn(column);
    headRow.appendChild(th);
  });
  thead.appendChild(headRow);

  state.currentRows.forEach((row) => {
    const tr = document.createElement("tr");
    columns.forEach((column) => {
      const td = document.createElement("td");
      td.textContent = formatCell(column, row[column]);
      tr.appendChild(td);
    });
    tbody.appendChild(tr);
  });

  updateOverview();
}

function renderHTMLReport(content) {
  elements.reportHtmlFrame.srcdoc =
    content || "<p style='font-family:Segoe UI,PingFang SC,Microsoft YaHei,sans-serif;padding:16px;'>当前响应中没有 HTML 报告。</p>";
}

function renderDebugPayload(data) {
  const localized = {
    ...data,
    intent: data.intent
      ? {
          ...data.intent,
          query_type: translateQueryType(data.intent.query_type),
          time_range: data.intent.time_range
            ? {
                ...data.intent.time_range,
                label: translateTimeRange(data.intent.time_range.label)
              }
            : data.intent.time_range
        }
      : data.intent
  };
  elements.rawOutput.textContent = pretty(localizeObject(localized));
}

function renderResponse(data) {
  state.currentResponse = data;
  renderSummary(data.summary);
  renderCharts(data.charts);
  renderTable(data.table);
  elements.reportMarkdown.textContent = data.report_markdown || "当前响应中没有 Markdown 报告。";
  renderHTMLReport(data.report_html);
  renderDebugPayload(data);
  updateOverview();
}

async function postJSON(path, body) {
  const response = await fetch(path, {
    method: "POST",
    headers: buildHeaders(),
    body: JSON.stringify(body)
  });
  const text = await response.text();
  const data = text ? JSON.parse(text) : {};
  if (!response.ok) {
    throw new Error(`${path} ${response.status}\n${pretty(data)}`);
  }
  return data;
}

async function getJSON(path) {
  const response = await fetch(path, { headers: buildHeaders() });
  const text = await response.text();
  const data = text ? JSON.parse(text) : {};
  if (!response.ok) {
    throw new Error(`${path} ${response.status}\n${pretty(data)}`);
  }
  return data;
}

async function deleteJSON(path) {
  const response = await fetch(path, {
    method: "DELETE",
    headers: buildHeaders()
  });
  const text = await response.text();
  const data = text ? JSON.parse(text) : {};
  if (!response.ok) {
    throw new Error(`${path} ${response.status}\n${pretty(data)}`);
  }
  return data;
}

function downloadBlob(blob, fileName) {
  const link = document.createElement("a");
  link.href = URL.createObjectURL(blob);
  link.download = fileName;
  link.click();
  URL.revokeObjectURL(link.href);
}

function downloadTextFile(content, fileName, contentType) {
  downloadBlob(new Blob([content], { type: contentType }), fileName);
}

function exportCurrentTableCSV() {
  if (state.currentRows.length === 0) {
    setStatus("error", "当前没有表格数据可导出");
    return;
  }

  const columns = Object.keys(state.currentRows[0]);
  const lines = [columns.map((column) => translateColumn(column)).join(",")];
  state.currentRows.forEach((row) => {
    const values = columns.map((column) => {
      const text = formatCell(column, row[column]);
      return `"${text.replace(/"/g, '""')}"`;
    });
    lines.push(values.join(","));
  });

  downloadTextFile(lines.join("\n"), "analysis-result.csv", "text/csv;charset=utf-8");
  setStatus("ok", "CSV 已导出");
}

function reportLabel(item) {
  return item.query_text || `${translateReportType(item.report_type)} #${item.report_id}`;
}

function getFilteredHistory() {
  const keyword = elements.historySearch.value.trim().toLowerCase();
  if (!keyword) {
    return state.historyItems;
  }
  return state.historyItems.filter((item) => {
    const haystack = `${item.report_type} ${item.query_text} ${item.status}`.toLowerCase();
    return haystack.includes(keyword);
  });
}

function renderReportListMessage(text) {
  elements.reportList.innerHTML = "";
  const node = document.createElement("div");
  node.className = "empty-state";
  node.textContent = text;
  elements.reportList.appendChild(node);
}

function renderReportListError(error) {
  elements.reportList.innerHTML = "";
  const node = document.createElement("pre");
  node.textContent = String(error);
  elements.reportList.appendChild(node);
}

function renderHistory() {
  const filtered = getFilteredHistory();
  const pageSize = Number(elements.historyPageSize.value) || 10;
  const totalPages = Math.max(1, Math.ceil(filtered.length / pageSize));
  state.historyPage = Math.min(state.historyPage, totalPages);
  state.historyPage = Math.max(1, state.historyPage);

  const start = (state.historyPage - 1) * pageSize;
  const pageItems = filtered.slice(start, start + pageSize);

  elements.historyPageInfo.textContent = `第 ${state.historyPage} / ${totalPages} 页`;
  elements.historyPrev.disabled = state.historyPage <= 1;
  elements.historyNext.disabled = state.historyPage >= totalPages;

  elements.reportList.innerHTML = "";
  if (pageItems.length === 0) {
    renderReportListMessage(filtered.length === 0 ? "当前筛选条件下没有报告历史。" : "当前页没有报告。");
    updateOverview();
    return;
  }

  pageItems.forEach((item) => {
    const wrapper = document.createElement("article");
    wrapper.className = "report-item";
    wrapper.tabIndex = 0;
    wrapper.classList.toggle("is-selected", state.selectedReportId === item.report_id);
    wrapper.addEventListener("click", () => loadReport(item.report_id));
    wrapper.addEventListener("keydown", (event) => {
      if (event.key === "Enter" || event.key === " ") {
        event.preventDefault();
        loadReport(item.report_id);
      }
    });

    const head = document.createElement("div");
    head.className = "report-item-head";

    const title = document.createElement("strong");
    title.textContent = `#${item.report_id} ${translateReportType(item.report_type)}`;

    const status = document.createElement("code");
    status.textContent = translateStatus(item.status);
    head.append(title, status);

    const meta = document.createElement("div");
    meta.className = "report-item-meta";

    const label = document.createElement("span");
    label.textContent = reportLabel(item);

    const createdAt = document.createElement("small");
    createdAt.textContent = new Date(item.created_at).toLocaleString("zh-CN");

    meta.append(label, createdAt);

    const actions = document.createElement("div");
    actions.className = "report-actions";

    const exportMd = document.createElement("button");
    exportMd.type = "button";
    exportMd.className = "secondary";
    exportMd.textContent = "导出 Markdown";
    exportMd.addEventListener("click", (event) => {
      event.stopPropagation();
      exportReport(item.report_id, "markdown");
    });

    const exportHtml = document.createElement("button");
    exportHtml.type = "button";
    exportHtml.className = "secondary";
    exportHtml.textContent = "导出 HTML";
    exportHtml.addEventListener("click", (event) => {
      event.stopPropagation();
      exportReport(item.report_id, "html");
    });

    const checkStatus = document.createElement("button");
    checkStatus.type = "button";
    checkStatus.className = "secondary";
    checkStatus.textContent = "查看状态";
    checkStatus.addEventListener("click", (event) => {
      event.stopPropagation();
      pollReport(item.report_id);
    });

    const deleteButton = document.createElement("button");
    deleteButton.type = "button";
    deleteButton.className = "secondary danger";
    deleteButton.textContent = "删除";
    deleteButton.addEventListener("click", async (event) => {
      event.stopPropagation();
      await deleteReport(item.report_id);
    });

    actions.append(exportMd, exportHtml, checkStatus, deleteButton);
    wrapper.append(head, meta, actions);
    elements.reportList.appendChild(wrapper);
  });

  updateOverview();
}

async function exportReport(reportID, format) {
  const token = elements.adminToken.value.trim();
  const role = elements.role.value;
  const url = new URL(`/api/analysis/reports/${reportID}/export`, window.location.origin);
  url.searchParams.set("format", format);

  try {
    const response = await fetch(url, {
      headers: {
        ...(token ? { Authorization: `Bearer ${token}` } : {}),
        "X-User-Role": role
      }
    });
    if (!response.ok) {
      throw new Error(await response.text());
    }
    const blob = await response.blob();
    const fileName = format === "html" ? `analysis-report-${reportID}.html` : `analysis-report-${reportID}.md`;
    downloadBlob(blob, fileName);
    setStatus("ok", `报告 #${reportID} 已导出为 ${format.toUpperCase()}`);
  } catch (error) {
    elements.reportDetail.textContent = String(error);
    setStatus("error", `导出报告 #${reportID} 失败`);
  }
}

async function deleteReport(reportID) {
  if (!window.confirm(`确定删除报告 #${reportID} 吗？此操作不可撤销。`)) {
    return;
  }

  try {
    await deleteJSON(`/api/analysis/reports/${reportID}`);
    if (state.selectedReportId === reportID) {
      state.selectedReportId = null;
      elements.reportDetail.textContent = "已删除当前选中的报告。";
    }
    state.historyItems = state.historyItems.filter((item) => item.report_id !== reportID);
    renderHistory();
    setStatus("ok", `报告 #${reportID} 已删除`);
  } catch (error) {
    elements.reportDetail.textContent = String(error);
    setStatus("error", `删除报告 #${reportID} 失败`);
  }
}

async function loadReport(reportID) {
  setStatus("loading", `正在加载报告 #${reportID}`);
  try {
    const detail = await getJSON(`/api/analysis/reports/${reportID}`);
    state.selectedReportId = reportID;
    elements.reportDetail.textContent = pretty(localizeObject(detail));
    if (detail.report_markdown) {
      elements.reportMarkdown.textContent = detail.report_markdown;
    }
    renderHTMLReport(detail.report_html);
    renderHistory();
    setActiveTab("report");
    setStatus("ok", `报告 #${reportID} 已加载`);
  } catch (error) {
    elements.reportDetail.textContent = String(error);
    renderHTMLReport("");
    setStatus("error", `报告 #${reportID} 加载失败`);
  }
}

async function pollReport(reportID) {
  setStatus("polling", `正在轮询报告 #${reportID} 的状态`);
  for (let attempt = 0; attempt < 20; attempt += 1) {
    try {
      const status = await getJSON(`/api/analysis/reports/${reportID}/status`);
      elements.reportDetail.textContent = pretty(localizeObject(status));
      setStatus(status.status, `报告 #${reportID} 当前状态：${translateStatus(status.status)}`);

      if (status.ready) {
        await loadReport(reportID);
        await refreshReports({ silent: true });
        return;
      }

      if (status.status === "failed") {
        await refreshReports({ silent: true });
        return;
      }

      await new Promise((resolve) => setTimeout(resolve, 1000));
    } catch (error) {
      elements.reportDetail.textContent = String(error);
      setStatus("error", `查询报告 #${reportID} 状态失败`);
      return;
    }
  }
  setStatus("error", `报告 #${reportID} 轮询超时`);
}

async function submitAsyncReport() {
  const payload = currentPayload();
  if (!payload.question) {
    setStatus("error", "问题不能为空");
    return;
  }

  setBusy(true, "正在提交后台报告任务");
  try {
    const data = await postJSON("/api/analysis/report/async", payload);
    renderDebugPayload(data);
    setActiveTab("debug");
    await refreshReports({ silent: true });
    setBusy(false);
    setStatus("queue accepted", `后台报告 #${data.report_id} 已入队`);
    await pollReport(data.report_id);
  } catch (error) {
    elements.rawOutput.textContent = String(error);
    setBusy(false);
    setStatus("error", "后台报告提交失败");
  }
}

async function refreshReports(options = {}) {
  if (!options.silent) {
    setStatus("loading", "正在刷新报告历史");
  }
  try {
    const session = elements.sessionId.value.trim();
    const query = new URLSearchParams({ limit: "100" });
    if (session) {
      query.set("session_id", session);
    }

    const data = await getJSON(`/api/analysis/reports?${query.toString()}`);
    state.historyItems = Array.isArray(data.items) ? data.items : [];
    renderHistory();
    if (!options.silent) {
      setStatus("ok", "报告历史已刷新");
    }
  } catch (error) {
    renderReportListError(error);
    if (!options.silent) {
      setStatus("error", "刷新报告历史失败");
    }
  }
}

function resetOutputForError(error) {
  elements.rawOutput.textContent = String(error);
  elements.reportMarkdown.textContent = "请求失败，未生成 Markdown 报告。";
  renderHTMLReport("");
  renderSummary([]);
  renderCharts([]);
  renderTable([]);
}

async function run(path) {
  const payload = currentPayload();
  if (!payload.question) {
    setStatus("error", "问题不能为空");
    return;
  }

  setBusy(true, path === "/api/analysis/query" ? "正在执行查询" : "正在生成同步报告");
  try {
    const data = await postJSON(path, payload);
    renderResponse(data);
    setActiveTab("summary");
    setStatus("ok", `来源：${data.intent_source || "rule"} | 类型：${translateQueryType(data.intent?.query_type || "unknown")}`);
    if (path === "/api/analysis/report") {
      await refreshReports({ silent: true });
      setActiveTab("report");
    }
  } catch (error) {
    resetOutputForError(error);
    setStatus("error", "请求执行失败");
  } finally {
    setBusy(false);
  }
}

function seedQuestion(prefix) {
  const question = elements.question.value.trim();
  if (!question) {
    elements.question.value = `${prefix} 哪个部门敏感文件外发最多？`;
    return;
  }
  const normalized = question.replace(/^(最近24小时|最近7天|最近30天|本月)\s*/, "");
  elements.question.value = `${prefix} ${normalized}`.trim();
}

function bindEvents() {
  elements.runQuery.addEventListener("click", () => run("/api/analysis/query"));
  elements.runReport.addEventListener("click", () => run("/api/analysis/report"));
  elements.runReportAsync.addEventListener("click", submitAsyncReport);
  elements.refreshReports.addEventListener("click", () => refreshReports());
  elements.exportCsv.addEventListener("click", exportCurrentTableCSV);

  elements.regenSession.addEventListener("click", () => {
    elements.sessionId.value = generateSessionId();
    updateOverview();
    setStatus("ok", "新的会话 ID 已生成");
  });

  elements.historySearch.addEventListener("input", () => {
    state.historyPage = 1;
    renderHistory();
  });
  elements.historyPageSize.addEventListener("change", () => {
    state.historyPage = 1;
    renderHistory();
  });
  elements.historyPrev.addEventListener("click", () => {
    state.historyPage -= 1;
    renderHistory();
  });
  elements.historyNext.addEventListener("click", () => {
    state.historyPage += 1;
    renderHistory();
  });

  elements.tabs.forEach((tab) => {
    tab.addEventListener("click", () => setActiveTab(tab.dataset.tab));
  });

  elements.exampleChips.forEach((chip) => {
    chip.addEventListener("click", () => {
      elements.question.value = chip.dataset.question || "";
      elements.question.focus();
    });
  });

  elements.scopeChips.forEach((chip) => {
    chip.addEventListener("click", () => {
      seedQuestion(chip.dataset.prefix || "");
      elements.question.focus();
    });
  });

  elements.question.addEventListener("keydown", (event) => {
    if (event.key !== "Enter" || !event.ctrlKey) {
      return;
    }
    event.preventDefault();
    if (event.shiftKey) {
      run("/api/analysis/report");
      return;
    }
    run("/api/analysis/query");
  });

  elements.role.addEventListener("change", updateOverview);
}

function init() {
  elements.sessionId.value = generateSessionId();
  renderSummary([]);
  renderCharts([]);
  renderTable([]);
  renderHTMLReport("");
  bindEvents();
  updateOverview();
  setActiveTab("summary");
  refreshReports({ silent: true });
}

init();

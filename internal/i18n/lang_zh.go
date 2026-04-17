package i18n

var zh = Translations{
	// ─── Index page ───────────────────────────────────────────────────────────
	"index.subtitle":       "查询注册数据访问协议",
	"index.label":          "域名、IP 地址或 ASN",
	"index.placeholder":    "example.com / 8.8.8.8 / AS15169",
	"index.submit":         "搜索",
	"index.examples":       "示例：",
	"index.resolution":     "解析流程",
	"index.step1":          "自动检测查询类型（域名、IPv4、IPv6、ASN）",
	"index.step2":          "加载 IANA 引导文件（<code>dns.json</code>、<code>ipv4.json</code>、<code>ipv6.json</code>、<code>asn.json</code>）以查找 RDAP 服务器",
	"index.step3":          "直接向注册局发送 RDAP 查询 + 跟踪 referral 链接（域名）",
	"index.step4":          "如果 TLD 不在引导文件中 → 回退到 WHOIS（TCP 端口 43）并跟踪 referral",
	"index.bs_loaded":      "服务已加载",
	"index.bs_published":   "发布于",
	"index.bs_updated":     "已更新",
	"index.bs_loading":     "加载中…",
	"index.bs_fallback":    "使用 rdap.org 作为回退",
	"index.feat_bootstrap": "IANA Bootstrap RFC 7484",
	"index.feat_types":     "域名、IP &amp; ASN",
	"index.feat_dnssec":    "DNSSEC &amp; EPP 状态",

	// ─── About page ───────────────────────────────────────────────────────────
	"about.link":           "关于",
	"about.home":           "首页",
	"about.title":          "关于",
	"about.tag":            "致谢 & 许可",
	"about.subtitle":       "透明呈现本项目的诞生过程",
	"about.back":           "返回首页",
	"about.license_title":  "许可证",
	"about.license_full":   "Do What The Fuck You Want To Public License",
	"about.license_text":   "本软件以 <strong>WTFPL</strong> 许可证发布。换句话说：随你怎么用 — 使用、分叉、售卖、印在 T 恤上。没有任何限制。",
	"about.license_clause": "你他妈的想干嘛就干嘛。",
	"about.credits_title":  "由以下构建",
	"about.credits_text":   "OpenGoRDAP 源自人类与 AI 助手之间的合作 — 一个关于 2026 年结对编程模样的小实验。源代码可在 <a href=\"https://github.com/leblanc-simon/open-go-rdap\">GitHub</a> 上获取。",
	"about.credit_claude":  "AI 助手",
	"about.credit_junie":   "AI 助手",
	"about.credit_simon":   "作者 &amp; 维护者",

	// ─── Result page ──────────────────────────────────────────────────────────
	"result.back":               "返回",
	"result.search_placeholder": "域名、IP 或 ASN…",
	"result.error_title":        "无法获取数据",
	"result.rdap_server":        "RDAP 服务器",
	"result.whois_server":       "WHOIS 服务器",
	"result.rdap_unavailable":   "RDAP 不可用",

	// IP result
	"result.ip_network":    "IP 网络",
	"result.name":          "名称",
	"result.handle":        "Handle",
	"result.type":          "类型",
	"result.ip_version":    "IP 版本",
	"result.start":         "起始",
	"result.end":           "结束",
	"result.country":       "国家",
	"result.parent_handle": "父级 Handle",

	// ASN result
	"result.asn_start": "ASN 起始",
	"result.asn_end":   "ASN 结束",

	// Contacts
	"result.registrant":    "注册人",
	"result.abuse_contact": "滥用联系人",
	"result.admin_contact": "管理联系人",
	"result.tech_contact":  "技术联系人",
	"result.registrar":     "注册商",
	"result.org":           "组织",
	"result.email":         "电子邮件",
	"result.phone":         "电话",
	"result.address":       "地址",

	// Events
	"result.events":    "事件",
	"result.no_events": "无可用事件",

	// Nameservers
	"result.nameservers":    "域名服务器",
	"result.no_nameservers": "未找到域名服务器",

	// DNSSEC
	"result.dnssec_status":   "状态",
	"result.dnssec_enabled":  "已启用",
	"result.dnssec_disabled": "已禁用",

	// Warnings & notices
	"result.warning":            "警告",
	"result.whois_notice_title": "使用了 WHOIS 协议",
	"result.whois_notice_text":  "在 IANA 引导注册表中没有 RDAP 服务器",
	"result.whois_notice_info":  "数据通过 WHOIS（端口 43）获取。部分信息可能缺失或因注册局不同而格式各异。",

	// Raw data
	"result.raw_rdap":         "RDAP 原始响应（JSON）",
	"result.raw_whois":        "WHOIS 原始响应（文本）",
	"result.view_json":        "以 JSON 查看（API）",
	"result.bootstrap_status": "引导状态",

	// ─── Event labels (RDAP) ──────────────────────────────────────────────────
	"event.registration":    "注册",
	"event.expiration":      "到期",
	"event.last_changed":    "最后修改",
	"event.rdap_update":     "RDAP 数据库更新",
	"event.transfer":        "转移",
	"event.locked":          "已锁定",
	"event.unlocked":        "已解锁",
	"event.reregistration":  "重新注册",
	"event.reinstantiation": "重新实例化",
	"event.deletion":        "删除",

	// ─── Bootstrap age ────────────────────────────────────────────────────────
	"bootstrap.not_loaded": "未加载",
	"bootstrap.just_now":   "刚刚",
	"bootstrap.ago":        "%s前",

	// ─── 状态描述（IANA RDAP）────────────────────────────────────────────────
	"status.validated":                  "表示对象实例的数据已经过验证并被认为是准确的。此状态通常出现在实体对象实例上，以证明联系信息的有效性。",
	"status.renew_prohibited":           "禁止续期或重新注册该对象实例。",
	"status.update_prohibited":          "禁止更新该对象实例。",
	"status.transfer_prohibited":        "禁止将注册从一个注册商转移到另一个注册商。此状态通常适用于 DNR 域名。",
	"status.delete_prohibited":          "禁止删除该对象实例的注册。此状态通常适用于 DNR 域名。",
	"status.proxy":                      "该对象实例的注册由第三方执行。此状态最常应用于实体。",
	"status.private":                    "该对象实例的信息不供公众使用。此状态最常应用于实体。",
	"status.removed":                    "该对象实例的部分信息未被公开且已被移除。此状态最常应用于实体。",
	"status.obscured":                   "该对象实例的部分信息已被修改，以避免轻易泄露实际信息。此状态最常应用于实体。",
	"status.associated":                 "该对象实例与注册表中的其他对象实例相关联。最常用于表示域名服务器与域名关联，或实体与网络资源或域名关联。",
	"status.active":                     "该对象实例正在使用中。对于域名，表示该域名已在 DNS 中发布。对于网络和自治系统号注册，表示它们已被分配用于运营网络。对应于可扩展供应协议（EPP）的«OK»状态。",
	"status.inactive":                   "该对象实例未在使用中。参见«active»。",
	"status.locked":                     "无法对该对象实例进行更改，包括关联其他对象实例。",
	"status.pending_create":             "已收到创建该对象实例的请求，但此操作尚未完成。",
	"status.pending_renew":              "已收到续期该对象实例的请求，但此操作尚未完成。",
	"status.pending_transfer":           "已收到转移该对象实例的请求，但此操作尚未完成。",
	"status.pending_update":             "已收到更新或修改该对象实例的请求，但此操作尚未完成。",
	"status.pending_delete":             "已收到删除该对象实例的请求，但此操作尚未完成。对于域名，这可能意味着该名称不再在 DNS 中发布，但尚未从注册表数据库中清除。",
	"status.add_period":                 "此宽限期在对象初始注册后提供。如果客户端在此期间删除该对象，服务器将为注册费用提供退款。对应于可扩展供应协议（EPP）的域名注册宽限期映射。",
	"status.auto_renew_period":          "此宽限期在对象注册期到期并由服务器自动续期后提供。如果客户端在此期间删除该对象，服务器将为自动续期费用提供退款。对应于可扩展供应协议（EPP）的域名注册宽限期映射。",
	"status.client_delete_prohibited":   "客户端已请求拒绝删除该对象的请求。对应于可扩展供应协议（EPP）域名映射。",
	"status.client_hold":                "客户端已请求不发布该对象的 DNS 委托信息。对应于可扩展供应协议（EPP）域名映射。",
	"status.client_renew_prohibited":    "客户端已请求拒绝续期该对象的请求。对应于可扩展供应协议（EPP）域名映射。",
	"status.client_transfer_prohibited": "客户端已请求拒绝转移该对象的请求。对应于可扩展供应协议（EPP）域名映射。",
	"status.client_update_prohibited":   "客户端已请求拒绝更新该对象的请求（移除此状态除外）。对应于可扩展供应协议（EPP）域名映射。",
	"status.pending_restore":            "对象在赎回期后正在恢复中。对应于可扩展供应协议（EPP）的域名注册宽限期映射。",
	"status.redemption_period":          "已收到删除请求，但对象尚未被清除，因为存在恢复对象并取消删除过程的机会。对应于可扩展供应协议（EPP）的域名注册宽限期映射。",
	"status.renew_period":               "此宽限期在客户端明确续期注册期后提供。如果客户端在此期间删除该对象，服务器将为续期费用提供退款。对应于可扩展供应协议（EPP）的域名注册宽限期映射。",
	"status.server_delete_prohibited":   "服务器已设置此状态，以拒绝删除该对象的请求。对应于可扩展供应协议（EPP）域名映射。",
	"status.server_renew_prohibited":    "服务器已设置此状态，以拒绝续期该对象的请求。对应于可扩展供应协议（EPP）域名映射。",
	"status.server_transfer_prohibited": "服务器已设置此状态，以拒绝转移该对象的请求。对应于可扩展供应协议（EPP）域名映射。",
	"status.server_update_prohibited":   "服务器已设置此状态，以拒绝更新该对象的请求（移除此状态除外）。对应于可扩展供应协议（EPP）域名映射。",
	"status.server_hold":                "服务器已设置此状态，以不发布该对象的 DNS 委托信息。对应于可扩展供应协议（EPP）域名映射。",
	"status.transfer_period":            "此宽限期在注册管理权从一个客户端成功转移到另一个客户端后提供。如果客户端在此期间删除该对象，服务器将为转移费用提供退款。对应于可扩展供应协议（EPP）的域名注册宽限期映射。",
	"status.administrative":             "该对象实例已被行政分配（即不供接收方在其自身运营网络中使用）。",
	"status.reserved":                   "该对象实例已被分配给 IANA 特殊用途地址注册表。",

	// ─── Errors ───────────────────────────────────────────────────────────────
	"error.empty_query":       "请输入域名、IP 地址或 ASN（例如：example.com、8.8.8.8、AS15169）",
	"error.invalid_domain":    "请输入有效的域名（例如：example.com）",
	"error.invalid_asn":       "无效的 AS 编号：%s",
	"error.rate_limit":        "请求过多，请一分钟后重试",
	"error.internal":          "内部错误",
	"error.missing_query":     "缺少 'query' 参数（域名、IP 或 ASN）",
	"error.rdap_whois_failed": "RDAP 不可用于 .%s，且 WHOIS 查询失败：%v",
}

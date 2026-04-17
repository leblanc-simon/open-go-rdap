package i18n

var ru = Translations{
	// ─── Index page ───────────────────────────────────────────────────────────
	"index.subtitle":       "Запрос к протоколу доступа к регистрационным данным",
	"index.label":          "Домен, IP-адрес или ASN",
	"index.placeholder":    "example.com / 8.8.8.8 / AS15169",
	"index.submit":         "Поиск",
	"index.examples":       "Напр.:",
	"index.resolution":     "Разрешение",
	"index.step1":          "Автоматическое определение типа запроса (домен, IPv4, IPv6, ASN)",
	"index.step2":          "Загрузка bootstrap IANA (<code>dns.json</code>, <code>ipv4.json</code>, <code>ipv6.json</code>, <code>asn.json</code>) для поиска сервера RDAP",
	"index.step3":          "Прямой RDAP-запрос к реестру + переход по referral-ссылке (домены)",
	"index.step4":          "Если TLD отсутствует в bootstrap → откат на WHOIS (TCP-порт 43) с переходом по referral",
	"index.bs_loaded":      "сервисов загружено",
	"index.bs_published":   "опубликовано",
	"index.bs_updated":     "обновлено",
	"index.bs_loading":     "загрузка…",
	"index.bs_fallback":    "rdap.org используется как резерв",
	"index.feat_bootstrap": "IANA Bootstrap RFC 7484",
	"index.feat_types":     "Домены, IP &amp; ASN",
	"index.feat_dnssec":    "DNSSEC &amp; статусы EPP",

	// ─── About page ───────────────────────────────────────────────────────────
	"about.link":           "О проекте",
	"about.home":           "Главная",
	"about.title":          "О проекте",
	"about.tag":            "Благодарности и лицензия",
	"about.subtitle":       "Прозрачный взгляд на то, как появился этот проект",
	"about.back":           "На главную",
	"about.license_title":  "Лицензия",
	"about.license_full":   "Do What The Fuck You Want To Public License",
	"about.license_text":   "Это ПО распространяется под лицензией <strong>WTFPL</strong>. Иными словами: делайте с ним что хотите — используйте, форкайте, продавайте, печатайте на футболке. Никаких ограничений.",
	"about.license_clause": "Делайте что, блять, хотите.",
	"about.credits_title":  "Создано с",
	"about.credits_text":   "OpenGoRDAP появился благодаря сотрудничеству людей и ИИ-ассистентов — небольшой эксперимент: как выглядит парное программирование в 2026 году. Исходный код доступен на <a href=\"https://github.com/leblanc-simon/open-go-rdap\">GitHub</a>.",
	"about.credit_claude":  "ИИ-ассистент",
	"about.credit_junie":   "ИИ-ассистент",
	"about.credit_simon":   "автор &amp; мейнтейнер",

	// ─── Result page ──────────────────────────────────────────────────────────
	"result.back":               "Назад",
	"result.search_placeholder": "Домен, IP или ASN…",
	"result.error_title":        "Не удалось получить данные",
	"result.rdap_server":        "Сервер RDAP",
	"result.whois_server":       "Сервер WHOIS",
	"result.rdap_unavailable":   "RDAP недоступен",

	// IP result
	"result.ip_network":    "IP-сеть",
	"result.name":          "Имя",
	"result.handle":        "Handle",
	"result.type":          "Тип",
	"result.ip_version":    "Версия IP",
	"result.start":         "Начало",
	"result.end":           "Конец",
	"result.country":       "Страна",
	"result.parent_handle": "Родительский handle",

	// ASN result
	"result.asn_start": "ASN начало",
	"result.asn_end":   "ASN конец",

	// Contacts
	"result.registrant":    "Регистрант",
	"result.abuse_contact": "Контакт Abuse",
	"result.admin_contact": "Контакт Admin",
	"result.tech_contact":  "Контакт Tech",
	"result.registrar":     "Регистратор",
	"result.org":           "Организация",
	"result.email":         "Email",
	"result.phone":         "Телефон",
	"result.address":       "Адрес",

	// Events
	"result.events":    "События",
	"result.no_events": "Нет доступных событий",

	// Nameservers
	"result.nameservers":    "Серверы имён",
	"result.no_nameservers": "Серверы имён не найдены",

	// DNSSEC
	"result.dnssec_status":   "Статус",
	"result.dnssec_enabled":  "Включён",
	"result.dnssec_disabled": "Отключён",

	// Warnings & notices
	"result.warning":            "Предупреждение",
	"result.whois_notice_title": "Использован протокол WHOIS",
	"result.whois_notice_text":  "не имеет сервера RDAP в реестре bootstrap IANA",
	"result.whois_notice_info":  "Данные получены через WHOIS (порт 43). Часть информации может отсутствовать или иметь другой формат в зависимости от реестра.",

	// Raw data
	"result.raw_rdap":         "Необработанный ответ RDAP (JSON)",
	"result.raw_whois":        "Необработанный ответ WHOIS (текст)",
	"result.view_json":        "Просмотр в JSON (API)",
	"result.bootstrap_status": "Состояние bootstrap",

	// ─── Event labels (RDAP) ──────────────────────────────────────────────────
	"event.registration":    "Регистрация",
	"event.expiration":      "Истечение",
	"event.last_changed":    "Последнее изменение",
	"event.rdap_update":     "Обновление БД RDAP",
	"event.transfer":        "Передача",
	"event.locked":          "Заблокирован",
	"event.unlocked":        "Разблокирован",
	"event.reregistration":  "Перерегистрация",
	"event.reinstantiation": "Переинстанциация",
	"event.deletion":        "Удаление",

	// ─── Bootstrap age ────────────────────────────────────────────────────────
	"bootstrap.not_loaded": "не загружен",
	"bootstrap.just_now":   "только что",
	"bootstrap.ago":        "%s назад",

	// ─── Описания статусов (IANA RDAP) ───────────────────────────────────────
	"status.validated":                  "Указывает, что данные экземпляра объекта были проверены и признаны точными. Этот статус обычно присваивается сущностям для подтверждения достоверности контактной информации.",
	"status.renew_prohibited":           "Продление или перерегистрация экземпляра объекта запрещены.",
	"status.update_prohibited":          "Обновление экземпляра объекта запрещено.",
	"status.transfer_prohibited":        "Передача регистрации от одного регистратора к другому запрещена. Этот статус обычно применяется к доменным именам DNR.",
	"status.delete_prohibited":          "Удаление регистрации экземпляра объекта запрещено. Этот статус обычно применяется к доменным именам DNR.",
	"status.proxy":                      "Регистрация экземпляра объекта была выполнена третьей стороной. Чаще всего применяется к сущностям.",
	"status.private":                    "Информация экземпляра объекта не предназначена для публичного доступа. Чаще всего применяется к сущностям.",
	"status.removed":                    "Часть информации экземпляра объекта не была предоставлена и была удалена. Чаще всего применяется к сущностям.",
	"status.obscured":                   "Часть информации экземпляра объекта была изменена, чтобы не раскрывать фактические данные. Чаще всего применяется к сущностям.",
	"status.associated":                 "Экземпляр объекта связан с другими экземплярами объектов в реестре. Чаще всего используется для обозначения связи сервера имён с доменом или сущности с сетевым ресурсом или доменом.",
	"status.active":                     "Экземпляр объекта используется. Для доменных имён это означает, что домен опубликован в DNS. Для сетевых регистраций и autnum это означает, что они выделены для использования в операционных сетях. Соответствует статусу «OK» протокола EPP.",
	"status.inactive":                   "Экземпляр объекта не используется. См. «active».",
	"status.locked":                     "Изменения экземпляра объекта невозможны, включая связывание с другими экземплярами объектов.",
	"status.pending_create":             "Получен запрос на создание экземпляра объекта, но действие ещё не завершено.",
	"status.pending_renew":              "Получен запрос на продление экземпляра объекта, но действие ещё не завершено.",
	"status.pending_transfer":           "Получен запрос на передачу экземпляра объекта, но действие ещё не завершено.",
	"status.pending_update":             "Получен запрос на обновление или изменение экземпляра объекта, но действие ещё не завершено.",
	"status.pending_delete":             "Получен запрос на удаление экземпляра объекта, но действие ещё не завершено. Для доменов это может означать, что имя больше не публикуется в DNS, но ещё не удалено из базы данных реестра.",
	"status.add_period":                 "Этот льготный период предоставляется после первоначальной регистрации объекта. Если клиент удалит объект в течение этого периода, сервер предоставит кредит на стоимость регистрации. Соответствует Domain Registry Grace Period Mapping для протокола EPP.",
	"status.auto_renew_period":          "Этот льготный период предоставляется после истечения срока регистрации и автоматического продления сервером. Если клиент удалит объект в течение этого периода, сервер предоставит кредит на стоимость автоматического продления. Соответствует Domain Registry Grace Period Mapping для протокола EPP.",
	"status.client_delete_prohibited":   "Клиент запросил отклонение запросов на удаление объекта. Соответствует Domain Name Mapping протокола EPP.",
	"status.client_hold":                "Клиент запросил, чтобы информация о делегировании DNS НЕ публиковалась для объекта. Соответствует Domain Name Mapping протокола EPP.",
	"status.client_renew_prohibited":    "Клиент запросил отклонение запросов на продление объекта. Соответствует Domain Name Mapping протокола EPP.",
	"status.client_transfer_prohibited": "Клиент запросил отклонение запросов на передачу объекта. Соответствует Domain Name Mapping протокола EPP.",
	"status.client_update_prohibited":   "Клиент запросил отклонение запросов на обновление объекта (кроме удаления этого статуса). Соответствует Domain Name Mapping протокола EPP.",
	"status.pending_restore":            "Объект находится в процессе восстановления после периода выкупа. Соответствует Domain Registry Grace Period Mapping для протокола EPP.",
	"status.redemption_period":          "Получен запрос на удаление, но объект ещё не очищен, так как существует возможность восстановить объект и отменить процесс удаления. Соответствует Domain Registry Grace Period Mapping для протокола EPP.",
	"status.renew_period":               "Этот льготный период предоставляется после явного продления срока регистрации клиентом. Если клиент удалит объект в течение этого периода, сервер предоставит кредит на стоимость продления. Соответствует Domain Registry Grace Period Mapping для протокола EPP.",
	"status.server_delete_prohibited":   "Сервер установил этот статус для отклонения запросов на удаление объекта. Соответствует Domain Name Mapping протокола EPP.",
	"status.server_renew_prohibited":    "Сервер установил этот статус для отклонения запросов на продление объекта. Соответствует Domain Name Mapping протокола EPP.",
	"status.server_transfer_prohibited": "Сервер установил этот статус для отклонения запросов на передачу объекта. Соответствует Domain Name Mapping протокола EPP.",
	"status.server_update_prohibited":   "Сервер установил этот статус для отклонения запросов на обновление объекта (кроме удаления этого статуса). Соответствует Domain Name Mapping протокола EPP.",
	"status.server_hold":                "Сервер установил этот статус, чтобы информация о делегировании DNS НЕ публиковалась для объекта. Соответствует Domain Name Mapping протокола EPP.",
	"status.transfer_period":            "Этот льготный период предоставляется после успешной передачи управления регистрацией от одного клиента к другому. Если клиент удалит объект в течение этого периода, сервер предоставит кредит на стоимость передачи. Соответствует Domain Registry Grace Period Mapping для протокола EPP.",
	"status.administrative":             "Экземпляр объекта был выделен административно (т.е. не предназначен для использования получателем в собственных операционных сетях).",
	"status.reserved":                   "Экземпляр объекта был выделен в реестр адресов специального назначения IANA.",

	// ─── Errors ───────────────────────────────────────────────────────────────
	"error.empty_query":       "Введите доменное имя, IP-адрес или ASN (напр. example.com, 8.8.8.8, AS15169)",
	"error.invalid_domain":    "Введите корректное доменное имя (напр. example.com)",
	"error.invalid_asn":       "Недопустимый номер AS: %s",
	"error.rate_limit":        "слишком много запросов, повторите через минуту",
	"error.internal":          "Внутренняя ошибка",
	"error.missing_query":     "отсутствует параметр 'query' (домен, IP или ASN)",
	"error.rdap_whois_failed": "RDAP недоступен для .%s, и WHOIS завершился ошибкой: %v",
}

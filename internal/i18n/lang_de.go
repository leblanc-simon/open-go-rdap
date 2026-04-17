package i18n

var de = Translations{
	// ─── Index page ───────────────────────────────────────────────────────────
	"index.subtitle":       "Abfrage des Registration Data Access Protocol",
	"index.label":          "Domain, IP-Adresse oder ASN",
	"index.placeholder":    "beispiel.de / 8.8.8.8 / AS15169",
	"index.submit":         "Suchen",
	"index.examples":       "Z.B.:",
	"index.resolution":     "Auflösung",
	"index.step1":          "Automatische Erkennung des Abfragetyps (Domain, IPv4, IPv6, ASN)",
	"index.step2":          "Laden des IANA-Bootstrap (<code>dns.json</code>, <code>ipv4.json</code>, <code>ipv6.json</code>, <code>asn.json</code>) zur Ermittlung des RDAP-Servers",
	"index.step3":          "Direkte RDAP-Abfrage an die Registry + Referral-Link-Verfolgung (Domains)",
	"index.step4":          "Falls die TLD im Bootstrap fehlt → WHOIS-Fallback (TCP-Port 43) mit Referral-Verfolgung",
	"index.bs_loaded":      "Dienste geladen",
	"index.bs_published":   "veröffentlicht am",
	"index.bs_updated":     "aktualisiert",
	"index.bs_loading":     "wird geladen…",
	"index.bs_fallback":    "rdap.org als Fallback verwendet",
	"index.feat_bootstrap": "IANA Bootstrap RFC 7484",
	"index.feat_types":     "Domains, IP &amp; ASN",
	"index.feat_dnssec":    "DNSSEC &amp; EPP-Status",

	// ─── About page ───────────────────────────────────────────────────────────
	"about.link":           "Über",
	"about.home":           "Startseite",
	"about.title":          "Über",
	"about.tag":            "Credits & Lizenz",
	"about.subtitle":       "Ein transparenter Blick darauf, wie dieses Projekt entstand",
	"about.back":           "Zurück zur Startseite",
	"about.license_title":  "Lizenz",
	"about.license_full":   "Do What The Fuck You Want To Public License",
	"about.license_text":   "Diese Software steht unter der <strong>WTFPL</strong>. Mit anderen Worten: Machen Sie damit, was Sie wollen — nutzen, forken, verkaufen, auf ein T-Shirt drucken. Keine Auflagen.",
	"about.license_clause": "Mach einfach, was zum Teufel du willst.",
	"about.credits_title":  "Erstellt mit",
	"about.credits_text":   "OpenGoRDAP ist das Ergebnis einer Zusammenarbeit zwischen Menschen und KI-Assistenten — ein kleines Experiment, wie Pair-Programming im Jahr 2026 aussieht. Der Quellcode ist auf <a href=\"https://github.com/leblanc-simon/open-go-rdap\">GitHub</a> verfügbar.",
	"about.credit_claude":  "KI-Assistent",
	"about.credit_junie":   "KI-Assistent",
	"about.credit_simon":   "Autor &amp; Betreuer",

	// ─── Result page ──────────────────────────────────────────────────────────
	"result.back":               "Zurück",
	"result.search_placeholder": "Domain, IP oder ASN…",
	"result.error_title":        "Daten konnten nicht abgerufen werden",
	"result.rdap_server":        "RDAP-Server",
	"result.whois_server":       "WHOIS-Server",
	"result.rdap_unavailable":   "RDAP nicht verfügbar",

	// IP result
	"result.ip_network":    "IP-Netzwerk",
	"result.name":          "Name",
	"result.handle":        "Handle",
	"result.type":          "Typ",
	"result.ip_version":    "IP-Version",
	"result.start":         "Beginn",
	"result.end":           "Ende",
	"result.country":       "Land",
	"result.parent_handle": "Übergeordnetes Handle",

	// ASN result
	"result.asn_start": "ASN Beginn",
	"result.asn_end":   "ASN Ende",

	// Contacts
	"result.registrant":    "Registrant",
	"result.abuse_contact": "Abuse-Kontakt",
	"result.admin_contact": "Admin-Kontakt",
	"result.tech_contact":  "Tech-Kontakt",
	"result.registrar":     "Registrar",
	"result.org":           "Organisation",
	"result.email":         "E-Mail",
	"result.phone":         "Telefon",
	"result.address":       "Adresse",

	// Events
	"result.events":    "Ereignisse",
	"result.no_events": "Keine Ereignisse verfügbar",

	// Nameservers
	"result.nameservers":    "Nameserver",
	"result.no_nameservers": "Keine Nameserver gefunden",

	// DNSSEC
	"result.dnssec_status":   "Status",
	"result.dnssec_enabled":  "Aktiviert",
	"result.dnssec_disabled": "Deaktiviert",

	// Warnings & notices
	"result.warning":            "Warnung",
	"result.whois_notice_title": "WHOIS-Protokoll verwendet",
	"result.whois_notice_text":  "verfügt über keinen RDAP-Server im IANA-Bootstrap-Verzeichnis",
	"result.whois_notice_info":  "Daten über WHOIS (Port 43) abgerufen. Einige Informationen können je nach Registry fehlen oder anders formatiert sein.",

	// Raw data
	"result.raw_rdap":         "RDAP-Rohantwort (JSON)",
	"result.raw_whois":        "WHOIS-Rohantwort (Text)",
	"result.view_json":        "Als JSON anzeigen (API)",
	"result.bootstrap_status": "Bootstrap-Status",

	// ─── Event labels (RDAP) ──────────────────────────────────────────────────
	"event.registration":    "Registrierung",
	"event.expiration":      "Ablauf",
	"event.last_changed":    "Letzte Änderung",
	"event.rdap_update":     "RDAP-DB-Aktualisierung",
	"event.transfer":        "Transfer",
	"event.locked":          "Gesperrt",
	"event.unlocked":        "Entsperrt",
	"event.reregistration":  "Neuregistrierung",
	"event.reinstantiation": "Neuinstanziierung",
	"event.deletion":        "Löschung",

	// ─── Bootstrap age ────────────────────────────────────────────────────────
	"bootstrap.not_loaded": "nicht geladen",
	"bootstrap.just_now":   "gerade eben",
	"bootstrap.ago":        "vor %s",

	// ─── Statusbeschreibungen (IANA RDAP) ────────────────────────────────────
	"status.validated":                  "Zeigt an, dass die Daten der Objektinstanz überprüft und als korrekt befunden wurden. Dieser Status findet sich üblicherweise bei Entitäten, um die Gültigkeit der Kontaktinformationen zu bestätigen.",
	"status.renew_prohibited":           "Die Verlängerung oder Neuregistrierung der Objektinstanz ist untersagt.",
	"status.update_prohibited":          "Aktualisierungen der Objektinstanz sind untersagt.",
	"status.transfer_prohibited":        "Transfers der Registrierung von einem Registrar zu einem anderen sind untersagt. Dieser Status gilt normalerweise für DNR-Domainnamen.",
	"status.delete_prohibited":          "Die Löschung der Registrierung der Objektinstanz ist untersagt. Dieser Status gilt normalerweise für DNR-Domainnamen.",
	"status.proxy":                      "Die Registrierung der Objektinstanz wurde durch einen Dritten vorgenommen. Dies wird am häufigsten bei Entitäten angewendet.",
	"status.private":                    "Die Informationen der Objektinstanz sind nicht für die Öffentlichkeit bestimmt. Dies wird am häufigsten bei Entitäten angewendet.",
	"status.removed":                    "Einige Informationen der Objektinstanz wurden nicht verfügbar gemacht und entfernt. Dies wird am häufigsten bei Entitäten angewendet.",
	"status.obscured":                   "Einige Informationen der Objektinstanz wurden verändert, um die tatsächlichen Informationen nicht leicht preiszugeben. Dies wird am häufigsten bei Entitäten angewendet.",
	"status.associated":                 "Die Objektinstanz ist mit anderen Objektinstanzen in der Registry verknüpft. Dies wird am häufigsten verwendet, um anzuzeigen, dass ein Nameserver mit einer Domain verknüpft ist oder dass eine Entität mit einer Netzwerkressource oder Domain verknüpft ist.",
	"status.active":                     "Die Objektinstanz wird verwendet. Bei Domainnamen bedeutet dies, dass der Domainname im DNS veröffentlicht ist. Bei Netzwerk- und Autnum-Registrierungen bedeutet dies, dass sie für die Nutzung in operativen Netzwerken zugewiesen sind. Entspricht dem Status «OK» des Extensible Provisioning Protocol (EPP).",
	"status.inactive":                   "Die Objektinstanz wird nicht verwendet. Siehe «active».",
	"status.locked":                     "Änderungen an der Objektinstanz können nicht vorgenommen werden, einschließlich der Verknüpfung mit anderen Objektinstanzen.",
	"status.pending_create":             "Eine Anfrage zur Erstellung der Objektinstanz wurde empfangen, aber diese Aktion ist noch nicht abgeschlossen.",
	"status.pending_renew":              "Eine Anfrage zur Verlängerung der Objektinstanz wurde empfangen, aber diese Aktion ist noch nicht abgeschlossen.",
	"status.pending_transfer":           "Eine Anfrage zum Transfer der Objektinstanz wurde empfangen, aber diese Aktion ist noch nicht abgeschlossen.",
	"status.pending_update":             "Eine Anfrage zur Aktualisierung oder Änderung der Objektinstanz wurde empfangen, aber diese Aktion ist noch nicht abgeschlossen.",
	"status.pending_delete":             "Eine Anfrage zur Löschung der Objektinstanz wurde empfangen, aber diese Aktion ist noch nicht abgeschlossen. Bei Domains kann dies bedeuten, dass der Name nicht mehr im DNS veröffentlicht wird, aber noch nicht aus der Registry-Datenbank gelöscht wurde.",
	"status.add_period":                 "Diese Karenzzeit wird nach der Erstregistrierung des Objekts gewährt. Wird das Objekt vom Client während dieser Zeit gelöscht, gewährt der Server eine Gutschrift für die Registrierungskosten. Entspricht dem Domain Registry Grace Period Mapping für das Extensible Provisioning Protocol (EPP).",
	"status.auto_renew_period":          "Diese Karenzzeit wird gewährt, nachdem eine Registrierungsperiode abgelaufen ist und automatisch vom Server verlängert wurde. Wird das Objekt vom Client während dieser Zeit gelöscht, gewährt der Server eine Gutschrift für die Kosten der automatischen Verlängerung. Entspricht dem Domain Registry Grace Period Mapping für das Extensible Provisioning Protocol (EPP).",
	"status.client_delete_prohibited":   "Der Client hat angefordert, dass Löschanfragen für das Objekt abgelehnt werden müssen. Entspricht dem Domain Name Mapping des Extensible Provisioning Protocol (EPP).",
	"status.client_hold":                "Der Client hat angefordert, dass die DNS-Delegierungsinformationen für das Objekt NICHT veröffentlicht werden dürfen. Entspricht dem Domain Name Mapping des Extensible Provisioning Protocol (EPP).",
	"status.client_renew_prohibited":    "Der Client hat angefordert, dass Verlängerungsanfragen für das Objekt abgelehnt werden müssen. Entspricht dem Domain Name Mapping des Extensible Provisioning Protocol (EPP).",
	"status.client_transfer_prohibited": "Der Client hat angefordert, dass Transferanfragen für das Objekt abgelehnt werden müssen. Entspricht dem Domain Name Mapping des Extensible Provisioning Protocol (EPP).",
	"status.client_update_prohibited":   "Der Client hat angefordert, dass Aktualisierungsanfragen für das Objekt (außer der Entfernung dieses Status) abgelehnt werden müssen. Entspricht dem Domain Name Mapping des Extensible Provisioning Protocol (EPP).",
	"status.pending_restore":            "Ein Objekt wird nach der Rückgewinnungsperiode wiederhergestellt. Entspricht dem Domain Registry Grace Period Mapping für das Extensible Provisioning Protocol (EPP).",
	"status.redemption_period":          "Eine Löschung wurde empfangen, aber das Objekt wurde noch nicht endgültig gelöscht, da die Möglichkeit besteht, das Objekt wiederherzustellen und den Löschvorgang abzubrechen. Entspricht dem Domain Registry Grace Period Mapping für das Extensible Provisioning Protocol (EPP).",
	"status.renew_period":               "Diese Karenzzeit wird gewährt, nachdem eine Registrierungsperiode explizit vom Client verlängert wurde. Wird das Objekt vom Client während dieser Zeit gelöscht, gewährt der Server eine Gutschrift für die Verlängerungskosten. Entspricht dem Domain Registry Grace Period Mapping für das Extensible Provisioning Protocol (EPP).",
	"status.server_delete_prohibited":   "Der Server hat diesen Status gesetzt, damit Löschanfragen für das Objekt abgelehnt werden. Entspricht dem Domain Name Mapping des Extensible Provisioning Protocol (EPP).",
	"status.server_renew_prohibited":    "Der Server hat diesen Status gesetzt, damit Verlängerungsanfragen für das Objekt abgelehnt werden. Entspricht dem Domain Name Mapping des Extensible Provisioning Protocol (EPP).",
	"status.server_transfer_prohibited": "Der Server hat diesen Status gesetzt, damit Transferanfragen für das Objekt abgelehnt werden. Entspricht dem Domain Name Mapping des Extensible Provisioning Protocol (EPP).",
	"status.server_update_prohibited":   "Der Server hat diesen Status gesetzt, damit Aktualisierungsanfragen für das Objekt (außer der Entfernung dieses Status) abgelehnt werden. Entspricht dem Domain Name Mapping des Extensible Provisioning Protocol (EPP).",
	"status.server_hold":                "Der Server hat diesen Status gesetzt, damit die DNS-Delegierungsinformationen für das Objekt NICHT veröffentlicht werden. Entspricht dem Domain Name Mapping des Extensible Provisioning Protocol (EPP).",
	"status.transfer_period":            "Diese Karenzzeit wird nach dem erfolgreichen Transfer der Registrierungsverwaltung von einem Client zu einem anderen gewährt. Wird das Objekt vom Client während dieser Zeit gelöscht, gewährt der Server eine Gutschrift für die Transferkosten. Entspricht dem Domain Registry Grace Period Mapping für das Extensible Provisioning Protocol (EPP).",
	"status.administrative":             "Die Objektinstanz wurde administrativ zugewiesen (d.h. nicht zur Nutzung durch den Empfänger in eigenen operativen Netzwerken bestimmt).",
	"status.reserved":                   "Die Objektinstanz wurde einem IANA-Sonderadressregister zugewiesen.",

	// ─── Errors ───────────────────────────────────────────────────────────────
	"error.empty_query":       "Bitte geben Sie einen Domainnamen, eine IP-Adresse oder eine ASN ein (z.B. beispiel.de, 8.8.8.8, AS15169)",
	"error.invalid_domain":    "Bitte geben Sie einen gültigen Domainnamen ein (z.B. beispiel.de)",
	"error.invalid_asn":       "Ungültige AS-Nummer: %s",
	"error.rate_limit":        "zu viele Anfragen, bitte versuchen Sie es in einer Minute erneut",
	"error.internal":          "Interner Fehler",
	"error.missing_query":     "Parameter 'query' fehlt (Domain, IP oder ASN)",
	"error.rdap_whois_failed": "RDAP ist für .%s nicht verfügbar, und WHOIS ist fehlgeschlagen: %v",
}

package i18n

var en = Translations{
	// ─── Index page ───────────────────────────────────────────────────────────
	"index.subtitle":       "Query the Registration Data Access Protocol",
	"index.label":          "Domain, IP address or ASN",
	"index.placeholder":    "example.com / 8.8.8.8 / AS15169",
	"index.submit":         "Search",
	"index.examples":       "E.g.:",
	"index.resolution":     "Resolution",
	"index.step1":          "Automatic query type detection (domain, IPv4, IPv6, ASN)",
	"index.step2":          "Load IANA bootstrap (<code>dns.json</code>, <code>ipv4.json</code>, <code>ipv6.json</code>, <code>asn.json</code>) to find the RDAP server",
	"index.step3":          "Direct RDAP query to the registry + referral link follow (domains)",
	"index.step4":          "If the TLD is missing from bootstrap → WHOIS fallback (TCP port 43) with referral follow",
	"index.bs_loaded":      "services loaded",
	"index.bs_published":   "published on",
	"index.bs_updated":     "updated",
	"index.bs_loading":     "loading…",
	"index.bs_fallback":    "rdap.org used as fallback",
	"index.feat_bootstrap": "IANA Bootstrap RFC 7484",
	"index.feat_types":     "Domains, IP &amp; ASN",
	"index.feat_dnssec":    "DNSSEC &amp; EPP statuses",

	// ─── About page ───────────────────────────────────────────────────────────
	"about.link":           "About",
	"about.home":           "Home",
	"about.title":          "About",
	"about.tag":            "Credits & License",
	"about.subtitle":       "A transparent look at how this project came to life",
	"about.back":           "Back to home",
	"about.license_title":  "License",
	"about.license_full":   "Do What The Fuck You Want To Public License",
	"about.license_text":   "This software is released under the <strong>WTFPL</strong>. In other words: do whatever you want with it — use it, fork it, sell it, print it on a T-shirt. No strings attached.",
	"about.license_clause": "You just DO WHAT THE FUCK YOU WANT TO.",
	"about.credits_title":  "Built with",
	"about.credits_text":   "OpenGoRDAP is the result of a collaboration between humans and AI assistants — a small experiment in what pair-programming looks like in 2026. The source code is available on <a href=\"https://github.com/leblanc-simon/open-go-rdap\">GitHub</a>.",
	"about.credit_claude":  "AI assistant",
	"about.credit_junie":   "AI assistant",
	"about.credit_simon":   "author &amp; maintainer",

	// ─── Result page ──────────────────────────────────────────────────────────
	"result.back":               "Back",
	"result.search_placeholder": "Domain, IP or ASN…",
	"result.error_title":        "Unable to retrieve data",
	"result.rdap_server":        "RDAP server",
	"result.whois_server":       "WHOIS server",
	"result.rdap_unavailable":   "RDAP unavailable",

	// IP result
	"result.ip_network":    "IP Network",
	"result.name":          "Name",
	"result.handle":        "Handle",
	"result.type":          "Type",
	"result.ip_version":    "IP Version",
	"result.start":         "Start",
	"result.end":           "End",
	"result.country":       "Country",
	"result.parent_handle": "Parent handle",

	// ASN result
	"result.asn_start": "ASN start",
	"result.asn_end":   "ASN end",

	// Contacts
	"result.registrant":    "Registrant",
	"result.abuse_contact": "Abuse Contact",
	"result.admin_contact": "Admin Contact",
	"result.tech_contact":  "Tech Contact",
	"result.registrar":     "Registrar",
	"result.org":           "Org",
	"result.email":         "Email",
	"result.phone":         "Phone",
	"result.address":       "Address",

	// Events
	"result.events":    "Events",
	"result.no_events": "No events available",

	// Nameservers
	"result.nameservers":    "Nameservers",
	"result.no_nameservers": "No nameservers found",

	// DNSSEC
	"result.dnssec_status":   "Status",
	"result.dnssec_enabled":  "Enabled",
	"result.dnssec_disabled": "Disabled",

	// Warnings & notices
	"result.warning":            "Warning",
	"result.whois_notice_title": "WHOIS protocol used",
	"result.whois_notice_text":  "does not have an RDAP server in the IANA bootstrap registry",
	"result.whois_notice_info":  "Data retrieved via WHOIS (port 43). Some information may be missing or formatted differently depending on the registry.",

	// Raw data
	"result.raw_rdap":         "Raw RDAP response (JSON)",
	"result.raw_whois":        "Raw WHOIS response (text)",
	"result.view_json":        "View as JSON (API)",
	"result.bootstrap_status": "Bootstrap status",

	// ─── Event labels (RDAP) ──────────────────────────────────────────────────
	"event.registration":    "Registration",
	"event.expiration":      "Expiration",
	"event.last_changed":    "Last changed",
	"event.rdap_update":     "RDAP DB update",
	"event.transfer":        "Transfer",
	"event.locked":          "Locked",
	"event.unlocked":        "Unlocked",
	"event.reregistration":  "Re-registration",
	"event.reinstantiation": "Reinstantiation",
	"event.deletion":        "Deletion",

	// ─── Bootstrap age ────────────────────────────────────────────────────────
	"bootstrap.not_loaded": "not loaded",
	"bootstrap.just_now":   "just now",
	"bootstrap.ago":        "%s ago",

	// ─── Status descriptions (IANA RDAP) ─────────────────────────────────────
	"status.validated":                  "Signifies that the data of the object instance has been found to be accurate. This type of status is usually found on entity object instances to note the validity of identifying contact information.",
	"status.renew_prohibited":           "Renewal or reregistration of the object instance is forbidden.",
	"status.update_prohibited":          "Updates to the object instance are forbidden.",
	"status.transfer_prohibited":        "Transfers of the registration from one registrar to another are forbidden. This type of status normally applies to DNR domain names.",
	"status.delete_prohibited":          "Deletion of the registration of the object instance is forbidden. This type of status normally applies to DNR domain names.",
	"status.proxy":                      "The registration of the object instance has been performed by a third party. This is most commonly applied to entities.",
	"status.private":                    "The information of the object instance is not designated for public consumption. This is most commonly applied to entities.",
	"status.removed":                    "Some of the information of the object instance has not been made available and has been removed. This is most commonly applied to entities.",
	"status.obscured":                   "Some of the information of the object instance has been altered for the purposes of not readily revealing the actual information of the object instance. This is most commonly applied to entities.",
	"status.associated":                 "The object instance is associated with other object instances in the registry. This is most commonly used to signify that a nameserver is associated with a domain or that an entity is associated with a network resource or domain.",
	"status.active":                     "The object instance is in use. For domain names, it signifies that the domain name is published in DNS. For network and autnum registrations, it signifies that they are allocated or assigned for use in operational networks. This maps to the \"OK\" status of the Extensible Provisioning Protocol (EPP).",
	"status.inactive":                   "The object instance is not in use. See \"active\".",
	"status.locked":                     "Changes to the object instance cannot be made, including the association of other object instances.",
	"status.pending_create":             "A request has been received for the creation of the object instance, but this action is not yet complete.",
	"status.pending_renew":              "A request has been received for the renewal of the object instance, but this action is not yet complete.",
	"status.pending_transfer":           "A request has been received for the transfer of the object instance, but this action is not yet complete.",
	"status.pending_update":             "A request has been received for the update or modification of the object instance, but this action is not yet complete.",
	"status.pending_delete":             "A request has been received for the deletion or removal of the object instance, but this action is not yet complete. For domains, this might mean that the name is no longer published in DNS but has not yet been purged from the registry database.",
	"status.add_period":                 "This grace period is provided after the initial registration of the object. If the object is deleted by the client during this period, the server provides a credit to the client for the cost of the registration. This maps to the Domain Registry Grace Period Mapping for the Extensible Provisioning Protocol (EPP).",
	"status.auto_renew_period":          "This grace period is provided after an object registration period expires and is extended (renewed) automatically by the server. If the object is deleted by the client during this period, the server provides a credit to the client for the cost of the auto renewal. This maps to the Domain Registry Grace Period Mapping for the Extensible Provisioning Protocol (EPP).",
	"status.client_delete_prohibited":   "The client requested that requests to delete the object MUST be rejected. This maps to the Extensible Provisioning Protocol (EPP) Domain Name Mapping.",
	"status.client_hold":                "The client requested that the DNS delegation information MUST NOT be published for the object. This maps to the Extensible Provisioning Protocol (EPP) Domain Name Mapping.",
	"status.client_renew_prohibited":    "The client requested that requests to renew the object MUST be rejected. This maps to the Extensible Provisioning Protocol (EPP) Domain Name Mapping.",
	"status.client_transfer_prohibited": "The client requested that requests to transfer the object MUST be rejected. This maps to the Extensible Provisioning Protocol (EPP) Domain Name Mapping.",
	"status.client_update_prohibited":   "The client requested that requests to update the object (other than to remove this status) MUST be rejected. This maps to the Extensible Provisioning Protocol (EPP) Domain Name Mapping.",
	"status.pending_restore":            "An object is in the process of being restored after being in the redemption period state. This maps to the Domain Registry Grace Period Mapping for the Extensible Provisioning Protocol (EPP).",
	"status.redemption_period":          "A delete has been received, but the object has not yet been purged because an opportunity exists to restore the object and abort the deletion process. This maps to the Domain Registry Grace Period Mapping for the Extensible Provisioning Protocol (EPP).",
	"status.renew_period":               "This grace period is provided after an object registration period is explicitly extended (renewed) by the client. If the object is deleted by the client during this period, the server provides a credit to the client for the cost of the renewal. This maps to the Domain Registry Grace Period Mapping for the Extensible Provisioning Protocol (EPP).",
	"status.server_delete_prohibited":   "The server set the status so that requests to delete the object MUST be rejected. This maps to the Extensible Provisioning Protocol (EPP) Domain Name Mapping.",
	"status.server_renew_prohibited":    "The server set the status so that requests to renew the object MUST be rejected. This maps to the Extensible Provisioning Protocol (EPP) Domain Name Mapping.",
	"status.server_transfer_prohibited": "The server set the status so that requests to transfer the object MUST be rejected. This maps to the Extensible Provisioning Protocol (EPP) Domain Name Mapping.",
	"status.server_update_prohibited":   "The server set the status so that requests to update the object (other than to remove this status) MUST be rejected. This maps to the Extensible Provisioning Protocol (EPP) Domain Name Mapping.",
	"status.server_hold":                "The server set the status so that DNS delegation information MUST NOT be published for the object. This maps to the Extensible Provisioning Protocol (EPP) Domain Name Mapping.",
	"status.transfer_period":            "This grace period is provided after the successful transfer of object registration sponsorship from one client to another client. If the object is deleted by the client during this period, the server provides a credit to the client for the cost of the transfer. This maps to the Domain Registry Grace Period Mapping for the Extensible Provisioning Protocol (EPP).",
	"status.administrative":             "The object instance has been allocated administratively (i.e., not for use by the recipient in their own right in operational networks).",
	"status.reserved":                   "The object instance has been allocated to an IANA special-purpose address registry.",

	// ─── Errors ───────────────────────────────────────────────────────────────
	"error.empty_query":       "Please enter a domain name, an IP address or an ASN (e.g. example.com, 8.8.8.8, AS15169)",
	"error.invalid_domain":    "Please enter a valid domain name (e.g. example.com)",
	"error.invalid_asn":       "Invalid AS number: %s",
	"error.rate_limit":        "too many requests, please try again in a minute",
	"error.internal":          "Internal error",
	"error.missing_query":     "missing 'query' parameter (domain, IP or ASN)",
	"error.rdap_whois_failed": "RDAP is not available for .%s, and WHOIS failed: %v",
}

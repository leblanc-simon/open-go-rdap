package i18n

var it = Translations{
	// ─── Index page ───────────────────────────────────────────────────────────
	"index.subtitle":       "Interroga il Registration Data Access Protocol",
	"index.label":          "Dominio, indirizzo IP o ASN",
	"index.placeholder":    "esempio.it / 8.8.8.8 / AS15169",
	"index.submit":         "Cerca",
	"index.examples":       "Es.:",
	"index.resolution":     "Risoluzione",
	"index.step1":          "Rilevamento automatico del tipo di query (dominio, IPv4, IPv6, ASN)",
	"index.step2":          "Caricamento del bootstrap IANA (<code>dns.json</code>, <code>ipv4.json</code>, <code>ipv6.json</code>, <code>asn.json</code>) per trovare il server RDAP",
	"index.step3":          "Query RDAP diretta al registro + seguimento del link referral (domini)",
	"index.step4":          "Se il TLD non è presente nel bootstrap → fallback WHOIS (porta TCP 43) con seguimento referral",
	"index.bs_loaded":      "servizi caricati",
	"index.bs_published":   "pubblicato il",
	"index.bs_updated":     "aggiornato",
	"index.bs_loading":     "caricamento in corso…",
	"index.bs_fallback":    "rdap.org utilizzato come fallback",
	"index.feat_bootstrap": "IANA Bootstrap RFC 7484",
	"index.feat_types":     "Domini, IP &amp; ASN",
	"index.feat_dnssec":    "DNSSEC &amp; stati EPP",

	// ─── About page ───────────────────────────────────────────────────────────
	"about.link":           "Informazioni",
	"about.home":           "Home",
	"about.title":          "Informazioni",
	"about.tag":            "Crediti & Licenza",
	"about.subtitle":       "Uno sguardo trasparente su come è nato questo progetto",
	"about.back":           "Torna alla home",
	"about.license_title":  "Licenza",
	"about.license_full":   "Do What The Fuck You Want To Public License",
	"about.license_text":   "Questo software è rilasciato sotto licenza <strong>WTFPL</strong>. In altre parole: fateci quello che volete — usatelo, forkatelo, vendetelo, stampatelo su una maglietta. Nessun vincolo.",
	"about.license_clause": "Fate quello che cazzo volete.",
	"about.credits_title":  "Realizzato con",
	"about.credits_text":   "OpenGoRDAP è il frutto di una collaborazione tra esseri umani e assistenti IA — un piccolo esperimento su come appare il pair-programming nel 2026. Il codice sorgente è disponibile su <a href=\"https://github.com/leblanc-simon/open-go-rdap\">GitHub</a>.",
	"about.credit_claude":  "assistente IA",
	"about.credit_junie":   "assistente IA",
	"about.credit_simon":   "autore &amp; manutentore",

	// ─── Result page ──────────────────────────────────────────────────────────
	"result.back":               "Indietro",
	"result.search_placeholder": "Dominio, IP o ASN…",
	"result.error_title":        "Impossibile recuperare i dati",
	"result.rdap_server":        "Server RDAP",
	"result.whois_server":       "Server WHOIS",
	"result.rdap_unavailable":   "RDAP non disponibile",

	// IP result
	"result.ip_network":    "Rete IP",
	"result.name":          "Nome",
	"result.handle":        "Handle",
	"result.type":          "Tipo",
	"result.ip_version":    "Versione IP",
	"result.start":         "Inizio",
	"result.end":           "Fine",
	"result.country":       "Paese",
	"result.parent_handle": "Handle genitore",

	// ASN result
	"result.asn_start": "ASN inizio",
	"result.asn_end":   "ASN fine",

	// Contacts
	"result.registrant":    "Registrante",
	"result.abuse_contact": "Contatto Abuse",
	"result.admin_contact": "Contatto Admin",
	"result.tech_contact":  "Contatto Tech",
	"result.registrar":     "Registrar",
	"result.org":           "Org",
	"result.email":         "Email",
	"result.phone":         "Telefono",
	"result.address":       "Indirizzo",

	// Events
	"result.events":    "Eventi",
	"result.no_events": "Nessun evento disponibile",

	// Nameservers
	"result.nameservers":    "Nameserver",
	"result.no_nameservers": "Nessun nameserver trovato",

	// DNSSEC
	"result.dnssec_status":   "Stato",
	"result.dnssec_enabled":  "Attivato",
	"result.dnssec_disabled": "Disattivato",

	// Warnings & notices
	"result.warning":            "Avviso",
	"result.whois_notice_title": "Protocollo WHOIS utilizzato",
	"result.whois_notice_text":  "non dispone di un server RDAP nel registro bootstrap IANA",
	"result.whois_notice_info":  "Dati recuperati tramite WHOIS (porta 43). Alcune informazioni potrebbero essere assenti o formattate diversamente a seconda del registro.",

	// Raw data
	"result.raw_rdap":         "Risposta RDAP grezza (JSON)",
	"result.raw_whois":        "Risposta WHOIS grezza (testo)",
	"result.view_json":        "Visualizza in JSON (API)",
	"result.bootstrap_status": "Stato bootstrap",

	// ─── Event labels (RDAP) ──────────────────────────────────────────────────
	"event.registration":    "Registrazione",
	"event.expiration":      "Scadenza",
	"event.last_changed":    "Ultima modifica",
	"event.rdap_update":     "Aggiornamento DB RDAP",
	"event.transfer":        "Trasferimento",
	"event.locked":          "Bloccato",
	"event.unlocked":        "Sbloccato",
	"event.reregistration":  "Ri-registrazione",
	"event.reinstantiation": "Reinstanziazione",
	"event.deletion":        "Cancellazione",

	// ─── Bootstrap age ────────────────────────────────────────────────────────
	"bootstrap.not_loaded": "non caricato",
	"bootstrap.just_now":   "proprio ora",
	"bootstrap.ago":        "%s fa",

	// ─── Descrizioni degli stati (IANA RDAP) ─────────────────────────────────
	"status.validated":                  "Indica che i dati dell'istanza dell'oggetto sono stati verificati e ritenuti accurati. Questo stato si trova generalmente nelle entità per attestare la validità delle informazioni di contatto.",
	"status.renew_prohibited":           "Il rinnovo o la ri-registrazione dell'istanza dell'oggetto è vietato.",
	"status.update_prohibited":          "Gli aggiornamenti dell'istanza dell'oggetto sono vietati.",
	"status.transfer_prohibited":        "I trasferimenti della registrazione da un registrar a un altro sono vietati. Questo stato si applica normalmente ai nomi di dominio DNR.",
	"status.delete_prohibited":          "La cancellazione della registrazione dell'istanza dell'oggetto è vietata. Questo stato si applica normalmente ai nomi di dominio DNR.",
	"status.proxy":                      "La registrazione dell'istanza dell'oggetto è stata effettuata da un terzo. Questo stato è più comunemente applicato alle entità.",
	"status.private":                    "Le informazioni dell'istanza dell'oggetto non sono destinate al consumo pubblico. Questo stato è più comunemente applicato alle entità.",
	"status.removed":                    "Alcune informazioni dell'istanza dell'oggetto non sono state rese disponibili e sono state rimosse. Questo stato è più comunemente applicato alle entità.",
	"status.obscured":                   "Alcune informazioni dell'istanza dell'oggetto sono state modificate per non rivelare facilmente le informazioni reali. Questo stato è più comunemente applicato alle entità.",
	"status.associated":                 "L'istanza dell'oggetto è associata ad altre istanze di oggetti nel registro. Questo è più comunemente usato per indicare che un nameserver è associato a un dominio o che un'entità è associata a una risorsa di rete o a un dominio.",
	"status.active":                     "L'istanza dell'oggetto è in uso. Per i nomi di dominio, significa che il dominio è pubblicato nel DNS. Per le registrazioni di rete e autnum, significa che sono allocate o assegnate per l'uso in reti operative. Corrisponde allo stato «OK» dell'Extensible Provisioning Protocol (EPP).",
	"status.inactive":                   "L'istanza dell'oggetto non è in uso. Vedere «active».",
	"status.locked":                     "Non è possibile apportare modifiche all'istanza dell'oggetto, inclusa l'associazione di altre istanze di oggetti.",
	"status.pending_create":             "È stata ricevuta una richiesta di creazione dell'istanza dell'oggetto, ma questa azione non è ancora completata.",
	"status.pending_renew":              "È stata ricevuta una richiesta di rinnovo dell'istanza dell'oggetto, ma questa azione non è ancora completata.",
	"status.pending_transfer":           "È stata ricevuta una richiesta di trasferimento dell'istanza dell'oggetto, ma questa azione non è ancora completata.",
	"status.pending_update":             "È stata ricevuta una richiesta di aggiornamento o modifica dell'istanza dell'oggetto, ma questa azione non è ancora completata.",
	"status.pending_delete":             "È stata ricevuta una richiesta di cancellazione dell'istanza dell'oggetto, ma questa azione non è ancora completata. Per i domini, questo potrebbe significare che il nome non è più pubblicato nel DNS ma non è ancora stato eliminato dal database del registro.",
	"status.add_period":                 "Questo periodo di grazia è concesso dopo la registrazione iniziale dell'oggetto. Se l'oggetto viene cancellato dal client durante questo periodo, il server concede un credito per il costo della registrazione. Corrisponde al Domain Registry Grace Period Mapping per l'Extensible Provisioning Protocol (EPP).",
	"status.auto_renew_period":          "Questo periodo di grazia è concesso dopo la scadenza di un periodo di registrazione e il suo rinnovo automatico da parte del server. Se l'oggetto viene cancellato dal client durante questo periodo, il server concede un credito per il costo del rinnovo automatico. Corrisponde al Domain Registry Grace Period Mapping per l'Extensible Provisioning Protocol (EPP).",
	"status.client_delete_prohibited":   "Il client ha richiesto che le richieste di cancellazione dell'oggetto vengano rifiutate. Corrisponde al Domain Name Mapping dell'Extensible Provisioning Protocol (EPP).",
	"status.client_hold":                "Il client ha richiesto che le informazioni di delega DNS NON vengano pubblicate per l'oggetto. Corrisponde al Domain Name Mapping dell'Extensible Provisioning Protocol (EPP).",
	"status.client_renew_prohibited":    "Il client ha richiesto che le richieste di rinnovo dell'oggetto vengano rifiutate. Corrisponde al Domain Name Mapping dell'Extensible Provisioning Protocol (EPP).",
	"status.client_transfer_prohibited": "Il client ha richiesto che le richieste di trasferimento dell'oggetto vengano rifiutate. Corrisponde al Domain Name Mapping dell'Extensible Provisioning Protocol (EPP).",
	"status.client_update_prohibited":   "Il client ha richiesto che le richieste di aggiornamento dell'oggetto (diverse dalla rimozione di questo stato) vengano rifiutate. Corrisponde al Domain Name Mapping dell'Extensible Provisioning Protocol (EPP).",
	"status.pending_restore":            "Un oggetto è in fase di ripristino dopo essere stato nel periodo di riscatto. Corrisponde al Domain Registry Grace Period Mapping per l'Extensible Provisioning Protocol (EPP).",
	"status.redemption_period":          "È stata ricevuta una cancellazione, ma l'oggetto non è ancora stato eliminato definitivamente perché esiste la possibilità di ripristinarlo e annullare il processo di cancellazione. Corrisponde al Domain Registry Grace Period Mapping per l'Extensible Provisioning Protocol (EPP).",
	"status.renew_period":               "Questo periodo di grazia è concesso dopo il rinnovo esplicito di un periodo di registrazione da parte del client. Se l'oggetto viene cancellato dal client durante questo periodo, il server concede un credito per il costo del rinnovo. Corrisponde al Domain Registry Grace Period Mapping per l'Extensible Provisioning Protocol (EPP).",
	"status.server_delete_prohibited":   "Il server ha impostato questo stato affinché le richieste di cancellazione dell'oggetto vengano rifiutate. Corrisponde al Domain Name Mapping dell'Extensible Provisioning Protocol (EPP).",
	"status.server_renew_prohibited":    "Il server ha impostato questo stato affinché le richieste di rinnovo dell'oggetto vengano rifiutate. Corrisponde al Domain Name Mapping dell'Extensible Provisioning Protocol (EPP).",
	"status.server_transfer_prohibited": "Il server ha impostato questo stato affinché le richieste di trasferimento dell'oggetto vengano rifiutate. Corrisponde al Domain Name Mapping dell'Extensible Provisioning Protocol (EPP).",
	"status.server_update_prohibited":   "Il server ha impostato questo stato affinché le richieste di aggiornamento dell'oggetto (diverse dalla rimozione di questo stato) vengano rifiutate. Corrisponde al Domain Name Mapping dell'Extensible Provisioning Protocol (EPP).",
	"status.server_hold":                "Il server ha impostato questo stato affinché le informazioni di delega DNS NON vengano pubblicate per l'oggetto. Corrisponde al Domain Name Mapping dell'Extensible Provisioning Protocol (EPP).",
	"status.transfer_period":            "Questo periodo di grazia è concesso dopo il trasferimento riuscito della gestione della registrazione da un client a un altro. Se l'oggetto viene cancellato dal client durante questo periodo, il server concede un credito per il costo del trasferimento. Corrisponde al Domain Registry Grace Period Mapping per l'Extensible Provisioning Protocol (EPP).",
	"status.administrative":             "L'istanza dell'oggetto è stata allocata amministrativamente (cioè non destinata all'uso da parte del beneficiario nelle proprie reti operative).",
	"status.reserved":                   "L'istanza dell'oggetto è stata allocata a un registro di indirizzi speciali IANA.",

	// ─── Errors ───────────────────────────────────────────────────────────────
	"error.empty_query":       "Inserire un nome di dominio, un indirizzo IP o un ASN (es. esempio.it, 8.8.8.8, AS15169)",
	"error.invalid_domain":    "Inserire un nome di dominio valido (es. esempio.it)",
	"error.invalid_asn":       "Numero AS non valido: %s",
	"error.rate_limit":        "troppe richieste, riprovare tra un minuto",
	"error.internal":          "Errore interno",
	"error.missing_query":     "parametro 'query' mancante (dominio, IP o ASN)",
	"error.rdap_whois_failed": "RDAP non disponibile per .%s, e WHOIS non riuscito: %v",
}

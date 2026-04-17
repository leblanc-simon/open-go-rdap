package i18n

var es = Translations{
	// ─── Index page ───────────────────────────────────────────────────────────
	"index.subtitle":       "Consulta el Registration Data Access Protocol",
	"index.label":          "Dominio, dirección IP o ASN",
	"index.placeholder":    "ejemplo.com / 8.8.8.8 / AS15169",
	"index.submit":         "Buscar",
	"index.examples":       "Ej.:",
	"index.resolution":     "Resolución",
	"index.step1":          "Detección automática del tipo de consulta (dominio, IPv4, IPv6, ASN)",
	"index.step2":          "Carga del bootstrap IANA (<code>dns.json</code>, <code>ipv4.json</code>, <code>ipv6.json</code>, <code>asn.json</code>) para encontrar el servidor RDAP",
	"index.step3":          "Consulta RDAP directa al registro + seguimiento del enlace referral (dominios)",
	"index.step4":          "Si el TLD no está en el bootstrap → fallback WHOIS (puerto TCP 43) con seguimiento de referral",
	"index.bs_loaded":      "servicios cargados",
	"index.bs_published":   "publicado el",
	"index.bs_updated":     "actualizado",
	"index.bs_loading":     "cargando…",
	"index.bs_fallback":    "rdap.org utilizado como fallback",
	"index.feat_bootstrap": "IANA Bootstrap RFC 7484",
	"index.feat_types":     "Dominios, IP &amp; ASN",
	"index.feat_dnssec":    "DNSSEC &amp; estados EPP",

	// ─── About page ───────────────────────────────────────────────────────────
	"about.link":           "Acerca de",
	"about.home":           "Inicio",
	"about.title":          "Acerca de",
	"about.tag":            "Créditos & Licencia",
	"about.subtitle":       "Una mirada transparente a cómo nació este proyecto",
	"about.back":           "Volver al inicio",
	"about.license_title":  "Licencia",
	"about.license_full":   "Do What The Fuck You Want To Public License",
	"about.license_text":   "Este software se distribuye bajo licencia <strong>WTFPL</strong>. En otras palabras: haz con él lo que quieras — úsalo, bifúrcalo, véndelo, estámpalo en una camiseta. Sin condiciones.",
	"about.license_clause": "Haz lo que te dé la gana, joder.",
	"about.credits_title":  "Hecho con",
	"about.credits_text":   "OpenGoRDAP es el resultado de una colaboración entre humanos y asistentes IA — un pequeño experimento sobre cómo se ve la programación en parejas en 2026. El código fuente está disponible en <a href=\"https://github.com/leblanc-simon/open-go-rdap\">GitHub</a>.",
	"about.credit_claude":  "asistente IA",
	"about.credit_junie":   "asistente IA",
	"about.credit_simon":   "autor &amp; mantenedor",

	// ─── Result page ──────────────────────────────────────────────────────────
	"result.back":               "Volver",
	"result.search_placeholder": "Dominio, IP o ASN…",
	"result.error_title":        "No se pudieron recuperar los datos",
	"result.rdap_server":        "Servidor RDAP",
	"result.whois_server":       "Servidor WHOIS",
	"result.rdap_unavailable":   "RDAP no disponible",

	// IP result
	"result.ip_network":    "Red IP",
	"result.name":          "Nombre",
	"result.handle":        "Handle",
	"result.type":          "Tipo",
	"result.ip_version":    "Versión IP",
	"result.start":         "Inicio",
	"result.end":           "Fin",
	"result.country":       "País",
	"result.parent_handle": "Handle padre",

	// ASN result
	"result.asn_start": "ASN inicio",
	"result.asn_end":   "ASN fin",

	// Contacts
	"result.registrant":    "Registrante",
	"result.abuse_contact": "Contacto Abuse",
	"result.admin_contact": "Contacto Admin",
	"result.tech_contact":  "Contacto Tech",
	"result.registrar":     "Registrar",
	"result.org":           "Org",
	"result.email":         "Email",
	"result.phone":         "Teléfono",
	"result.address":       "Dirección",

	// Events
	"result.events":    "Eventos",
	"result.no_events": "No hay eventos disponibles",

	// Nameservers
	"result.nameservers":    "Servidores de nombres",
	"result.no_nameservers": "No se encontraron nameservers",

	// DNSSEC
	"result.dnssec_status":   "Estado",
	"result.dnssec_enabled":  "Activado",
	"result.dnssec_disabled": "Desactivado",

	// Warnings & notices
	"result.warning":            "Advertencia",
	"result.whois_notice_title": "Protocolo WHOIS utilizado",
	"result.whois_notice_text":  "no dispone de un servidor RDAP en el registro bootstrap IANA",
	"result.whois_notice_info":  "Datos recuperados mediante WHOIS (puerto 43). Parte de la información puede estar ausente o tener un formato diferente según el registro.",

	// Raw data
	"result.raw_rdap":         "Respuesta RDAP sin procesar (JSON)",
	"result.raw_whois":        "Respuesta WHOIS sin procesar (texto)",
	"result.view_json":        "Ver en JSON (API)",
	"result.bootstrap_status": "Estado del bootstrap",

	// ─── Event labels (RDAP) ──────────────────────────────────────────────────
	"event.registration":    "Registro",
	"event.expiration":      "Expiración",
	"event.last_changed":    "Última modificación",
	"event.rdap_update":     "Actualización BD RDAP",
	"event.transfer":        "Transferencia",
	"event.locked":          "Bloqueado",
	"event.unlocked":        "Desbloqueado",
	"event.reregistration":  "Re-registro",
	"event.reinstantiation": "Reinstanciación",
	"event.deletion":        "Eliminación",

	// ─── Bootstrap age ────────────────────────────────────────────────────────
	"bootstrap.not_loaded": "no cargado",
	"bootstrap.just_now":   "justo ahora",
	"bootstrap.ago":        "hace %s",

	// ─── Descripciones de estados (IANA RDAP) ────────────────────────────────
	"status.validated":                  "Indica que los datos de la instancia del objeto han sido verificados y considerados exactos. Este estado se encuentra generalmente en entidades para atestiguar la validez de la información de contacto.",
	"status.renew_prohibited":           "La renovación o el re-registro de la instancia del objeto está prohibido.",
	"status.update_prohibited":          "Las actualizaciones de la instancia del objeto están prohibidas.",
	"status.transfer_prohibited":        "Las transferencias del registro de un registrador a otro están prohibidas. Este estado se aplica normalmente a los nombres de dominio DNR.",
	"status.delete_prohibited":          "La eliminación del registro de la instancia del objeto está prohibida. Este estado se aplica normalmente a los nombres de dominio DNR.",
	"status.proxy":                      "El registro de la instancia del objeto ha sido realizado por un tercero. Este estado se aplica más comúnmente a las entidades.",
	"status.private":                    "La información de la instancia del objeto no está destinada al consumo público. Este estado se aplica más comúnmente a las entidades.",
	"status.removed":                    "Parte de la información de la instancia del objeto no se ha puesto a disposición y ha sido eliminada. Este estado se aplica más comúnmente a las entidades.",
	"status.obscured":                   "Parte de la información de la instancia del objeto ha sido modificada para no revelar fácilmente la información real. Este estado se aplica más comúnmente a las entidades.",
	"status.associated":                 "La instancia del objeto está asociada con otras instancias de objetos en el registro. Se utiliza más comúnmente para indicar que un nameserver está asociado a un dominio o que una entidad está asociada a un recurso de red o dominio.",
	"status.active":                     "La instancia del objeto está en uso. Para los nombres de dominio, significa que el dominio está publicado en el DNS. Para los registros de red y autnum, significa que están asignados para su uso en redes operativas. Corresponde al estado «OK» del Extensible Provisioning Protocol (EPP).",
	"status.inactive":                   "La instancia del objeto no está en uso. Véase «active».",
	"status.locked":                     "No se pueden realizar cambios en la instancia del objeto, incluida la asociación de otras instancias de objetos.",
	"status.pending_create":             "Se ha recibido una solicitud de creación de la instancia del objeto, pero esta acción aún no se ha completado.",
	"status.pending_renew":              "Se ha recibido una solicitud de renovación de la instancia del objeto, pero esta acción aún no se ha completado.",
	"status.pending_transfer":           "Se ha recibido una solicitud de transferencia de la instancia del objeto, pero esta acción aún no se ha completado.",
	"status.pending_update":             "Se ha recibido una solicitud de actualización o modificación de la instancia del objeto, pero esta acción aún no se ha completado.",
	"status.pending_delete":             "Se ha recibido una solicitud de eliminación de la instancia del objeto, pero esta acción aún no se ha completado. Para los dominios, esto puede significar que el nombre ya no se publica en el DNS pero aún no se ha purgado de la base de datos del registro.",
	"status.add_period":                 "Este período de gracia se concede después del registro inicial del objeto. Si el objeto es eliminado por el cliente durante este período, el servidor concede un crédito por el costo del registro. Corresponde al Domain Registry Grace Period Mapping para el Extensible Provisioning Protocol (EPP).",
	"status.auto_renew_period":          "Este período de gracia se concede después de que un período de registro expire y sea renovado automáticamente por el servidor. Si el objeto es eliminado por el cliente durante este período, el servidor concede un crédito por el costo de la renovación automática. Corresponde al Domain Registry Grace Period Mapping para el Extensible Provisioning Protocol (EPP).",
	"status.client_delete_prohibited":   "El cliente ha solicitado que las solicitudes de eliminación del objeto sean rechazadas. Corresponde al Domain Name Mapping del Extensible Provisioning Protocol (EPP).",
	"status.client_hold":                "El cliente ha solicitado que la información de delegación DNS NO se publique para el objeto. Corresponde al Domain Name Mapping del Extensible Provisioning Protocol (EPP).",
	"status.client_renew_prohibited":    "El cliente ha solicitado que las solicitudes de renovación del objeto sean rechazadas. Corresponde al Domain Name Mapping del Extensible Provisioning Protocol (EPP).",
	"status.client_transfer_prohibited": "El cliente ha solicitado que las solicitudes de transferencia del objeto sean rechazadas. Corresponde al Domain Name Mapping del Extensible Provisioning Protocol (EPP).",
	"status.client_update_prohibited":   "El cliente ha solicitado que las solicitudes de actualización del objeto (excepto la eliminación de este estado) sean rechazadas. Corresponde al Domain Name Mapping del Extensible Provisioning Protocol (EPP).",
	"status.pending_restore":            "Un objeto está en proceso de restauración después de haber estado en el período de redención. Corresponde al Domain Registry Grace Period Mapping para el Extensible Provisioning Protocol (EPP).",
	"status.redemption_period":          "Se ha recibido una eliminación, pero el objeto aún no ha sido purgado porque existe la posibilidad de restaurarlo y cancelar el proceso de eliminación. Corresponde al Domain Registry Grace Period Mapping para el Extensible Provisioning Protocol (EPP).",
	"status.renew_period":               "Este período de gracia se concede después de la renovación explícita de un período de registro por parte del cliente. Si el objeto es eliminado por el cliente durante este período, el servidor concede un crédito por el costo de la renovación. Corresponde al Domain Registry Grace Period Mapping para el Extensible Provisioning Protocol (EPP).",
	"status.server_delete_prohibited":   "El servidor ha establecido este estado para que las solicitudes de eliminación del objeto sean rechazadas. Corresponde al Domain Name Mapping del Extensible Provisioning Protocol (EPP).",
	"status.server_renew_prohibited":    "El servidor ha establecido este estado para que las solicitudes de renovación del objeto sean rechazadas. Corresponde al Domain Name Mapping del Extensible Provisioning Protocol (EPP).",
	"status.server_transfer_prohibited": "El servidor ha establecido este estado para que las solicitudes de transferencia del objeto sean rechazadas. Corresponde al Domain Name Mapping del Extensible Provisioning Protocol (EPP).",
	"status.server_update_prohibited":   "El servidor ha establecido este estado para que las solicitudes de actualización del objeto (excepto la eliminación de este estado) sean rechazadas. Corresponde al Domain Name Mapping del Extensible Provisioning Protocol (EPP).",
	"status.server_hold":                "El servidor ha establecido este estado para que la información de delegación DNS NO se publique para el objeto. Corresponde al Domain Name Mapping del Extensible Provisioning Protocol (EPP).",
	"status.transfer_period":            "Este período de gracia se concede después de la transferencia exitosa del patrocinio de registro de un cliente a otro. Si el objeto es eliminado por el cliente durante este período, el servidor concede un crédito por el costo de la transferencia. Corresponde al Domain Registry Grace Period Mapping para el Extensible Provisioning Protocol (EPP).",
	"status.administrative":             "La instancia del objeto ha sido asignada administrativamente (es decir, no destinada al uso por parte del beneficiario en sus propias redes operativas).",
	"status.reserved":                   "La instancia del objeto ha sido asignada a un registro de direcciones de uso especial de IANA.",

	// ─── Errors ───────────────────────────────────────────────────────────────
	"error.empty_query":       "Introduzca un nombre de dominio, una dirección IP o un ASN (ej. ejemplo.com, 8.8.8.8, AS15169)",
	"error.invalid_domain":    "Introduzca un nombre de dominio válido (ej. ejemplo.com)",
	"error.invalid_asn":       "Número de AS no válido: %s",
	"error.rate_limit":        "demasiadas solicitudes, inténtelo de nuevo en un minuto",
	"error.internal":          "Error interno",
	"error.missing_query":     "falta el parámetro 'query' (dominio, IP o ASN)",
	"error.rdap_whois_failed": "RDAP no disponible para .%s, y WHOIS ha fallado: %v",
}

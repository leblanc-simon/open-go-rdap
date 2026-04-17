package i18n

var fr = Translations{
	// ─── Index page ───────────────────────────────────────────────────────────
	"index.subtitle":       "Interrogez le protocole d'accès aux données d'enregistrement",
	"index.label":          "Domaine, adresse IP ou ASN",
	"index.placeholder":    "exemple.com / 8.8.8.8 / AS15169",
	"index.submit":         "Rechercher",
	"index.examples":       "Ex :",
	"index.resolution":     "Résolution",
	"index.step1":          "Détection automatique du type de requête (domaine, IPv4, IPv6, ASN)",
	"index.step2":          "Chargement du bootstrap IANA (<code>dns.json</code>, <code>ipv4.json</code>, <code>ipv6.json</code>, <code>asn.json</code>) pour trouver le serveur RDAP",
	"index.step3":          "Requête RDAP directe sur le registre + suivi du lien referral (domaines)",
	"index.step4":          "Si le TLD est absent du bootstrap → fallback WHOIS (TCP port 43) avec suivi de referral",
	"index.bs_loaded":      "services chargés",
	"index.bs_published":   "publié le",
	"index.bs_updated":     "mis à jour",
	"index.bs_loading":     "en cours de chargement…",
	"index.bs_fallback":    "rdap.org utilisé en fallback",
	"index.feat_bootstrap": "Bootstrap IANA RFC 7484",
	"index.feat_types":     "Domaines, IP &amp; ASN",
	"index.feat_dnssec":    "DNSSEC &amp; statuts EPP",

	// ─── About page ───────────────────────────────────────────────────────────
	"about.link":           "À propos",
	"about.home":           "Accueil",
	"about.title":          "À propos",
	"about.tag":            "Crédits & Licence",
	"about.subtitle":       "Regard transparent sur la naissance de ce projet",
	"about.back":           "Retour à l'accueil",
	"about.license_title":  "Licence",
	"about.license_full":   "Do What The Fuck You Want To Public License",
	"about.license_text":   "Ce logiciel est distribué sous licence <strong>WTFPL</strong>. Autrement dit : faites-en ce que vous voulez — utilisez-le, forkez-le, vendez-le, imprimez-le sur un t-shirt. Aucune contrainte.",
	"about.license_clause": "Faites-en ce que vous voulez, bordel.",
	"about.credits_title":  "Conçu avec",
	"about.credits_text":   "OpenGoRDAP est né d'une collaboration entre humains et assistants IA — une petite expérimentation du pair-programming à l'heure de 2026. Le code source est disponible sur <a href=\"https://github.com/leblanc-simon/open-go-rdap\">GitHub</a>.",
	"about.credit_claude":  "assistant IA",
	"about.credit_junie":   "assistant IA",
	"about.credit_simon":   "auteur & mainteneur",

	// ─── Result page ──────────────────────────────────────────────────────────
	"result.back":               "Retour",
	"result.search_placeholder": "Domaine, IP ou ASN…",
	"result.error_title":        "Impossible de récupérer les données",
	"result.rdap_server":        "Serveur RDAP",
	"result.whois_server":       "Serveur WHOIS",
	"result.rdap_unavailable":   "RDAP indisponible",

	// IP result
	"result.ip_network":    "Réseau IP",
	"result.name":          "Nom",
	"result.handle":        "Handle",
	"result.type":          "Type",
	"result.ip_version":    "Version IP",
	"result.start":         "Début",
	"result.end":           "Fin",
	"result.country":       "Pays",
	"result.parent_handle": "Handle parent",

	// ASN result
	"result.asn_start": "ASN début",
	"result.asn_end":   "ASN fin",

	// Contacts
	"result.registrant":    "Registrant",
	"result.abuse_contact": "Contact Abuse",
	"result.admin_contact": "Contact Admin",
	"result.tech_contact":  "Contact Tech",
	"result.registrar":     "Registrar",
	"result.org":           "Org",
	"result.email":         "Email",
	"result.phone":         "Tél",
	"result.address":       "Adresse",

	// Events
	"result.events":    "Événements",
	"result.no_events": "Aucun événement disponible",

	// Nameservers
	"result.nameservers":    "Serveurs de noms",
	"result.no_nameservers": "Aucun nameserver trouvé",

	// DNSSEC
	"result.dnssec_status":   "Statut",
	"result.dnssec_enabled":  "Activé",
	"result.dnssec_disabled": "Désactivé",

	// Warnings & notices
	"result.warning":            "Avertissement",
	"result.whois_notice_title": "Protocole WHOIS utilisé",
	"result.whois_notice_text":  "ne dispose pas de serveur RDAP dans le registre bootstrap IANA",
	"result.whois_notice_info":  "Données récupérées via WHOIS (port 43). Certaines informations peuvent être absentes ou formatées différemment selon le registre.",

	// Raw data
	"result.raw_rdap":         "Réponse RDAP brute (JSON)",
	"result.raw_whois":        "Réponse WHOIS brute (texte)",
	"result.view_json":        "Voir en JSON (API)",
	"result.bootstrap_status": "État bootstrap",

	// ─── Event labels (RDAP) ──────────────────────────────────────────────────
	"event.registration":    "Enregistrement",
	"event.expiration":      "Expiration",
	"event.last_changed":    "Dernière modification",
	"event.rdap_update":     "Màj base RDAP",
	"event.transfer":        "Transfert",
	"event.locked":          "Verrouillé",
	"event.unlocked":        "Déverrouillé",
	"event.reregistration":  "Ré-enregistrement",
	"event.reinstantiation": "Réinstanciation",
	"event.deletion":        "Suppression",

	// ─── Bootstrap age ────────────────────────────────────────────────────────
	"bootstrap.not_loaded": "non chargé",
	"bootstrap.just_now":   "à l'instant",
	"bootstrap.ago":        "il y a %s",

	// ─── Descriptions de statuts (IANA RDAP) ─────────────────────────────────
	"status.validated":                  "Indique que les données de l'instance d'objet ont été vérifiées et jugées exactes. Ce statut se retrouve généralement sur les entités pour attester la validité des informations de contact.",
	"status.renew_prohibited":           "Le renouvellement ou le réenregistrement de l'instance d'objet est interdit.",
	"status.update_prohibited":          "Les mises à jour de l'instance d'objet sont interdites.",
	"status.transfer_prohibited":        "Les transferts de l'enregistrement d'un registraire à un autre sont interdits. Ce statut s'applique normalement aux noms de domaine DNR.",
	"status.delete_prohibited":          "La suppression de l'enregistrement de l'instance d'objet est interdite. Ce statut s'applique normalement aux noms de domaine DNR.",
	"status.proxy":                      "L'enregistrement de l'instance d'objet a été effectué par un tiers. Ce statut est le plus souvent appliqué aux entités.",
	"status.private":                    "Les informations de l'instance d'objet ne sont pas destinées à être rendues publiques. Ce statut est le plus souvent appliqué aux entités.",
	"status.removed":                    "Certaines informations de l'instance d'objet n'ont pas été rendues disponibles et ont été supprimées. Ce statut est le plus souvent appliqué aux entités.",
	"status.obscured":                   "Certaines informations de l'instance d'objet ont été modifiées afin de ne pas révéler facilement les informations réelles. Ce statut est le plus souvent appliqué aux entités.",
	"status.associated":                 "L'instance d'objet est associée à d'autres instances d'objets dans le registre. Ce statut est le plus souvent utilisé pour indiquer qu'un serveur de noms est associé à un domaine ou qu'une entité est associée à une ressource réseau ou un domaine.",
	"status.active":                     "L'instance d'objet est en cours d'utilisation. Pour les noms de domaine, cela signifie que le domaine est publié dans le DNS. Pour les enregistrements réseau et autnum, cela signifie qu'ils sont alloués ou assignés pour une utilisation dans des réseaux opérationnels. Correspond au statut « OK » du protocole EPP.",
	"status.inactive":                   "L'instance d'objet n'est pas en cours d'utilisation. Voir « active ».",
	"status.locked":                     "Aucune modification ne peut être apportée à l'instance d'objet, y compris l'association d'autres instances d'objets.",
	"status.pending_create":             "Une demande de création de l'instance d'objet a été reçue, mais cette action n'est pas encore terminée.",
	"status.pending_renew":              "Une demande de renouvellement de l'instance d'objet a été reçue, mais cette action n'est pas encore terminée.",
	"status.pending_transfer":           "Une demande de transfert de l'instance d'objet a été reçue, mais cette action n'est pas encore terminée.",
	"status.pending_update":             "Une demande de mise à jour ou de modification de l'instance d'objet a été reçue, mais cette action n'est pas encore terminée.",
	"status.pending_delete":             "Une demande de suppression de l'instance d'objet a été reçue, mais cette action n'est pas encore terminée. Pour les domaines, cela peut signifier que le nom n'est plus publié dans le DNS mais n'a pas encore été purgé de la base de données du registre.",
	"status.add_period":                 "Cette période de grâce est accordée après l'enregistrement initial de l'objet. Si l'objet est supprimé par le client pendant cette période, le serveur accorde un crédit au client pour le coût de l'enregistrement. Correspond au Domain Registry Grace Period Mapping pour le protocole EPP.",
	"status.auto_renew_period":          "Cette période de grâce est accordée après l'expiration d'une période d'enregistrement et son renouvellement automatique par le serveur. Si l'objet est supprimé par le client pendant cette période, le serveur accorde un crédit pour le coût du renouvellement automatique. Correspond au Domain Registry Grace Period Mapping pour le protocole EPP.",
	"status.client_delete_prohibited":   "Le client a demandé que les requêtes de suppression de l'objet soient rejetées. Correspond au Domain Name Mapping du protocole EPP.",
	"status.client_hold":                "Le client a demandé que les informations de délégation DNS ne soient PAS publiées pour l'objet. Correspond au Domain Name Mapping du protocole EPP.",
	"status.client_renew_prohibited":    "Le client a demandé que les requêtes de renouvellement de l'objet soient rejetées. Correspond au Domain Name Mapping du protocole EPP.",
	"status.client_transfer_prohibited": "Le client a demandé que les requêtes de transfert de l'objet soient rejetées. Correspond au Domain Name Mapping du protocole EPP.",
	"status.client_update_prohibited":   "Le client a demandé que les requêtes de mise à jour de l'objet (autres que la suppression de ce statut) soient rejetées. Correspond au Domain Name Mapping du protocole EPP.",
	"status.pending_restore":            "Un objet est en cours de restauration après avoir été en période de rédemption. Correspond au Domain Registry Grace Period Mapping pour le protocole EPP.",
	"status.redemption_period":          "Une suppression a été reçue, mais l'objet n'a pas encore été purgé car il existe une possibilité de restaurer l'objet et d'annuler le processus de suppression. Correspond au Domain Registry Grace Period Mapping pour le protocole EPP.",
	"status.renew_period":               "Cette période de grâce est accordée après le renouvellement explicite d'une période d'enregistrement par le client. Si l'objet est supprimé par le client pendant cette période, le serveur accorde un crédit pour le coût du renouvellement. Correspond au Domain Registry Grace Period Mapping pour le protocole EPP.",
	"status.server_delete_prohibited":   "Le serveur a défini ce statut pour que les requêtes de suppression de l'objet soient rejetées. Correspond au Domain Name Mapping du protocole EPP.",
	"status.server_renew_prohibited":    "Le serveur a défini ce statut pour que les requêtes de renouvellement de l'objet soient rejetées. Correspond au Domain Name Mapping du protocole EPP.",
	"status.server_transfer_prohibited": "Le serveur a défini ce statut pour que les requêtes de transfert de l'objet soient rejetées. Correspond au Domain Name Mapping du protocole EPP.",
	"status.server_update_prohibited":   "Le serveur a défini ce statut pour que les requêtes de mise à jour de l'objet (autres que la suppression de ce statut) soient rejetées. Correspond au Domain Name Mapping du protocole EPP.",
	"status.server_hold":                "Le serveur a défini ce statut pour que les informations de délégation DNS ne soient PAS publiées pour l'objet. Correspond au Domain Name Mapping du protocole EPP.",
	"status.transfer_period":            "Cette période de grâce est accordée après le transfert réussi du parrainage d'enregistrement d'un client à un autre. Si l'objet est supprimé par le client pendant cette période, le serveur accorde un crédit pour le coût du transfert. Correspond au Domain Registry Grace Period Mapping pour le protocole EPP.",
	"status.administrative":             "L'instance d'objet a été allouée administrativement (c.-à-d. non destinée à être utilisée par le bénéficiaire dans ses propres réseaux opérationnels).",
	"status.reserved":                   "L'instance d'objet a été allouée à un registre d'adresses à usage spécial de l'IANA.",

	// ─── Errors ───────────────────────────────────────────────────────────────
	"error.empty_query":       "Veuillez entrer un nom de domaine, une adresse IP ou un ASN (ex : exemple.com, 8.8.8.8, AS15169)",
	"error.invalid_domain":    "Veuillez entrer un nom de domaine valide (ex : exemple.com)",
	"error.invalid_asn":       "Numéro d'AS invalide : %s",
	"error.rate_limit":        "trop de requêtes, réessayez dans une minute",
	"error.internal":          "Erreur interne",
	"error.missing_query":     "paramètre 'query' manquant (domaine, IP ou ASN)",
	"error.rdap_whois_failed": "RDAP non disponible pour .%s, et WHOIS a échoué : %v",
}

import {Link} from '@/i18n/navigation';
import styles from './PremierSubsite.module.css';

const pageCopy = {
    en: {
        badge: 'Premier Goal Blueprint',
        title: 'Enterprise fan/social hub with commerce and streaming on your own stack',
        lead: 'This subsite explains how the repository already combines live streams, social feed, messaging, comments, marketplace, payments and enterprise modules into one scalable architecture.',
        questions: [
            'Do you need enterprise-grade architecture?',
            'Do you want to launch your own classified marketplace?',
            'Do you need Facebook-style social plus Twitch-style live streaming?',
            'Do you want to avoid AWS/S3 lock-in and run your own APIs?'
        ],
        ctaDocs: 'Open API docs',
        ctaSell: 'Open operator guide',
        ctaStreams: 'Open streams',
        examplesTitle: 'Example services you can build',
        examplesIntro: 'Use the same core to launch focused products instead of rebuilding from zero.',
        examples: [
            {
                title: 'Club fan platform',
                text: 'Official team hub with memberships, match updates, streams, comments, and direct fan communication.'
            },
            {
                title: 'Creator streaming marketplace',
                text: 'Live video + paid content + product drops + community posts in one owned product.'
            },
            {
                title: 'Local classified + social commerce',
                text: 'Listings, chat, offers, orders and social trust signals for city or niche communities.'
            },
            {
                title: 'Event and ticket ecosystem',
                text: 'Games, ticketing, live coverage, sponsor offers and merchant storefronts on one platform.'
            }
        ],
        servicesTitle: 'Services already inside this repository',
        servicesIntro: 'The codebase is split into clear domains so each team (or agent) can work independently.',
        architectureTitle: 'Architecture overview',
        architectureIntro: 'The stack follows a service-per-domain model with generated contracts and operational modules.',
        valueTitle: 'Value and cost control',
        valuePoints: [
            'No required AWS dependency: run in your own infra or any cloud.',
            'Use S3-compatible storage (for example MinIO/Ceph) instead of locked vendor buckets.',
            'Own your API gateway, data, auth and scaling model.',
            'Ship social + commerce + streaming together instead of paying for multiple SaaS silos.'
        ],
        agentsTitle: 'Optimized for Codex, Claude Code and Cursor agents',
        agentsPoints: [
            'Domain folders map directly to business capabilities, so agent tasks are easy to scope.',
            'Protobuf and generated clients reduce ambiguity between services.',
            'Frontend routes are modular and can be extended with isolated subsites like this one.',
            'Documentation files in modules speed up autonomous refactors and validation.'
        ],
        docsTitle: 'Documentation and entry points',
        docsIntro: 'Use these paths to onboard teams and agents quickly.',
        rolloutTitle: 'Suggested rollout order',
        rolloutSteps: [
            'Start with core fan loop: feed, posts, comments, messaging, notifications.',
            'Activate commerce: products, offers, baskets, ordering, payments, shipping.',
            'Enable streaming and highlights with moderation and analytics.',
            'Connect enterprise modules (ERP/SAP/merchant/managers) for operations.',
            'Scale with scheduler, metrics, search and vectors for discovery and AI layers.'
        ],
        finalNote: 'Clear statement: this repository is production-oriented and structured for agent-assisted development, not only manual coding.'
    },
    de: {
        badge: 'Premier Goal Blueprint',
        title: 'Enterprise Fan/Social Hub mit Commerce und Streaming auf eigenem Stack',
        lead: 'Diese Unterseite zeigt, wie das Repository Live-Streams, Social Feed, Messaging, Kommentare, Marketplace, Payments und Enterprise-Module in einer skalierbaren Architektur verbindet.',
        questions: [
            'Brauchst du eine Enterprise-Architektur?',
            'Willst du einen eigenen Classified Marketplace bauen?',
            'Brauchst du Facebook-ähnliches Social plus Twitch-ähnliches Live-Streaming?',
            'Willst du AWS/S3-Lock-in vermeiden und APIs selbst betreiben?'
        ],
        ctaDocs: 'API-Doku öffnen',
        ctaSell: 'Operator-Guide öffnen',
        ctaStreams: 'Streams öffnen',
        examplesTitle: 'Beispiel-Services mit diesem Repo',
        examplesIntro: 'Nutze denselben Kern für mehrere Produkte statt jedes Mal neu zu starten.',
        examples: [
            {
                title: 'Club-Fan-Plattform',
                text: 'Offizieller Team-Hub mit Mitgliedschaften, Match-Updates, Streams, Kommentaren und direkter Fan-Kommunikation.'
            },
            {
                title: 'Creator-Streaming-Marketplace',
                text: 'Live-Video + Paid Content + Product Drops + Community-Posts in einem eigenen Produkt.'
            },
            {
                title: 'Lokale Classified + Social Commerce',
                text: 'Listings, Chat, Offers, Orders und Social Trust Signale für lokale oder Nischen-Communities.'
            },
            {
                title: 'Event- und Ticket-Ökosystem',
                text: 'Spiele, Ticketing, Live-Coverage, Sponsor-Angebote und Merchant-Stores in einer Plattform.'
            }
        ],
        servicesTitle: 'Services, die bereits im Repository enthalten sind',
        servicesIntro: 'Die Codebase ist in klare Domänen getrennt, sodass Teams (oder Agents) unabhängig arbeiten können.',
        architectureTitle: 'Architekturüberblick',
        architectureIntro: 'Der Stack folgt einem Service-pro-Domäne Modell mit generierten Verträgen und Operations-Modulen.',
        valueTitle: 'Wert und Kostenkontrolle',
        valuePoints: [
            'Keine Pflicht zu AWS: Betrieb auf eigener Infrastruktur oder beliebiger Cloud.',
            'S3-kompatiblen Storage (z.B. MinIO/Ceph) statt Vendor-Lock-in nutzen.',
            'API-Gateway, Daten, Auth und Skalierungsmodell selbst kontrollieren.',
            'Social + Commerce + Streaming in einer Plattform statt mehrere SaaS-Silos bezahlen.'
        ],
        agentsTitle: 'Optimiert für Codex, Claude Code und Cursor Agents',
        agentsPoints: [
            'Domänenordner entsprechen Business-Funktionen und sind leicht delegierbar.',
            'Protobuf + generierte Clients reduzieren Unklarheit zwischen Services.',
            'Modulare Frontend-Routen erlauben isolierte Erweiterungen wie diese Subsite.',
            'Dokumentationsdateien in den Modulen beschleunigen autonome Refactors und Validierung.'
        ],
        docsTitle: 'Dokumentation und Einstiegspunkte',
        docsIntro: 'Diese Pfade helfen beim schnellen Onboarding von Teams und Agents.',
        rolloutTitle: 'Empfohlene Rollout-Reihenfolge',
        rolloutSteps: [
            'Mit dem Fan-Loop starten: Feed, Posts, Kommentare, Messaging, Notifications.',
            'Commerce aktivieren: Products, Offers, Baskets, Ordering, Payments, Shipping.',
            'Streaming und Highlights mit Moderation und Analytics einschalten.',
            'Enterprise-Module (ERP/SAP/Merchant/Managers) für den Betrieb anbinden.',
            'Mit Scheduler, Metrics, Search und Vectors für Discovery/AI skalieren.'
        ],
        finalNote: 'Klare Aussage: Dieses Repository ist produktionsnah und für agentenunterstützte Entwicklung strukturiert.'
    },
    pl: {
        badge: 'Premier Goal Blueprint',
        title: 'Enterprise fan/social hub z commerce i streamingiem na własnym stacku',
        lead: 'Ta podstrona pokazuje, jak repozytorium łączy live streamy, social feed, wiadomości, komentarze, marketplace, płatności i moduły enterprise w jednej skalowalnej architekturze.',
        questions: [
            'Potrzebujesz architektury klasy enterprise?',
            'Chcesz uruchomić własny marketplace ogłoszeniowy?',
            'Potrzebujesz social jak Facebook i live jak Twitch?',
            'Chcesz uniknąć lock-in AWS/S3 i hostować API samodzielnie?'
        ],
        ctaDocs: 'Otwórz API docs',
        ctaSell: 'Otwórz guide operatora',
        ctaStreams: 'Otwórz streamy',
        examplesTitle: 'Przykładowe usługi do zbudowania',
        examplesIntro: 'Ten sam rdzeń pozwala uruchamiać różne produkty bez budowy od zera.',
        examples: [
            {
                title: 'Platforma kibica dla klubu',
                text: 'Oficjalny hub zespołu: członkostwa, aktualizacje meczowe, streamy, komentarze i kontakt z fanami.'
            },
            {
                title: 'Marketplace creator + streaming',
                text: 'Live video + płatne treści + sprzedaż produktów + community posts w jednym produkcie.'
            },
            {
                title: 'Lokalny classified + social commerce',
                text: 'Ogłoszenia, chat, oferty, zamówienia i social trust signals dla społeczności lokalnych lub niszowych.'
            },
            {
                title: 'Ekosystem eventów i biletów',
                text: 'Mecze, ticketing, live coverage, oferty sponsorów i sklepy merchantów na jednej platformie.'
            }
        ],
        servicesTitle: 'Usługi już dostępne w tym repozytorium',
        servicesIntro: 'Kod jest podzielony na domeny, więc zespoły (lub agenci) mogą pracować równolegle.',
        architectureTitle: 'Przegląd architektury',
        architectureIntro: 'Stack opiera się na modelu service-per-domain z generowanymi kontraktami i modułami operacyjnymi.',
        valueTitle: 'Wartość i kontrola kosztów',
        valuePoints: [
            'Brak obowiązkowej zależności od AWS: uruchamiasz na własnej infrastrukturze lub dowolnej chmurze.',
            'Możesz użyć storage S3-compatible (np. MinIO/Ceph) zamiast vendor lock-in.',
            'Masz pełną kontrolę nad API gateway, danymi, auth i skalowaniem.',
            'Łączysz social + commerce + streaming w jednym produkcie zamiast wielu drogich SaaS.'
        ],
        agentsTitle: 'Optymalizacja pod agentów Codex, Claude Code i Cursor',
        agentsPoints: [
            'Foldery domenowe są czytelne i łatwe do delegowania na taski agentowe.',
            'Protobuf i generowane klienty zmniejszają niejednoznaczności między usługami.',
            'Modułowe trasy frontendu pozwalają łatwo dodawać podstrony jak ta.',
            'Pliki dokumentacyjne w modułach przyspieszają autonomiczne refaktory i walidację.'
        ],
        docsTitle: 'Dokumentacja i punkty wejścia',
        docsIntro: 'Użyj tych ścieżek do szybkiego onboardingu zespołów i agentów.',
        rolloutTitle: 'Sugerowana kolejność wdrożenia',
        rolloutSteps: [
            'Zacznij od pętli fanów: feed, posty, komentarze, wiadomości, powiadomienia.',
            'Włącz commerce: products, offers, baskets, ordering, payments, shipping.',
            'Uruchom streaming i highlights z moderacją oraz analityką.',
            'Podłącz moduły enterprise (ERP/SAP/merchant/managers) do operacji.',
            'Skaluj przez scheduler, metrics, search i vectors dla discovery/AI.'
        ],
        finalNote: 'Jasny komunikat: repozytorium jest przygotowane pod produkcję i rozwój wspierany agentami.'
    },
    it: {
        badge: 'Premier Goal Blueprint',
        title: 'Fan/social hub enterprise con commerce e streaming sul tuo stack',
        lead: 'Questa sottopagina mostra come il repository unisce live streaming, social feed, messaggistica, commenti, marketplace, pagamenti e moduli enterprise in un’architettura scalabile.',
        questions: [
            'Ti serve un’architettura enterprise?',
            'Vuoi costruire il tuo marketplace classified?',
            'Ti serve social stile Facebook più live streaming stile Twitch?',
            'Vuoi evitare lock-in AWS/S3 e gestire API in proprio?'
        ],
        ctaDocs: 'Apri API docs',
        ctaSell: 'Apri guida operativa',
        ctaStreams: 'Apri streams',
        examplesTitle: 'Esempi di servizi che puoi lanciare',
        examplesIntro: 'Usa lo stesso core per più prodotti senza ripartire da zero.',
        examples: [
            {
                title: 'Piattaforma fan per club',
                text: 'Hub ufficiale con membership, aggiornamenti partite, stream, commenti e comunicazione diretta con i fan.'
            },
            {
                title: 'Creator streaming marketplace',
                text: 'Video live + contenuti paid + product drop + post community in un unico prodotto proprietario.'
            },
            {
                title: 'Classified locale + social commerce',
                text: 'Annunci, chat, offerte, ordini e segnali social di fiducia per community locali o verticali.'
            },
            {
                title: 'Ecosistema eventi e ticket',
                text: 'Partite, ticketing, live coverage, offerte sponsor e store merchant in un’unica piattaforma.'
            }
        ],
        servicesTitle: 'Servizi già presenti nel repository',
        servicesIntro: 'La codebase è separata per domini così team (o agenti) possono lavorare in parallelo.',
        architectureTitle: 'Panoramica architettura',
        architectureIntro: 'Lo stack segue un modello service-per-domain con contratti generati e moduli operativi.',
        valueTitle: 'Valore e controllo costi',
        valuePoints: [
            'Nessuna dipendenza obbligatoria da AWS: puoi deployare su infra propria o su qualunque cloud.',
            'Storage S3-compatible (es. MinIO/Ceph) al posto di bucket vincolati al vendor.',
            'Controllo completo su API gateway, dati, auth e modello di scalabilità.',
            'Social + commerce + streaming in un unico prodotto invece di più SaaS separati.'
        ],
        agentsTitle: 'Ottimizzato per agenti Codex, Claude Code e Cursor',
        agentsPoints: [
            'Le cartelle dominio corrispondono alle capability business e sono facili da assegnare.',
            'Protobuf e client generati riducono ambiguità tra servizi.',
            'Routing frontend modulare per estendere con sottositi isolati come questo.',
            'Documentazione nei moduli utile per refactor autonomi e validazione rapida.'
        ],
        docsTitle: 'Documentazione e punti di ingresso',
        docsIntro: 'Usa questi percorsi per onboarding rapido di team e agenti.',
        rolloutTitle: 'Ordine di rollout consigliato',
        rolloutSteps: [
            'Parti dal loop fan: feed, post, commenti, messaggi, notifiche.',
            'Attiva commerce: products, offers, baskets, ordering, payments, shipping.',
            'Abilita streaming e highlights con moderazione e analytics.',
            'Integra moduli enterprise (ERP/SAP/merchant/managers) nelle operations.',
            'Scala con scheduler, metrics, search e vectors per discovery e layer AI.'
        ],
        finalNote: 'Messaggio chiaro: il repository è orientato alla produzione ed è strutturato per sviluppo assistito da agenti.'
    }
};

const serviceGroups = [
    {
        title: 'Fan and social',
        modules: ['posts', 'comments', 'following', 'activity', 'notifications', 'users']
    },
    {
        title: 'Commerce and transactions',
        modules: ['products', 'categories', 'offers', 'baskets', 'ordering', 'payments', 'shipping', 'tickets', 'wishlists']
    },
    {
        title: 'Streaming and media',
        modules: ['streams', 'media', 'messages', 'newsletters', 'reviews']
    },
    {
        title: 'Enterprise operations',
        modules: ['erp', 'sap', 'merchant', 'managers', 'scheduler', 'metrics', 'services', 'support']
    },
    {
        title: 'Search and intelligence',
        modules: ['search', 'vectors', 'assistants', 'geocoding']
    }
];

const architectureLayers = [
    {
        title: 'Experience layer',
        text: 'Next.js frontend with locale routes, domain pages, admin areas, marketplace, social feed and stream interfaces.'
    },
    {
        title: 'Domain services layer',
        text: 'Independent modules for commerce, social, messaging, streaming and back-office domains.'
    },
    {
        title: 'Contract and integration layer',
        text: 'Protobuf/gRPC contracts and generated clients keep interfaces explicit across modules.'
    },
    {
        title: 'Operations layer',
        text: 'Scheduler, support, metrics, managers and enterprise connectors for production workflows.'
    }
];

const docsLinks = [
    {label: 'API documentation', href: '/docs/api'},
    {label: 'Vendor/operator guide', href: '/docs/vendor-guide'},
    {label: 'Enterprise brochure', href: '/resources/enterprise-brochure'},
    {label: 'Whitepaper', href: '/resources/whitepaper'},
    {label: 'Streams README and status docs', href: '/streams'},
    {label: 'Commercial onboarding page', href: '/sell'}
];

function getPageCopy(locale) {
    return pageCopy[locale] || pageCopy.en;
}

export async function generateMetadata({params}) {
    const {locale} = await params;
    const copy = getPageCopy(locale);

    return {
        title: copy.title,
        description: copy.lead
    };
}

export default async function PremierSubsitePage({params}) {
    const {locale} = await params;
    const copy = getPageCopy(locale);

    return (
        <div className={styles.page}>
            <div className={styles.container}>
                <header className={styles.panel}>
                    <span className={styles.badge}>{copy.badge}</span>
                    <h1 className={styles.title}>{copy.title}</h1>
                    <p className={styles.lead}>{copy.lead}</p>
                    <div className={styles.questionsGrid}>
                        {copy.questions.map((question) => (
                            <p key={question} className={styles.question}>{question}</p>
                        ))}
                    </div>
                    <div className={styles.ctaRow}>
                        <Link className={styles.primaryButton} href="/docs/api">
                            {copy.ctaDocs}
                        </Link>
                        <Link className={styles.secondaryButton} href="/sell">
                            {copy.ctaSell}
                        </Link>
                        <Link className={styles.secondaryButton} href="/streams">
                            {copy.ctaStreams}
                        </Link>
                    </div>
                </header>

                <section className={styles.panel}>
                    <h2 className={styles.sectionTitle}>{copy.examplesTitle}</h2>
                    <p className={styles.sectionLead}>{copy.examplesIntro}</p>
                    <div className={styles.gridTwo}>
                        {copy.examples.map((example) => (
                            <article key={example.title} className={styles.card}>
                                <h3 className={styles.cardTitle}>{example.title}</h3>
                                <p className={styles.cardText}>{example.text}</p>
                            </article>
                        ))}
                    </div>
                </section>

                <section className={styles.panel}>
                    <h2 className={styles.sectionTitle}>{copy.servicesTitle}</h2>
                    <p className={styles.sectionLead}>{copy.servicesIntro}</p>
                    <div className={styles.gridTwo}>
                        {serviceGroups.map((group) => (
                            <article key={group.title} className={styles.card}>
                                <h3 className={styles.cardTitle}>{group.title}</h3>
                                <ul className={styles.moduleList}>
                                    {group.modules.map((moduleName) => (
                                        <li key={moduleName} className={styles.moduleItem}>{moduleName}</li>
                                    ))}
                                </ul>
                            </article>
                        ))}
                    </div>
                </section>

                <section className={styles.panel}>
                    <h2 className={styles.sectionTitle}>{copy.architectureTitle}</h2>
                    <p className={styles.sectionLead}>{copy.architectureIntro}</p>
                    <div className={styles.gridTwo}>
                        {architectureLayers.map((layer) => (
                            <article key={layer.title} className={styles.card}>
                                <h3 className={styles.cardTitle}>{layer.title}</h3>
                                <p className={styles.cardText}>{layer.text}</p>
                            </article>
                        ))}
                    </div>
                </section>

                <section className={styles.panel}>
                    <h2 className={styles.sectionTitle}>{copy.valueTitle}</h2>
                    <ul className={styles.bulletList}>
                        {copy.valuePoints.map((point) => (
                            <li key={point}>{point}</li>
                        ))}
                    </ul>
                </section>

                <section className={styles.panel}>
                    <h2 className={styles.sectionTitle}>{copy.agentsTitle}</h2>
                    <ul className={styles.bulletList}>
                        {copy.agentsPoints.map((point) => (
                            <li key={point}>{point}</li>
                        ))}
                    </ul>
                </section>

                <section className={styles.panel}>
                    <h2 className={styles.sectionTitle}>{copy.docsTitle}</h2>
                    <p className={styles.sectionLead}>{copy.docsIntro}</p>
                    <div className={styles.docsGrid}>
                        {docsLinks.map((item) => (
                            <Link key={item.href} href={item.href} className={styles.docLink}>
                                {item.label}
                            </Link>
                        ))}
                    </div>
                </section>

                <section className={styles.panel}>
                    <h2 className={styles.sectionTitle}>{copy.rolloutTitle}</h2>
                    <ol className={styles.orderedList}>
                        {copy.rolloutSteps.map((step) => (
                            <li key={step}>{step}</li>
                        ))}
                    </ol>
                    <p className={styles.note}>{copy.finalNote}</p>
                </section>
            </div>
        </div>
    );
}

# Architecture / Архитектура

The desktop and CLI are composition roots. Both call the same Go code. A standard run starts a native WebView and loads embedded assets. Desktop commands cross the local Wails binding. The CLI calls Go methods directly. Neither entry point starts a web server.

| Layer | Responsibility | Extension point |
| --- | --- | --- |
| 1 · `core/` | H1 declaration, parties, goods, documents, exact decimal strings, template selection, shared validation and local storage | Add an EU dataset and its tests here. Keep portal messages, country codes and UI strings in the adapter or catalog. |
| 2 · `adapters/bg-misv/` | National XML mapping, LRN scheme, schema validation, executable business conditions, code lists, response messages and anonymous tariff projection | Implement `core.CountryAdapter` in a new package. Wire it into the application composition root. |
| 3 · `i18n/` | Common labels in `core/{bg,en}.json`. National status, rule and error labels in `adapters/bg-misv/{bg,en}.json` | Add a language catalog with the same keys, or install a language file beside the executable. |
| 4 · `themes/`, `web/` | Design tokens, forms, wizard, full XML editor, tariff and local-validation results | Add a CSS token override and make it selectable by filename. The UI gets state through generated bindings. |

## National mapping and validation

The H1 model uses decimal strings. The adapter computes totals with rational arithmetic and writes schema-ordered XML. The national message envelope uses separate message and local reference numbers. For BG415A, RBG007 specifies a two-digit year, a 13-digit zero-padded operator ID, H, the channel digit (0 for the portal), and a five-digit sequence. The local database reserves sequences transactionally. Import advances the counter for existing portal numbers. A corrected copy gets a new message reference and LRN. Any previous XML signature is removed from the reissued copy.

`data/schemas/` contains the official schemas, including the dependencies for BG415A, BG413A, BG446A and the supported response messages. The pure-Go XSD engine resolves includes and imports from the embedded filesystem and compiles each schema once. Validation failures retain a diagnostic path. The national rule engine uses XPath predicates in `h1-rules.json` and Go checks for cross-item relationships and exact quantities in `rules.go`. Each finding includes its official rule ID and field. National code lists are reference snapshots. EORI, REX and operational authorisations can require external register checks.

Expert drafts retain the complete XML, including sections, repeats and attachment references outside the guided model. A read projection supplies summaries and tariff inputs. Saving or exporting expert XML preserves the original message. Switching back to a guided draft is possible while its generated XML preview is unchanged. User-edited or imported national XML remains authoritative.

## Local data and network boundary

`core.Store` saves drafts and profiles to separate bbolt buckets using one transaction per write. The default location comes from `os.UserConfigDir()`. Files use user-only permissions on POSIX. The database is local and unencrypted. A draft can be saved incomplete. Validation is required for export. The preview and exported XML are rechecked by the same adapter.

The sole online operation is an explicit TARIC assessment. The client builds an allowlisted GET query from a typed tariff input, checks lexical formats and sends it to the fixed official HTTPS host. It cannot transmit a whole declaration. Document codes are included. Document numbers, UIDs, filenames, addresses and identities have no fields in the request type. The parser reads official HTML as data and extracts the summary tax rows and notifications. It deduplicates repeated warnings, keeps currencies separate and reports unrecognised pages or network failures. The CLI and UI both preserve the authority's original message text. No submission transport is wired in.

## Updating shared metadata

`tools/sync-misv-spec` reads XSD element cardinalities and types, XLSX message fields, rules, links to code lists, the example CL sheet, live nomenclature workbooks and the EU COL archive. Only Bulgarian office identifiers and public BG/EN names are retained from COL. The adapter uses `catalog.json` for the field reference, official rule definitions, lookups and office search. `elements.json` is the structural schema index for adapter maintenance. `provenance.json` records input digests.

Regenerate using the README commands and inspect the metadata diff. Business rules in the workbook are prose in Bulgarian and English. New or changed logic requires a reviewed predicate and synthetic positive and negative cases. Rules that reference institutional registers require a separate source of authority. H7 requires its own mapping, schemas, tests and scenario registration. Other countries implement the same adapter contract. The future `core.Transport` boundary can host the MISV SOAP operations and XML-DSig separately from file export. The WSDL in the official archive names the send, list, fetch and delete operations.

## Languages and themes

Built-in catalogs are merged by language and adapter. At startup `locales/<language>.json` beside the executable overlays keys or adds a language. For example, `{"language":"English (custom)","workspace":"My workspace"}`. English supplies missing UI keys. Unknown authority codes retain their original text. Public nomenclature descriptions retain their published language where there is no translated label.

Built-in light tokens are loaded first. The selected dark, compact or external theme overrides them. Add `themes/custom.css` beside the executable and reopen the app. For example, `:root { --accent: #205380; --radius: 4px; --pad: 14px; }`. On macOS “beside the executable” means the app bundle's `Contents/MacOS/` directory. Fonts and icons are packaged locally. Language/theme preferences stay in local WebView storage.

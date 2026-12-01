import { useEffect, useRef, useState } from "react";
import {
  Plus,
  Trash2,
  FileText,
  Users,
  PackageOpen,
  ClipboardList,
  Check,
  ArrowRight,
  ArrowLeft,
  Save,
  Braces,
  ListChecks,
} from "lucide-react";
import { app, core } from "../wailsjs/go/models";
import * as api from "../wailsjs/go/app/Service";
import {
  Field,
  Panel,
  PartyFields,
  Tags,
  useText,
  type Draft,
  type Edit,
} from "./shared";
import { Review, tariffInput, type TariffChecks } from "./Review";

type Props = {
  draft: Draft;
  edit: Edit;
  replace: (d: Draft) => void;
  workspace: app.Workspace;
  save: () => Promise<void>;
  run: (fn: () => Promise<void>) => void;
  focusPath: string;
};
const steps = ["general", "parties", "goods", "review"];
const stepIcons = [FileText, Users, PackageOpen, ListChecks];
function Editor({
  draft: d,
  edit,
  replace,
  workspace: w,
  save,
  run,
  focusPath,
}: Props) {
  const t = useText(),
    [step, stepTo] = useState(0),
    [index, setIndex] = useState(0),
    [query, search] = useState(""),
    [view, setView] = useState(d.Expert || d.XML ? "expert" : "wizard");
  const [checks, setChecks] = useState<TariffChecks>();
  const [projection, setProjection] = useState<{
    xml: string;
    declaration: core.Declaration;
  }>();
  // A read-only preview belongs to the exact draft it was generated from.
  const [preview, setPreview] = useState<
    { draft: Draft; xml: string } | { draft: Draft; error: string }
  >();
  const area = useRef<HTMLTextAreaElement>(null),
    [pointer, setPointer] = useState(focusPath);
  const rawExpert = d.Expert || !!d.XML;
  const currentPreview = preview?.draft === d ? preview : undefined;
  const stalePreview =
    !rawExpert && !(currentPreview && "xml" in currentPreview);
  const activeXML = rawExpert
    ? d.XML
    : currentPreview && "xml" in currentPreview
      ? currentPreview.xml
      : "";
  const model = d.Declaration,
    items = model.Items ?? [],
    item = items[index];
  const changeItem = (f: (i: core.Item) => void) =>
    edit((x) => f(x.Declaration.Items[index]));
  useEffect(() => {
    if (!pointer || !area.current) return;
    const range = xmlRange(activeXML, pointer);
    if (range) {
      area.current.focus();
      area.current.setSelectionRange(...range);
      area.current.scrollTop =
        Math.max(0, activeXML.slice(0, range[0]).split("\n").length - 4) * 20;
    }
  }, [pointer, activeXML, view]);
  useEffect(() => {
    if (view !== "expert" || !stalePreview) return;
    let current = true;
    api
      .Preview(d)
      .then((xml) => {
        if (current) setPreview({ draft: d, xml });
      })
      .catch((error) => {
        if (current) setPreview({ draft: d, error: String(error) });
      });
    return () => {
      current = false;
    };
  }, [d, view, stalePreview]);
  async function numberDraft(input: Draft) {
    const numbered = await api.Number(input);
    // Reissuing only changes the LRN and message envelope, including in expert XML.
    const before = tariffInput(input);
    const after = tariffInput(numbered);
    if (before !== after) {
      setChecks((previous) =>
        previous?.input === before ? { ...previous, input: after } : previous,
      );
    }
    replace(numbered);
    return numbered;
  }
  async function expert(path = "") {
    if (!rawExpert && stalePreview) {
      setPreview({ draft: d, xml: await api.Preview(d) });
    }
    setView("expert");
    setPointer(path);
  }
  function setOperator(x: Draft, value: string) {
    if (!x.Expert && !x.XML && x.OperatorID !== value) x.Declaration.LRN = "";
    x.OperatorID = value;
  }
  const selectProfile = (
    name: "Declarant" | "Importer" | "Exporter",
    id: string,
  ) => {
    const p = w.Profiles.find((v) => v.ID === id);
    if (p)
      edit((x) => {
        x.Declaration[name] = structuredClone(p.Party);
        if (name === "Declarant") setOperator(x, p.OperatorID);
      });
  };
  const common = (
    <div className="fields">
      <Field
        label={t("name")}
        value={d.Name}
        onChange={(v) =>
          edit((x) => {
            x.Name = v;
          })
        }
      />
      <Field
        label={t("date")}
        value={d.Date}
        type="date"
        onChange={(v) =>
          edit((x) => {
            x.Date = v;
          })
        }
      />
      <Field
        label={t("operator")}
        value={d.OperatorID}
        hint={t("operatorHint")}
        onChange={(v) => edit((x) => setOperator(x, v))}
      />
      <div className="field">
        <span>LRN</span>
        <div className="lrn">
          <code>{model.LRN || t("auto")}</code>
          <button
            onClick={() =>
              run(async () => {
                await numberDraft(d);
              })
            }
          >
            {t("lrnNew")}
          </button>
        </div>
      </div>
    </div>
  );
  async function review() {
    if (rawExpert) {
      try {
        setProjection({ xml: d.XML, declaration: await api.Project(d.XML) });
      } catch {
        // The local checker still needs the original, incomplete XML.
        setProjection({
          xml: d.XML,
          declaration: new core.Declaration({ LRN: "", Items: [] }),
        });
      }
      setView("review");
    } else {
      setView("wizard");
    }
    stepTo(3);
  }
  return (
    <>
      <header className="page-heading">
        <div>
          <div className="eyebrow">BG415A / H1</div>
          <h1>{d.Name || t("newDraft")}</h1>
        </div>
        <button className="primary" onClick={() => run(save)}>
          <Save size={16} />
          {t("save")}
        </button>
      </header>
      <div className="toolbar">
        <div className="switch">
          <button
            className={view === "wizard" ? "selected" : ""}
            disabled={rawExpert}
            title={rawExpert ? t("rawWarning") : undefined}
            onClick={() => {
              setPreview(undefined);
              setView("wizard");
              if (step === 3) stepTo(0);
            }}
          >
            <ClipboardList size={15} />
            {t("wizard")}
          </button>
          <button
            className={view === "expert" ? "selected" : ""}
            onClick={() => run(() => expert())}
          >
            <Braces size={15} />
            {t("expert")}
          </button>
        </div>
        <button onClick={() => run(review)}>
          <ListChecks size={16} />
          {t("review")}
        </button>
      </div>
      {view === "expert" ? (
        <>
          <Panel title={t("expert")} icon={<Braces />}>
            <p>{t("expertHelp")}</p>
            {common}
            {pointer && (
              <p>
                <code>{pointer}</code>{" "}
                {xmlRange(activeXML, pointer) ? null : t("fieldMissing")}
              </p>
            )}
            {!rawExpert && currentPreview && "error" in currentPreview && (
              <p className="error" role="alert">
                {currentPreview.error}
              </p>
            )}
            <textarea
              aria-label="BG415A XML"
              className="xml"
              ref={area}
              spellCheck={false}
              value={activeXML}
              readOnly={stalePreview}
              onChange={(e) => {
                const raw = e.target.value;
                setPointer("");
                setPreview(undefined);
                edit((x) => {
                  x.Expert = true;
                  x.XML = raw;
                });
              }}
            />
          </Panel>
          <details className="panel">
            <summary>{t("fieldCatalog")}</summary>
            <Field label={t("search")} value={query} onChange={search} />
            <div className="catalog">
              {w.Fields.filter((f) =>
                [f.tag, f.de, f.label]
                  .join(" ")
                  .toLowerCase()
                  .includes(query.toLowerCase()),
              ).map((f, n) => (
                <div key={n}>
                  <code>{f.tag}</code>
                  <span>
                    {f.label} {f.de}
                  </span>
                  {f.rules && (
                    <details>
                      <summary>{f.rules}</summary>
                      {String(f.rules)
                        .match(/[A-Z]+[A-Z0-9]*[0-9]+/g)
                        ?.map((id, n) => (
                          <p key={n}>
                            <b>{id}</b> {t(id) !== id ? t(id) : w.Rules[id]}
                          </p>
                        ))}
                    </details>
                  )}
                </div>
              ))}
            </div>
          </details>
        </>
      ) : (
        <>
          {view === "wizard" && (
            <nav className="steps">
              {steps.map((s, n) => {
                const Icon = stepIcons[n];
                return (
                  <button
                    key={s}
                    className={step === n ? "current" : ""}
                    onClick={() => stepTo(n)}
                  >
                    <Icon size={16} />
                    {t(s)}
                  </button>
                );
              })}
            </nav>
          )}
          {step === 3 || view === "review" ? (
            <Review
              checks={checks}
              setChecks={setChecks}
              draft={
                (d.Expert || d.XML) && projection?.xml === d.XML
                  ? Object.assign({}, d, {
                      Declaration: projection.declaration,
                    })
                  : d
              }
              numberDraft={numberDraft}
              run={run}
              onField={(p) => run(() => expert(p))}
            />
          ) : (
            <div className="editor-grid">
              <div>
                {step === 0 && (
                  <Panel title={t("general")} icon={<FileText />}>
                    {common}
                    <hr />
                    <div className="fields">
                      {(
                        [
                          "Type",
                          "AdditionalType",
                          "Currency",
                          "Office",
                          "LocationOffice",
                          "Dispatch",
                          "Destination",
                          "PreviousType",
                          "PreviousReference",
                          "Nature",
                          "TransportMode",
                          "TransportCountry",
                          "Container",
                          "Incoterm",
                          "DeliveryCountry",
                          "DeliveryLocation",
                        ] as const
                      ).map((k) => (
                        <Field
                          key={k}
                          label={t(k)}
                          value={model[k]}
                          list={
                            (
                              {
                                Office: "offices",
                                LocationOffice: "offices",
                                PreviousType: "NL9214",
                                Dispatch: "CL008",
                                Destination: "CL008",
                                TransportMode: "CL018",
                                TransportCountry: "CL008",
                                DeliveryCountry: "CL008",
                                Incoterm: "NL0090",
                                AdditionalType: "NL0087",
                              } as Record<string, string>
                            )[k]
                          }
                          onChange={(v) =>
                            edit((x) => {
                              x.Declaration[k] = v;
                            })
                          }
                        />
                      ))}
                    </div>
                  </Panel>
                )}
                {step === 1 &&
                  (["Declarant", "Importer", "Exporter"] as const).map(
                    (name) => (
                      <Panel key={name} title={t(name)} icon={<Users />}>
                        {w.Profiles.length > 0 && (
                          <label className="field">
                            <span>{t("useProfile")}</span>
                            <select
                              value=""
                              onChange={(e) =>
                                selectProfile(name, e.target.value)
                              }
                            >
                              <option value="">{t("profileSelect")}</option>
                              {w.Profiles.map((p) => (
                                <option key={p.ID} value={p.ID}>
                                  {p.Name}
                                </option>
                              ))}
                            </select>
                          </label>
                        )}
                        <PartyFields
                          party={model[name]}
                          short={name === "Declarant"}
                          update={(p) =>
                            edit((x) => {
                              x.Declaration[name] = p;
                            })
                          }
                        />
                      </Panel>
                    ),
                  )}
                {step === 2 && (
                  <Panel title={t("goods")} icon={<PackageOpen />}>
                    <div className="actions">
                      <select
                        aria-label={t("item")}
                        value={index}
                        onChange={(e) => setIndex(Number(e.target.value))}
                      >
                        {items.map((_, n) => (
                          <option key={n} value={n}>
                            {t("item")} {n + 1}
                          </option>
                        ))}
                      </select>
                      <button
                        onClick={() =>
                          run(async () => {
                            const template = (await api.NewDraft("commercial"))
                              .Declaration.Items[0];
                            template.Requested = item?.Requested ?? "";
                            template.Previous = item?.Previous ?? "";
                            template.Additional = item?.Additional ?? [];
                            edit((x) => {
                              x.Declaration.Items ??= [];
                              x.Declaration.Items.push(template);
                            });
                            setIndex(items.length);
                          })
                        }
                      >
                        <Plus />
                        {t("addItem")}
                      </button>
                      {items.length > 1 && (
                        <button
                          aria-label={t("remove")}
                          onClick={() => {
                            edit((x) => {
                              x.Declaration.Items.splice(index, 1);
                            });
                            setIndex(0);
                          }}
                        >
                          <Trash2 />
                        </button>
                      )}
                    </div>
                    {item && (
                      <div key={index}>
                        <div className="fields">
                          {(
                            [
                              "Description",
                              "Commodity",
                              "Origin",
                              "Gross",
                              "Net",
                              "Value",
                              "Quantity",
                              "InvoiceDestination",
                              "Valuation",
                              "Preference",
                              "StatisticalValue",
                              "PreferentialOrigin",
                              "Quota",
                              "Requested",
                              "Previous",
                              "PackageType",
                              "Packages",
                              "Marks",
                            ] as const
                          ).map((k) => (
                            <Field
                              key={k}
                              label={t(k)}
                              value={item[k]}
                              list={
                                (
                                  {
                                    Commodity: "commodities",
                                    Origin: "CL008",
                                    PreferentialOrigin: "CL008",
                                    PackageType: "CL017",
                                    Preference: "NL0005",
                                    Requested: "NL0093",
                                    InvoiceDestination: "NL0013",
                                  } as Record<string, string>
                                )[k]
                              }
                              onChange={(v) =>
                                changeItem((i) => {
                                  i[k] = v;
                                })
                              }
                            />
                          ))}
                        </div>
                        <hr />
                        <p>{t("listHint")}</p>
                        <div className="fields">
                          {(
                            [
                              "Additional",
                              "EUCodes",
                              "NationalCodes",
                              "References",
                            ] as const
                          ).map((k) => (
                            <Tags
                              key={k}
                              label={t(k)}
                              values={item[k]}
                              change={(v) =>
                                changeItem((i) => {
                                  i[k] = v;
                                })
                              }
                            />
                          ))}
                        </div>
                        <hr />
                        <h3>{t("adjustments")}</h3>
                        {(item.Adjustments ?? []).map((a, n) => (
                          <div className="actions" key={n}>
                            <Field
                              label={t("adjustmentCode")}
                              value={a.Code}
                              onChange={(v) =>
                                changeItem((i) => {
                                  i.Adjustments[n].Code = v;
                                })
                              }
                            />
                            <Field
                              label={t("amount")}
                              value={a.Amount}
                              onChange={(v) =>
                                changeItem((i) => {
                                  i.Adjustments[n].Amount = v;
                                })
                              }
                            />
                            <button
                              aria-label={t("remove")}
                              onClick={() =>
                                changeItem((i) => {
                                  i.Adjustments.splice(n, 1);
                                })
                              }
                            >
                              <Trash2 />
                            </button>
                          </div>
                        ))}
                        <button
                          onClick={() =>
                            changeItem((i) => {
                              i.Adjustments ??= [];
                              i.Adjustments.push({ Code: "", Amount: "" });
                            })
                          }
                        >
                          <Plus />
                          {t("addAdjustment")}
                        </button>
                        <hr />
                        <h3>{t("docs")}</h3>
                        {(item.Documents ?? []).map((doc, n) => (
                          <div className="doc-row" key={n}>
                            <div className="fields">
                              {(
                                ["Type", "Reference", "AttachmentID"] as const
                              ).map((k, j) => (
                                <Field
                                  key={k}
                                  label={t(
                                    ["docType", "reference", "attachment"][j],
                                  )}
                                  list={j === 0 ? "NL6013" : undefined}
                                  value={doc[k]}
                                  onChange={(v) =>
                                    changeItem((i) => {
                                      i.Documents[n][k] = v;
                                    })
                                  }
                                />
                              ))}
                            </div>
                            <button
                              aria-label={t("remove")}
                              onClick={() =>
                                changeItem((i) => {
                                  i.Documents.splice(n, 1);
                                })
                              }
                            >
                              <Trash2 />
                            </button>
                          </div>
                        ))}
                        <button
                          onClick={() =>
                            changeItem((i) => {
                              i.Documents ??= [];
                              i.Documents.push({
                                Type: "",
                                Reference: "",
                                AttachmentID: "",
                              });
                            })
                          }
                        >
                          <Plus />
                          {t("addDoc")}
                        </button>
                      </div>
                    )}
                  </Panel>
                )}
                <div className="actions spread">
                  <button
                    disabled={step === 0}
                    onClick={() => stepTo(step - 1)}
                  >
                    <ArrowLeft />
                    {t("back")}
                  </button>
                  <button className="primary" onClick={() => stepTo(step + 1)}>
                    {t("next")}
                    <ArrowRight />
                  </button>
                </div>
              </div>
              <aside className="panel summary">
                <ClipboardList className="accent" />
                <h2>{t("summary")}</h2>
                {[
                  [t("dataset"), "H1"],
                  [
                    t("procedure"),
                    [items[0]?.Requested, items[0]?.Previous]
                      .filter(Boolean)
                      .join(" ") || "—",
                  ],
                  [t("items"), items.length],
                  [t("Office"), model.Office || "—"],
                ].map(([k, v]) => (
                  <div key={k}>
                    <span>{k}</span>
                    <strong>{v}</strong>
                  </div>
                ))}
                <div>
                  <Check size={14} />
                  {t("local")}
                </div>
              </aside>
            </div>
          )}
        </>
      )}
    </>
  );
}
// Match indexed MISV paths against actual elements. Duplicate leaf names must stay distinct.
export function xmlRange(raw: string, path: string): [number, number] | null {
  const wanted = path
    .replace(/^\/+|\/+$/g, "")
    .split("/")
    .filter(Boolean);
  if (wanted[0] !== "BG415A") wanted.unshift("BG415A");
  const stack: {
    name: string;
    index: number;
    children: Map<string, number>;
  }[] = [];
  for (const m of raw.matchAll(
    /<!--[\s\S]*?-->|<!\[CDATA\[[\s\S]*?\]\]>|<\?[^]*?\?>|<\/?[\w:.-]+(?:\s+(?:"[^"]*"|'[^']*'|[^'">])*)?\s*\/?>/g,
  )) {
    const token = m[0];
    if (token.startsWith("<!") || token.startsWith("<?")) continue;
    if (token.startsWith("</")) {
      stack.pop();
      continue;
    }
    const name = token.match(/^<([\w:.-]+)/)![1];
    const siblings = stack.at(-1)?.children;
    const index = (siblings?.get(name) ?? 0) + 1;
    siblings?.set(name, index);
    stack.push({ name, index, children: new Map() });
    if (
      stack.length === wanted.length &&
      stack.every(
        (x, n) =>
          (wanted[n] === x.name && x.index === 1) ||
          wanted[n] === x.name + "[" + x.index + "]",
      )
    )
      return [m.index!, m.index! + token.length];
    if (token.endsWith("/>")) stack.pop();
  }
  return null;
}
export default Editor;

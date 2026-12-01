import { useEffect, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import {
  ArrowDownToLine,
  ArrowRight,
  ArrowUpRight,
  BriefcaseBusiness,
  ChevronRight,
  Copy,
  FileCode2,
  FilePlus2,
  Files,
  FolderOpen,
  HardDrive,
  Inbox,
  Layers3,
  Package,
  PackageOpen,
  Plus,
  Save,
  Settings2,
  SlidersHorizontal,
  Upload,
  UserRound,
  UsersRound,
  X,
} from "lucide-react";
import * as api from "../wailsjs/go/app/Service";
import { app, core } from "../wailsjs/go/models";

import Editor from "./Editor";
import {
  Field,
  Lists,
  Locale,
  Panel,
  PartyFields,
  useText,
  type Draft,
  type Edit,
} from "./shared";
import "./style.css";
type Page = "declarations" | "editor" | "profiles" | "decoder" | "settings";
function Main() {
  const [w, setW] = useState<app.Workspace>(),
    [lang, language] = useState(localStorage.getItem("language") || "bg"),
    [theme, setTheme] = useState(localStorage.getItem("theme") || "light");
  const [page, go] = useState<Page>("declarations"),
    [d, setDraft] = useState<Draft>(),
    [dirty, mark] = useState(false),
    [busy, working] = useState(false),
    [message, notify] = useState(""),
    [error, fail] = useState(""),
    [response, decoded] = useState<core.Response>(),
    [focus, point] = useState(""),
    [editorKey, reset] = useState(0);
  const file = useRef<HTMLInputElement>(null),
    intent = useRef<"import" | "decode">("import"),
    lock = useRef(false);
  useEffect(() => {
    api
      .Workspace()
      .then(setW)
      .catch((e) => fail(String(e)));
  }, []);
  const t = (key: string): string =>
    w?.Locales[lang]?.[key] ?? w?.Locales.en?.[key] ?? key;
  const explain = (detail: string): string => {
    const full = t(detail);
    if (full !== detail) return full;
    const space = detail.indexOf(" ");
    if (space > 0) {
      const head = detail.slice(0, space);
      const translated = t(head);
      if (translated !== head) return `${translated} ${detail.slice(space + 1)}`;
    }
    return detail;
  };
  useEffect(() => {
    document.documentElement.lang = lang;
    localStorage.setItem("language", lang);
    localStorage.setItem("theme", theme);
  }, [lang, theme]);
  const proceed = () => !dirty || window.confirm(t("discard"));
  function start(d: Draft, path = "", unsaved = false) {
    setDraft(d);
    mark(unsaved);
    point(path);
    reset((v) => v + 1);
    go("editor");
    notify("");
    fail("");
  }
  function nav(p: Page) {
    if (page === "editor" && p !== "editor" && dirty) {
      if (!proceed()) return;
      setDraft(undefined);
    }
    mark(false);
    go(p);
    notify("");
    fail("");
  }
  const edit: Edit = (change) => {
    setDraft((previous) => {
      if (!previous) return previous;
      const next = structuredClone(previous);
      change(next);
      return next;
    });
    mark(true);
    notify("");
  };
  function replace(next: Draft) {
    setDraft(next);
    mark(true);
  }
  async function run(fn: () => Promise<void>) {
    if (lock.current) return;
    lock.current = true;
    working(true);
    fail("");
    notify("");
    try {
      await fn();
    } catch (err) {
      fail(String(err));
    } finally {
      lock.current = false;
      working(false);
    }
  }
  async function save() {
    if (!d) return;
    await api.SaveDraft(d);
    const workspace = await api.Workspace();
    setW(workspace);
    setDraft(workspace.Drafts.find((entry) => entry.ID === d.ID) ?? d);
    mark(false);
    notify(t("saved"));
  }
  async function openXML(raw: string, kind: "import" | "decode" | "auto") {
    const root = new DOMParser().parseFromString(raw, "application/xml")
      .documentElement.localName;
    if (kind === "import" || (kind === "auto" && root === "BG415A")) {
      if (!proceed()) return;
      start(await api.Import(raw), "", true);
    } else {
      if (!proceed()) return;
      decoded(await api.Decode(raw));
      if (dirty) setDraft(undefined);
      go("decoder");
      mark(false);
    }
  }
  useEffect(() => {
    function drop(event: DragEvent) {
      event.preventDefault();
      const f = event.dataTransfer?.files[0];
      if (!f) return;
      void run(async () => {
        if (f.size > 16 * 1024 * 1024) throw Error("XML > 16 MiB");
        await openXML(await f.text(), "auto");
      });
    }
    const over = (event: DragEvent) => event.preventDefault();
    window.addEventListener("dragover", over);
    window.addEventListener("drop", drop);
    return () => {
      window.removeEventListener("dragover", over);
      window.removeEventListener("drop", drop);
    };
  });
  const choose = (kind: "import" | "decode") => {
    intent.current = kind;
    file.current?.click();
  };
  async function correct(path: string, newNumber: boolean) {
    if (!response?.LRN) {
      fail(t("noMatch"));
      return;
    }
    const match = [d, ...(w?.Drafts ?? [])].find(
      (x) => x?.Declaration.LRN === response.LRN,
    );
    if (!match) {
      fail(t("noMatch"));
      return;
    }
    let next = structuredClone(match);
    if (newNumber) {
      next = await api.Clone(next);
      if (!next.OperatorID && /^[0-9]{15}H[09][0-9]{5}$/.test(response.LRN))
        next.OperatorID = response.LRN.slice(2, 15);
      next = await api.Number(next);
    }
    if (!next.XML) next.XML = await api.Preview(next);
    next.Expert = true;
    start(next, path, newNumber);
  }
  if (!w) return <main className="startup">{error || "OpenEUCustoms …"}</main>;
  const current = page === "editor" ? "declarations" : page;
  return (
    <Locale.Provider value={t}>
      <style>
        {w.Themes.light +
          "\n" +
          (theme === "light" ? "" : (w.Themes[theme] ?? ""))}
      </style>
      <div className="shell">
        <aside className="sidebar">
          <div className="brand">
            <div className="brand-mark">
              <Layers3 size={27} />
            </div>
            <b>
              OpenEU<span>Customs</span>
            </b>
          </div>
          <div className="nav-caption">{t("workspace")}</div>
          <nav>
            {(
              [
                ["declarations", Files],
                ["profiles", UsersRound],
                ["decoder", Inbox],
              ] as const
            ).map(([p, Icon]) => (
              <button
                key={p}
                disabled={busy}
                aria-current={current === p ? "page" : undefined}
                className={current === p ? "active" : ""}
                onClick={() => nav(p)}
              >
                <Icon />
                {t(p)}
              </button>
            ))}
          </nav>
          <div className="sidebar-bottom">
            <button
              disabled={busy}
              className={page === "settings" ? "active" : ""}
              onClick={() => nav("settings")}
            >
              <Settings2 />
              {t("settings")}
            </button>
            <div className="storage">
              <HardDrive size={17} />
              <span>{t("local")}</span>
              <i />
            </div>
          </div>
        </aside>
        <div className="main">
          <header className="top">
            <div>
              <span className="flag" aria-hidden="true" />
              <strong>{t("country")}</strong>
              <ChevronRight size={14} />
              <span>{t("module")}</span>
            </div>
            <div className="system">
              <span className="dot" />
              МИСВ <code>v{w.Version}</code>
            </div>
          </header>
          <main aria-busy={busy}>
            <input
              type="file"
              accept=".xml,application/xml,text/xml"
              hidden
              ref={file}
              onChange={(e) => {
                const f = e.target.files?.[0];
                e.target.value = "";
                if (f)
                  void run(async () => {
                    if (f.size > 16 * 1024 * 1024) throw Error("XML > 16 MiB");
                    await openXML(await f.text(), intent.current);
                  });
              }}
            />
            {error && (
              <div className="banner error" role="alert">
                {error}
                <button onClick={() => fail("")} aria-label={t("close")}>
                  <X />
                </button>
              </div>
            )}
            {message && (
              <div className="banner success" role="status">
                {message}
                <button onClick={() => notify("")} aria-label={t("close")}>
                  <X />
                </button>
              </div>
            )}
            <fieldset className="workspace-body" disabled={busy}>
              {page === "declarations" && (
                <>
                  <header className="page-heading">
                    <div>
                      <div className="eyebrow">{t("workspace")}</div>
                      <h1>{t("declarations")}</h1>
                    </div>
                    <button onClick={() => choose("import")}>
                      <Upload />
                      {t("import")}
                    </button>
                  </header>
                  <section className="launch">
                    <div className="launch-copy">
                      <div className="hero-label">
                        <span className="dot" />
                        H1 <span>/</span> BG415A
                      </div>
                      <h2>{t("start")}</h2>
                      <p>{t("intro")}</p>
                    </div>
                    <div className="sheet-art" aria-hidden="true">
                      <div className="paper back-paper" />
                      <div className="paper">
                        <div className="paper-head">
                          <Package size={23} />
                          <b>H1</b>
                        </div>
                        <i />
                        <i />
                        <div className="paper-grid" />
                        <span>BG415A</span>
                      </div>
                    </div>
                  </section>
                  <div className="section-title">
                    <h2>{t("choose")}</h2>
                  </div>
                  <div className="templates">
                    {(
                      [
                        ["commercial", BriefcaseBusiness, "40 00"],
                        ["relocation", PackageOpen, "40 00 + C01"],
                        ["blank", FilePlus2, "H1"],
                      ] as const
                    ).map(([key, Icon, code]) => (
                      <button
                        className="template"
                        key={key}
                        onClick={() =>
                          run(async () => start(await api.NewDraft(key)))
                        }
                      >
                        <div className="template-line">
                          <span className="tile-icon">
                            <Icon size={20} />
                          </span>
                          <code>{code}</code>
                        </div>
                        <h3>{t(key)}</h3>
                        <p>{t(key + "Help")}</p>
                        <ArrowRight className="template-arrow" size={16} />
                      </button>
                    ))}
                  </div>
                  <div className="section-title">
                    <h2>{t("drafts")}</h2>
                    <span className="count">{w.Drafts.length}</span>
                  </div>
                  <section className="panel draft-list">
                    {w.Drafts.length ? (
                      w.Drafts.map((v) => (
                        <div className="draft-row" key={v.ID}>
                          <FileCode2 />
                          <div>
                            <strong>{v.Name || t("untitled")}</strong>
                            <small>
                              {v.Declaration.LRN || "H1"} · {v.Date}
                            </small>
                          </div>
                          <button onClick={() => start(v)}>
                            {t("open")}
                            <ArrowRight />
                          </button>
                          <button
                            title={t("clone")}
                            aria-label={t("clone")}
                            onClick={() =>
                              run(async () => start(await api.Clone(v), "", true))
                            }
                          >
                            <Copy />
                          </button>
                        </div>
                      ))
                    ) : (
                      <div className="empty">
                        <FolderOpen />
                        <div>
                          <strong>{t("noDrafts")}</strong>
                          <p>{t("noDraftsHelp")}</p>
                        </div>
                      </div>
                    )}
                  </section>
                </>
              )}
              {page === "editor" && d && (
                <Editor
                  key={editorKey}
                  draft={d}
                  edit={edit}
                  replace={replace}
                  workspace={w}
                  save={save}
                  run={run}
                  focusPath={focus}
                />
              )}
              {page === "profiles" && (
                <Profiles
                  w={w}
                  run={run}
                  saved={async () => {
                    setW(await api.Workspace());
                    notify(t("profileSaved"));
                  }}
                />
              )}
              {page === "decoder" && (
                <>
                  <header className="page-heading">
                    <div>
                      <div className="eyebrow">МИСВ / XML</div>
                      <h1>{t("decoder")}</h1>
                      <p>{t("decoderIntro")}</p>
                    </div>
                  </header>
                  <section className="drop">
                    <div className="big-icon">
                      <ArrowDownToLine />
                    </div>
                    <h2>{t("drop")}</h2>
                    <p>BG906A · BG426A · BG428A · BG429A · BG460A</p>
                    <button
                      className="primary"
                      onClick={() => choose("decode")}
                    >
                      <FolderOpen />
                      {t("openResponse")}
                    </button>
                  </section>
                  {response && (
                    <Panel title={t(response.Type)} icon={<Inbox />}>
                      <div className="actions">
                        <code>{response.Type}</code>
                        {response.LRN && <code>LRN {response.LRN}</code>}
                        {response.MRN && <code>MRN {response.MRN}</code>}
                      </div>
                      {response.Errors.map((issue, n) => (
                        <div className="response-issue" key={n}>
                          <strong>
                            {issue.Code} · {t("CL049." + issue.Code)}
                          </strong>
                          <p>{explain(issue.Detail)}</p>
                          <p>{issue.Field}</p>
                          <button
                            onClick={() =>
                              run(() => correct(issue.Field, false))
                            }
                          >
                            {t("editField")}
                            <ArrowUpRight />
                          </button>
                        </div>
                      ))}
                      {response.Type === "BG906A" && (
                        <button
                          className="primary"
                          onClick={() =>
                            run(() =>
                              correct(response.Errors[0]?.Field ?? "", true),
                            )
                          }
                        >
                          {t("correct")}
                        </button>
                      )}
                    </Panel>
                  )}
                </>
              )}
              {page === "settings" && (
                <>
                  <header className="page-heading">
                    <h1>{t("settings")}</h1>
                  </header>
                  <Panel title={t("appearance")} icon={<SlidersHorizontal />}>
                    <div className="fields">
                      <label className="field">
                        {t("languageLabel")}
                        <select
                          value={lang}
                          onChange={(e) => language(e.target.value)}
                        >
                          {Object.entries(w.Locales).map(([k, m]) => (
                            <option key={k} value={k}>
                              {m.language ?? k}
                            </option>
                          ))}
                        </select>
                      </label>
                      <label className="field">
                        {t("theme")}
                        <select
                          value={theme}
                          onChange={(e) => setTheme(e.target.value)}
                        >
                          {Object.keys(w.Themes).map((k) => (
                            <option key={k} value={k}>
                              {t(k)}
                            </option>
                          ))}
                        </select>
                      </label>
                    </div>
                  </Panel>
                </>
              )}
            </fieldset>
            <Lists w={w} lang={lang} />
          </main>
        </div>
      </div>
    </Locale.Provider>
  );
}
function Profiles({
  w,
  run,
  saved,
}: {
  w: app.Workspace;
  run: (fn: () => Promise<void>) => void;
  saved: () => Promise<void>;
}) {
  const t = useText(),
    [p, set] = useState<core.Profile>(),
    fresh = () =>
      new core.Profile({
        Name: "",
        OperatorID: "",
        Party: { EORI: "", Name: "", Address: {} },
      });
  function update(f: (p: core.Profile) => void) {
    const next = structuredClone(p!);
    f(next);
    set(next);
  }
  return (
    <>
      <header className="page-heading">
        <div>
          <h1>{t("profiles")}</h1>
          <p>{t("profileIntro")}</p>
        </div>
        <button className="primary" onClick={() => set(fresh())}>
          <Plus />
          {t("newProfile")}
        </button>
      </header>
      {p && (
        <form
          className="panel"
          onSubmit={(e) => {
            e.preventDefault();
            run(async () => {
              await api.SaveProfile(p);
              await saved();
              set(undefined);
            });
          }}
        >
          <div className="fields">
            <Field
              label={t("profileName")}
              value={p.Name}
              onChange={(v) =>
                update((x) => {
                  x.Name = v;
                })
              }
            />
            <Field
              label={t("operator")}
              value={p.OperatorID}
              onChange={(v) =>
                update((x) => {
                  x.OperatorID = v;
                })
              }
            />
          </div>
          <PartyFields
            party={p.Party}
            update={(party) =>
              update((x) => {
                x.Party = party;
              })
            }
          />
          <button className="primary" disabled={!p.Name.trim()}>
            <Save />
            {t("saveProfile")}
          </button>
        </form>
      )}
      <section className="panel">
        {w.Profiles.length ? (
          w.Profiles.map((p) => (
            <div className="draft-row" key={p.ID}>
              <UserRound />
              <div>
                <strong>{p.Name}</strong>
                <small>{p.Party.EORI}</small>
              </div>
              <button onClick={() => set(p)}>{t("open")}</button>
            </div>
          ))
        ) : (
          <div className="empty">
            <UsersRound />
            {t("emptyProfiles")}
          </div>
        )}
      </section>
    </>
  );
}
createRoot(document.getElementById("root")!).render(<Main />);

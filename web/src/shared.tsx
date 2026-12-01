import { createContext, useContext, useState, type ReactNode } from "react";
import { app, core } from "../wailsjs/go/models";
export type Draft = core.Draft;
export type Edit = (change: (draft: Draft) => void) => void;
export const Locale = createContext<(key: string) => string>((x) => x);
export const useText = () => useContext(Locale);
export function Field({
  label,
  value,
  onChange,
  list,
  type = "text",
  hint,
}: {
  label: string;
  value?: string;
  onChange: (s: string) => void;
  list?: string;
  type?: string;
  hint?: string;
}) {
  return (
    <label className="field">
      <span>{label}</span>
      <input
        value={value ?? ""}
        onChange={(e) => onChange(e.target.value)}
        list={list}
        type={type}
      />
      {hint && <small>{hint}</small>}
    </label>
  );
}
export function Panel({
  title,
  icon,
  children,
}: {
  title: string;
  icon?: ReactNode;
  children: ReactNode;
}) {
  return (
    <section className="panel">
      <div className="panel-title">
        {icon}
        <h2>{title}</h2>
      </div>
      {children}
    </section>
  );
}
export function Tags({
  label,
  values,
  change,
}: {
  label: string;
  values: string[];
  change: (v: string[]) => void;
}) {
  const codes = values ?? [];
  const [text, setText] = useState(codes.join(", "));
  const parse = (input: string) => input.split(/[\s,]+/).filter(Boolean);
  const typed = parse(text);
  const matches =
    typed.length === codes.length &&
    typed.every((code, n) => code === codes[n]);
  return (
    <Field
      label={label}
      value={matches ? text : codes.join(", ")}
      onChange={(s) => {
        setText(s);
        change(parse(s));
      }}
    />
  );
}
export function PartyFields({
  party,
  update,
  short = false,
}: {
  party: core.Party;
  update: (p: core.Party) => void;
  short?: boolean;
}) {
  const t = useText();
  function set(k: "Name" | "EORI", v: string) {
    const p = structuredClone(party);
    p[k] = v;
    update(p);
  }
  return (
    <div className="fields">
      <Field label="EORI" value={party.EORI} onChange={(s) => set("EORI", s)} />
      {!short && (
        <>
          <Field
            label={t("Name")}
            value={party.Name}
            onChange={(s) => set("Name", s)}
          />
          {(["Country", "City", "Street", "Postcode"] as const).map((k) => (
            <Field
              key={k}
              label={t(k)}
              value={party.Address?.[k]}
              onChange={(v) => {
                const p = structuredClone(party);
                p.Address = { ...p.Address, [k]: v };
                update(p);
              }}
            />
          ))}
        </>
      )}
    </div>
  );
}
export function Lists({ w, lang }: { w: app.Workspace; lang: string }) {
  const t = useText();
  let region: Intl.DisplayNames | undefined;
  try {
    region = new Intl.DisplayNames([lang], { type: "region" });
  } catch {
    /* External locale may use a private identifier. */
  }
  return (
    <>
      <datalist id="commodities">
        {Array.from(
          new Map(
            w.Drafts.flatMap((d) =>
              (d.Declaration.Items ?? []).map(
                (i) => [i.Commodity, i.Description] as const,
              ),
            ),
          ),
        )
          .filter(([code]) => code)
          .map(([v, n]) => (
            <option key={v} value={v}>
              {n}
            </option>
          ))}
      </datalist>
      <datalist id="offices">
        {Object.entries(w.Offices).map(([v, n]) => (
          <option key={v} value={v}>
            {n[lang] ?? n.en ?? n.bg}
          </option>
        ))}
      </datalist>
      {Object.keys(w.Codes).map((k) => (
        <datalist key={k} id={k}>
          {Object.entries(w.Codes[k] ?? {}).map(([v, n]) => (
            <option key={v} value={v}>
              {k === "CL008" && /^[A-Z]{2}$/.test(v) && region
                ? region.of(v)
                : t(k + "." + v) !== k + "." + v
                  ? t(k + "." + v)
                  : String(n)}
            </option>
          ))}
        </datalist>
      ))}
    </>
  );
}

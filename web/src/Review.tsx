import { useEffect, useState } from "react";
import {
  Download,
  FileCheck2,
  Landmark,
  ListChecks,
  CheckCircle2,
  ArrowUpRight,
  Files,
} from "lucide-react";
import { app, core } from "../wailsjs/go/models";
import * as api from "../wailsjs/go/app/Service";
import { Export } from "../wailsjs/go/main/Desktop";
import { Panel, useText, type Draft } from "./shared";
export function Review({
  draft,
  replace,
  run,
  onField,
}: {
  draft: Draft;
  replace: (d: Draft) => void;
  run: (f: () => Promise<void>) => void;
  onField: (p: string) => void;
}) {
  const t = useText(),
    [review, setReview] = useState<{ input: string; report: app.Report }>(),
    [active, index] = useState(0),
    [assessments, setAssessments] = useState<Record<number, core.TariffResult>>(
      {},
    ),
    [exported, done] = useState(false);
  const items = draft.Declaration.Items ?? [];
  const tariff = assessments[active];
  const key = JSON.stringify(draft);
  const report = key === review?.input ? review.report : null;
  useEffect(() => {
    setAssessments({});
    done(false);
  }, [key]);
  async function validate(all = false) {
    let d = draft;
    if (
      !d.Declaration.LRN &&
      d.OperatorID &&
      (!d.Expert || (d.XML.trim() && items.length > 0))
    ) {
      d = await api.Number(d);
      replace(d);
    }
    const local = await api.Check(d);
    setReview({ input: JSON.stringify(d), report: local });
    if (all && !local.Issues.length) {
      const results: Record<number, core.TariffResult> = {};
      setAssessments({});
      for (let n = 0; n < (d.Declaration.Items ?? []).length; n++) {
        index(n);
        results[n] = await api.TariffItem(d, n);
        setAssessments({ ...results });
      }
      const blocked = Object.entries(results).find(([, r]) => r.Errors.length);
      index(blocked ? Number(blocked[0]) : 0);
    }
  }
  return (
    <div className="review-grid">
      <div>
        <Panel title={t("checks")} icon={<ListChecks />}>
          <p>{t("checkHelp")}</p>
          <button className="primary" onClick={() => run(validate)}>
            <FileCheck2 />
            {t("validate")}
          </button>
          {report &&
            (report.Issues.length ? (
              <ul className="issues">
                {report.Issues.map((i, n) => (
                  <li key={n}>
                    <strong>{i.Code}</strong>{" "}
                    {t(i.Code) === i.Code ? "" : t(i.Code)} {i.Detail}
                    <button className="link" onClick={() => onField(i.Field)}>
                      {i.Field}
                      <ArrowUpRight />
                    </button>
                  </li>
                ))}
              </ul>
            ) : (
              <div className="success">
                <CheckCircle2 />
                {t("passed")}
              </div>
            ))}
          <p className="fine">{t("coverage")}</p>
        </Panel>
        <Panel title={t("tariff")} icon={<Landmark />}>
          <p>{t("tariffHelp")}</p>
          <button className="primary" onClick={() => run(() => validate(true))}>
            <ListChecks />
            {t("checkAll")}
          </button>
          <p className="fine">{t("allHelp")}</p>
          <div className="actions">
            <select
              aria-label={t("item")}
              value={active}
              onChange={(e) => index(Number(e.target.value))}
            >
              {items.map((_, n) => (
                <option value={n} key={n}>
                  {t("item")} {n + 1}
                  {assessments[n]
                    ? assessments[n].Errors.length
                      ? " · !"
                      : " · ✓"
                    : ""}
                </option>
              ))}
            </select>
            <button
              disabled={!items[active]}
              onClick={() =>
                run(async () => {
                  const r = await api.TariffItem(draft, active);
                  setAssessments({ ...assessments, [active]: r });
                })
              }
            >
              {t("liveCheck")}
              <ArrowUpRight />
            </button>
          </div>
          {tariff && (
            <>
              {tariff.Errors?.map((s) => (
                <p className="error" key={s}>
                  {s}
                </p>
              ))}
              {tariff.Warnings?.map((s) => (
                <p className="warning" key={s}>
                  {s}
                </p>
              ))}
              {!!tariff.Levies?.length && (
                <div className="table-scroll">
                  <table>
                    <thead>
                      <tr>
                        {["levy", "basis", "rate", "amount"].map((k) => (
                          <th key={k}>{t(k)}</th>
                        ))}
                      </tr>
                    </thead>
                    <tbody>
                      {tariff.Levies.map((l, n) => (
                        <tr key={n}>
                          <td>
                            {t(l.Type)} <small>{l.Type}</small>
                          </td>
                          <td>{l.Basis}</td>
                          <td>{l.Rate}</td>
                          <td>
                            {l.Amount} {l.Currency}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </>
          )}
        </Panel>
      </div>
      <div>
        <Panel title={t("export")} icon={<Download />}>
          <p>{t("portalHelp")}</p>
          <button
            disabled={
              !report ||
              report.Issues.length > 0 ||
              Object.values(assessments).some((r) => r.Errors?.length)
            }
            onClick={() =>
              run(async () =>
                done(
                  await Export(
                    Object.assign(structuredClone(draft), { XML: report!.XML }),
                  ),
                ),
              )
            }
          >
            <Download />
            {t("export")}
          </button>
          {exported && <p className="success">{t("exportDone")}</p>}
        </Panel>
        {report && !report.Issues.length && (
          <Panel title={t("pdf")} icon={<Files />}>
            <p>{t("pdfHelp")}</p>
            {report.Documents?.length ? (
              report.Documents.map((v, n) => (
                <label className="checkline" key={n}>
                  <input type="checkbox" />
                  {v.Type} · {v.Reference} {v.AttachmentID}
                </label>
              ))
            ) : (
              <small>{t("noDocs")}</small>
            )}
          </Panel>
        )}
      </div>
    </div>
  );
}

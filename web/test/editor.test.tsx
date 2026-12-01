import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { useState } from "react";
import { afterEach, expect, it, vi } from "vitest";
import Editor from "../src/Editor";
import { Review } from "../src/Review";
import { Tags, type Draft, type Edit } from "../src/shared";
import { app, core } from "../wailsjs/go/models";
import * as api from "../wailsjs/go/app/Service";

vi.mock("../wailsjs/go/app/Service", () => ({
  Check: vi.fn(),
  Import: vi.fn(),
  NewDraft: vi.fn(),
  Preview: vi.fn(),
  Project: vi.fn(),
  Number: vi.fn(),
}));

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

function fixture() {
  const party = { EORI: "BG999999999", Address: {} };
  const draft = new core.Draft({
    XML: "",
    OperatorID: "999",
    Declaration: {
      LRN: "260000000000999H000001",
      Items: [],
      Declarant: party,
      Exporter: party,
      Importer: party,
    },
  });
  const workspace = new app.Workspace({
    Fields: [],
    Rules: {},
    Profiles: [{ ID: "example", OperatorID: "888", Party: party }],
  });
  return {
    draft,
    workspace,
    edit: vi.fn((f: (d: Draft) => void) => f(draft)),
    replace: vi.fn(),
    run: (f: () => Promise<void>) => f(),
    save: vi.fn(),
    focusPath: "",
  };
}

// Mirrors the workspace: every edit or replacement produces a new draft object.
function Harness({
  onEdit,
  ...p
}: ReturnType<typeof fixture> & { onEdit?: () => void }) {
  const [draft, setDraft] = useState(p.draft);
  const edit: Edit = (change) => {
    onEdit?.();
    setDraft((previous) => {
      const next = structuredClone(previous);
      change(next);
      return next;
    });
  };
  return <Editor {...p} draft={draft} edit={edit} replace={setDraft} />;
}

it("keeps local validation available for an imported H1 with no goods", async () => {
  const p = fixture();
  const draft = new core.Draft({
    ...p.draft,
    Expert: true,
    XML: "<BG415A/>",
    Declaration: { ...p.draft.Declaration, LRN: "", Items: null },
  });
  vi.mocked(api.Check).mockResolvedValue(
    new app.Report({
      XML: draft.XML,
      Issues: [{ Code: "XSD", Field: "GOODITEM", Detail: "" }],
      Documents: [],
    }),
  );
  render(<Review {...p} draft={draft} onField={vi.fn()} />);
  expect(
    (screen.getByRole("button", { name: "liveCheck" }) as HTMLButtonElement)
      .disabled,
  ).toBe(true);
  fireEvent.click(screen.getByRole("button", { name: "validate" }));
  expect(await screen.findByText("GOODITEM")).toBeTruthy();
  expect(api.Number).not.toHaveBeenCalled();
});

it.each(["888", "999"])(
  "keeps an allocated LRN only for the same operator (%s)",
  (operator) => {
    const p = fixture();
    const original = p.draft.Declaration.LRN;
    p.workspace.Profiles[0].OperatorID = operator;
    render(<Editor {...p} />);
    fireEvent.click(screen.getByRole("button", { name: "parties" }));
    fireEvent.change(screen.getAllByLabelText("useProfile")[0], {
      target: { value: "example" },
    });
    expect(p.draft.OperatorID).toBe(operator);
    expect(p.draft.Declaration.LRN).toBe(operator === "999" ? original : "");
  },
);

it("projects expert XML for review without importing or editing the draft", async () => {
  const p = fixture();
  p.draft.Expert = true;
  p.draft.XML = "<BG415A/>";
  const projected = new core.Declaration({
    ...p.draft.Declaration,
    Items: [{}, {}],
  });
  vi.mocked(api.Import).mockResolvedValue(
    new core.Draft({
      ...p.draft,
      Declaration: projected,
    }),
  );
  const project = vi.mocked(api.Project);
  project.mockResolvedValue(projected);
  render(<Editor {...p} />);
  fireEvent.click(screen.getByRole("button", { name: "review" }));
  await waitFor(() => expect(screen.getAllByRole("option")).toHaveLength(2));
  expect(api.Import).not.toHaveBeenCalled();
  expect(p.edit).not.toHaveBeenCalled();
});

it("updates visible codes when a different item occupies the same position", () => {
  const change = vi.fn();
  const { rerender } = render(
    <Tags label="References" values={["Y900"]} change={change} />,
  );
  rerender(<Tags label="References" values={["Y123"]} change={change} />);
  const input = screen.getByLabelText("References") as HTMLInputElement;
  expect(input.value).toBe("Y123");
  fireEvent.change(input, { target: { value: "Y123, " } });
  expect(change).toHaveBeenLastCalledWith(["Y123"]);
  expect(input.value).toBe("Y123, ");
});

it("keeps wizard mode available after read-only expert preview and LRN numbering", async () => {
  const p = fixture();
  vi.mocked(api.Preview)
    .mockResolvedValueOnce("<BG415A><DECHEA><Lrn>old</Lrn></DECHEA></BG415A>")
    .mockResolvedValueOnce("<BG415A><DECHEA><Lrn>new</Lrn></DECHEA></BG415A>");
  vi.mocked(api.Number).mockResolvedValue(
    new core.Draft({
      ...p.draft,
      Declaration: { ...p.draft.Declaration, LRN: "260000000000999H000002" },
    }),
  );
  const onEdit = vi.fn();
  render(<Harness {...p} onEdit={onEdit} />);
  fireEvent.click(screen.getByRole("button", { name: "expert" }));
  const xmlArea = (await screen.findByLabelText(
    "BG415A XML",
  )) as HTMLTextAreaElement;
  expect(xmlArea.value).toContain("<Lrn>old</Lrn>");
  expect(onEdit).not.toHaveBeenCalled();
  fireEvent.click(screen.getByRole("button", { name: "lrnNew" }));
  await waitFor(() => expect(xmlArea.value).toContain("<Lrn>new</Lrn>"));
  const wizardBtn = screen.getByRole("button", {
    name: "wizard",
  }) as HTMLButtonElement;
  expect(wizardBtn.disabled).toBe(false);
  fireEvent.click(wizardBtn);
  expect(screen.getByRole("button", { name: "parties" })).toBeTruthy();
});

it("keeps wizard steps visible on toolbar review and handles null items safely", async () => {
  const p = fixture();
  p.draft.Declaration.Items = null as unknown as core.Item[];
  vi.mocked(api.NewDraft).mockResolvedValue(
    new core.Draft({
      Declaration: { Items: [{ Requested: "40", Previous: "00" }] },
    }),
  );
  render(<Editor {...p} />);
  expect(screen.queryByText(/undefined/)).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "goods" }));
  fireEvent.click(screen.getByRole("button", { name: "addItem" }));
  await waitFor(() => expect(p.draft.Declaration.Items).toHaveLength(1));
  fireEvent.click(screen.getAllByRole("button", { name: "review" })[0]);
  expect(screen.getByRole("button", { name: "general" })).toBeTruthy();
});

it("regenerates the read-only preview after an operator change and blocks edits to the stale XML", async () => {
  const p = fixture();
  let resolve: (xml: string) => void = () => undefined;
  vi.mocked(api.Preview)
    .mockResolvedValueOnce("<BG415A><DECHEA><Lrn>old</Lrn></DECHEA></BG415A>")
    .mockReturnValueOnce(
      new Promise<string>((r) => {
        resolve = r;
      }),
    );
  render(<Harness {...p} />);
  fireEvent.click(screen.getByRole("button", { name: "expert" }));
  const xmlArea = (await screen.findByLabelText(
    "BG415A XML",
  )) as HTMLTextAreaElement;
  expect(xmlArea.value).toContain("<Lrn>old</Lrn>");
  expect(xmlArea.readOnly).toBe(false);

  fireEvent.change(screen.getByLabelText(/^operator/), {
    target: { value: "777" },
  });
  expect(xmlArea.readOnly).toBe(true);
  await waitFor(() => expect(api.Preview).toHaveBeenCalledTimes(2));
  const regenerated = vi.mocked(api.Preview).mock.calls[1][0];
  expect(regenerated.OperatorID).toBe("777");
  expect(regenerated.Declaration.LRN).toBe("");

  resolve("<BG415A><DECHEA><Lrn></Lrn></DECHEA></BG415A>");
  await waitFor(() => expect(xmlArea.value).not.toContain("old"));
  expect(xmlArea.readOnly).toBe(false);
});

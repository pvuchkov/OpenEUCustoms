import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
} from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import Editor from "../src/Editor";
import { Review } from "../src/Review";
import { Tags, type Draft } from "../src/shared";
import { app, core } from "../wailsjs/go/models";
import * as api from "../wailsjs/go/app/Service";

vi.mock("../wailsjs/go/app/Service", () => ({
  Check: vi.fn(),
  Import: vi.fn(),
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

import { fireEvent, screen, waitFor } from "@testing-library/react";
import { expect, it, vi } from "vitest";
import { app, core } from "../wailsjs/go/models";
import * as api from "../wailsjs/go/app/Service";

vi.mock("../wailsjs/go/app/Service", () => ({
  Workspace: vi.fn(),
  Decode: vi.fn(),
  Import: vi.fn(),
  Clone: vi.fn(),
  Preview: vi.fn(),
  NewDraft: vi.fn(),
}));

it("retains the saved draft after discard and stays on the current page while opening a draft", async () => {
  const party = { EORI: "", Address: {} };
  const draft = new core.Draft({
    ID: "synthetic",
    Name: "Saved example",
    XML: "",
    Date: "2026-12-01",
    Declaration: {
      LRN: "260000000000999H000001",
      Items: [],
      Importer: party,
      Exporter: party,
      Declarant: party,
    },
  });
  const w = new app.Workspace({
    Locales: {
      bg: { RBG196: "Net mass exceeds gross mass." },
      en: { RBG196: "Net mass exceeds gross mass." },
    },
    Drafts: [draft],
    Profiles: [],
    Themes: { light: "" },
    Offices: {},
    Codes: {},
    Fields: [],
    Rules: {},
  });
  vi.mocked(api.Workspace).mockResolvedValue(w);
  vi.mocked(api.Decode).mockResolvedValue(
    new core.Response({
      Type: "BG906A",
      LRN: draft.Declaration.LRN,
      MRN: "",
      Errors: [
        {
          Code: "example",
          Field: "DECHEA/Lrn",
          Detail: "RBG196 Extra note",
        },
      ],
    }),
  );
  vi.mocked(api.Preview).mockResolvedValue("<BG415A/>");
  vi.mocked(api.Import).mockResolvedValue(
    new core.Draft({ ...draft, ID: "imported", Expert: true, XML: "<BG415A/>" }),
  );
  const confirm = vi.spyOn(window, "confirm").mockReturnValue(true);
  document.body.innerHTML = '<div id="root"></div>';
  await import("../src/main");
  fireEvent.click(await screen.findByRole("button", { name: "open" }));
  fireEvent.change(screen.getByLabelText("name"), {
    target: { value: "Discarded example" },
  });
  fireEvent.click(screen.getByRole("button", { name: "decoder" }));
  fireEvent.drop(window, {
    dataTransfer: { files: [{ size: 10, text: async () => "<BG906A/>" }] },
  });
  expect(
    await screen.findByText("Net mass exceeds gross mass. Extra note"),
  ).toBeTruthy();
  fireEvent.click(await screen.findByRole("button", { name: "editField" }));
  expect(
    await screen.findByRole("heading", { name: "Saved example" }),
  ).toBeTruthy();
  fireEvent.click(screen.getByRole("button", { name: "declarations" }));
  // Imported drafts are unsaved and must prompt before discarding.
  confirm.mockClear();
  fireEvent.drop(window, {
    dataTransfer: { files: [{ size: 10, text: async () => "<BG415A/>" }] },
  });
  await screen.findByLabelText("BG415A XML");
  fireEvent.click(screen.getByRole("button", { name: "declarations" }));
  expect(confirm).toHaveBeenCalledTimes(1);
  let finish!: (value: typeof draft) => void;
  vi.mocked(api.NewDraft).mockImplementation(
    () =>
      new Promise((resolve) => {
        finish = resolve;
      }),
  );
  fireEvent.click(screen.getByRole("button", { name: /commercial/ }));
  await waitFor(() => expect(api.NewDraft).toHaveBeenCalled());
  fireEvent.click(screen.getByRole("button", { name: "settings" }));
  expect(screen.getByRole("heading", { name: "declarations" })).toBeTruthy();
  finish(draft);
  expect(
    await screen.findByRole("heading", { name: "Saved example" }),
  ).toBeTruthy();
});
